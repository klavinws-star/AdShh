param([Parameter(Mandatory=$true)][string]$SetupExe,[Parameter(Mandatory=$true)][string]$ReportDirectory,[string]$PreviousSetupExe)
$ErrorActionPreference='Stop'
# Only disposable GitHub-hosted Windows runners. Never run on a user's existing PC.
if($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted'){throw 'Disposable GitHub-hosted runner required'}
$dir=Join-Path $env:LOCALAPPDATA 'AdShh'
$config=Join-Path $env:APPDATA 'AdShh'
$target=Join-Path $dir 'AdShh.exe'
$runKey='HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$uninstallKey='HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\AdShh'
$desktop=Join-Path ([Environment]::GetFolderPath('DesktopDirectory')) 'AdShh.lnk'
$start=Join-Path ([Environment]::GetFolderPath('Programs')) 'AdShh.lnk'
$nativeKeys=@('HKCU:\Software\Google\Chrome\NativeMessagingHosts\com.adshh.status','HKCU:\Software\Microsoft\Edge\NativeMessagingHosts\com.adshh.status')
if((Test-Path $dir) -or (Test-Path $config) -or (Test-Path $uninstallKey) -or (Test-Path $desktop) -or (Test-Path $start) -or (Get-Process AdShh -ErrorAction SilentlyContinue) -or (Get-ItemProperty $runKey -Name AdShh -ErrorAction SilentlyContinue)){throw 'Pre-existing installation or data'}
foreach($key in $nativeKeys){if(Test-Path $key){throw 'Pre-existing native host'}}
New-Item -ItemType Directory -Force $ReportDirectory|Out-Null
$report=Join-Path $ReportDirectory 'lifecycle.txt'
function Check([string]$Name,[bool]$Condition){if(!$Condition){Add-Content $report "FAIL $Name";throw "FAIL $Name"};Add-Content $report "PASS $Name";Write-Host "PASS $Name"}
$stage=Join-Path $env:RUNNER_TEMP ('AdShh-lifecycle-'+[guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory $stage|Out-Null
Add-Type -AssemblyName System.IO.Compression.FileSystem
# Inspect actual embedded payload from the built installer without executing extracted code before hash validation.
$assembly=[Reflection.Assembly]::ReflectionOnlyLoad([IO.File]::ReadAllBytes((Resolve-Path $SetupExe).Path))
$stream=$assembly.GetManifestResourceStream('AdShh.Payload')
if(!$stream){throw 'Missing embedded payload'}
$zip=Join-Path $stage 'payload.zip'
$file=[IO.File]::Create($zip)
try{$stream.CopyTo($file)}finally{$file.Dispose();$stream.Dispose()}
$payload=Join-Path $stage 'payload'
[IO.Compression.ZipFile]::ExtractToDirectory($zip,$payload)
. (Join-Path $payload 'Lifecycle.ps1')
$expected=Test-AdShhPackage (Join-Path $payload 'AdShh.exe') (Join-Path $payload 'SHA256SUMS.txt')
Check 'Embedded payload checksum' ($expected.Length -eq 64)
function CheckInstalled($edition,$startup,$shortcut){
 Check "$edition installed binary" ((Test-Path $target) -and (Get-FileHash $target).Hash -eq $expected)
 Check "$edition edition setting" ((Get-Content (Join-Path $dir 'edition.txt') -Raw).Trim() -eq $edition)
 Check "$edition startup preference" (([bool](Get-ItemProperty $runKey -Name AdShh -ErrorAction SilentlyContinue)) -eq $startup)
 Check "$edition desktop preference" ((Test-Path $desktop) -eq $shortcut)
 Check "$edition start menu shortcut" (Test-Path $start)
 Check "$edition uninstall registration" (Test-Path $uninstallKey)
 Check "$edition bundled license" (Test-Path (Join-Path $dir 'LICENSE'))
 foreach($key in $nativeKeys){Check "$edition native host registered: $key" (Test-Path $key)}
}
function MeasureIdle([string]$edition){
 $proc=Start-Process $target -ArgumentList '--background' -PassThru
 Start-Sleep 8
 Check "$edition process alive" (!$proc.HasExited)
 $samples=@()
 for($i=0;$i -lt 13;$i++){
  $proc.Refresh();if($proc.HasExited){throw "$edition exited while sampling"}
  $samples+= [pscustomobject]@{Edition=$edition;WorkingSetMiB=[Math]::Round($proc.WorkingSet64/1MB,2);PrivateMiB=[Math]::Round($proc.PrivateMemorySize64/1MB,2);CpuSeconds=$proc.TotalProcessorTime.TotalSeconds;TimeUtc=[DateTime]::UtcNow.ToString('o')}
  if($i -lt 12){Start-Sleep 5}
 }
 $samples | Export-Csv (Join-Path $ReportDirectory "$edition-idle.csv") -NoTypeInformation
 Stop-InstalledAdShh $target
 Check "$edition graceful exit" ($proc.WaitForExit(1000))
}

function TestUpdatePreference([string]$Edition){
 if(-not ('AdShhQANative' -as [type])){
 Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class AdShhQANative {
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern IntPtr FindWindow(string c,string n);
 [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h,out uint p);
 [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h,uint m,IntPtr w,IntPtr l);
}
'@
 }
 $settings=Join-Path $config 'settings.json'
 function WaitPreference([bool]$Expected){
  $deadline=[DateTime]::UtcNow.AddSeconds(12)
  do{
   if(Test-Path $settings){try{$value=Get-Content $settings -Raw|ConvertFrom-Json;if([bool]$value.auto_update_check -eq $Expected){return $true}}catch{}}
   Start-Sleep -Milliseconds 250
  }while([DateTime]::UtcNow -lt $deadline)
  return $false
 }
 function TogglePreference($proc){
  $deadline=[DateTime]::UtcNow.AddSeconds(12)
  do{
   $h=[AdShhQANative]::FindWindow('AdShhNativeWindow','AdShh')
   [uint32]$owner=0
   if($h -ne 0){[void][AdShhQANative]::GetWindowThreadProcessId($h,[ref]$owner)}
   if($owner -eq $proc.Id){return [AdShhQANative]::PostMessage($h,0x111,[IntPtr]114,[IntPtr]0)}
   Start-Sleep -Milliseconds 250
  }while([DateTime]::UtcNow -lt $deadline)
  return $false
 }
 $proc=Start-Process $target -ArgumentList '--background' -PassThru
 Check "$Edition default update opt-out" (WaitPreference $false)
 Check "$Edition update opt-in command" (TogglePreference $proc)
 Check "$Edition opt-in persisted" (WaitPreference $true)
 Stop-InstalledAdShh $target
 Check "$Edition opt-in orderly exit" ($proc.WaitForExit(1000))
 $proc=Start-Process $target -ArgumentList '--background' -PassThru
 Check "$Edition opt-in retained after restart" (WaitPreference $true)
 Check "$Edition update opt-out command" (TogglePreference $proc)
 Check "$Edition opt-out persisted" (WaitPreference $false)
 Stop-InstalledAdShh $target
 Check "$Edition preference test orderly exit" ($proc.WaitForExit(1000))
}

try{
 & (Join-Path $payload 'Install.ps1') -ValidateOnly
 & (Join-Path $payload 'Install.ps1') -Edition Full -Startup On -DesktopShortcut On -NoLaunch
 CheckInstalled 'Full' $true $true
 MeasureIdle 'Full'
 TestUpdatePreference 'Full'
 $settings=Join-Path $config 'settings.json'
 Check 'Settings created' (Test-Path $settings)
 $hash=(Get-FileHash $settings).Hash
 & (Join-Path $payload 'Install.ps1') -Edition Lite -Startup Off -DesktopShortcut Off -NoLaunch
 CheckInstalled 'Lite' $false $false
 Check 'Edition switch preserves settings' ((Get-FileHash $settings).Hash -eq $hash)
 MeasureIdle 'Lite'
 TestUpdatePreference 'Lite'
 $hash=(Get-FileHash $settings).Hash
 & (Join-Path $payload 'Uninstall.ps1') -Confirm:$false
 Check 'Uninstalled executable' (!(Test-Path $target))
 Check 'Uninstalled shortcuts' (!(Test-Path $start) -and !(Test-Path $desktop))
 Check 'Uninstalled registration' (!(Test-Path $uninstallKey))
 foreach($key in $nativeKeys){Check "Uninstalled native host: $key" (!(Test-Path $key))}
 Check 'Uninstall preserves settings' ((Get-FileHash $settings).Hash -eq $hash)
 & (Join-Path $payload 'Install.ps1') -Edition Lite -Startup Off -DesktopShortcut Off -NoLaunch
 CheckInstalled 'Lite' $false $false
 Check 'Reinstall preserves settings' ((Get-FileHash $settings).Hash -eq $hash)
 & (Join-Path $payload 'Uninstall.ps1') -Confirm:$false

 if($PreviousSetupExe){
  $oldHash='a88152c6347ef6607d55d99e47496ff3c96019ac8a96a674fa27ac8de42b0a54'
  Check 'Prior stable installer pinned hash' ((Get-FileHash $PreviousSetupExe).Hash -eq $oldHash)
  $priorAssembly=[Reflection.Assembly]::ReflectionOnlyLoad([IO.File]::ReadAllBytes((Resolve-Path $PreviousSetupExe).Path))
  $priorStream=$priorAssembly.GetManifestResourceStream('AdShh.Payload')
  $priorZip=Join-Path $stage 'previous.zip'
  $priorFile=[IO.File]::Create($priorZip)
  try{$priorStream.CopyTo($priorFile)}finally{$priorFile.Dispose();$priorStream.Dispose()}
  $previous=Join-Path $stage 'previous'
  [IO.Compression.ZipFile]::ExtractToDirectory($priorZip,$previous)
  $priorExpected=Test-AdShhPackage (Join-Path $previous 'AdShh.exe') (Join-Path $previous 'SHA256SUMS.txt')
  Check 'Prior stable version metadata' ((Get-Item (Join-Path $previous 'AdShh.exe')).VersionInfo.ProductVersion -eq '2.0.0')
  Check 'Prior and development binaries differ' ($priorExpected -ne $expected)
  & (Join-Path $previous 'Install.ps1') -Edition Lite -Startup Off -DesktopShortcut Off -NoLaunch
  Check 'Stable baseline installed' ((Get-FileHash $target).Hash -eq $priorExpected)
  New-Item -ItemType Directory -Force $config|Out-Null
  $settings=Join-Path $config 'settings.json'
  Set-Content $settings '{"enabled":true,"muted_ads":17,"quiet_seconds":42,"language":"en"}' -Encoding ASCII
  $baselineSettings=(Get-FileHash $settings).Hash
  & (Join-Path $payload 'Install.ps1') -NoLaunch
  CheckInstalled 'Lite' $false $false
  Check 'Upgrade preserves settings' ((Get-FileHash $settings).Hash -eq $baselineSettings)
  Check 'Rollback snapshot matches old executable' ((Get-FileHash (Join-Path $dir 'AdShh.previous.exe')).Hash -eq $priorExpected)
  & (Join-Path $payload 'Install.ps1') -Rollback -NoLaunch
  Check 'Rollback restores stable executable' ((Get-FileHash $target).Hash -eq $priorExpected)
  Check 'Rollback preserves settings' ((Get-FileHash $settings).Hash -eq $baselineSettings)
  & (Join-Path $payload 'Install.ps1') -NoLaunch
  Check 'Re-upgrade restores development executable' ((Get-FileHash $target).Hash -eq $expected)
  $bad=Join-Path $stage 'tampered';New-Item -ItemType Directory $bad|Out-Null
  Copy-Item (Join-Path $payload 'AdShh.exe'),(Join-Path $payload 'SHA256SUMS.txt') $bad
  $badFile=[IO.File]::Open((Join-Path $bad 'AdShh.exe'),[IO.FileMode]::Append)
  try{$badFile.WriteByte(0)}finally{$badFile.Dispose()}
  $rejected=$false
  try{& (Join-Path $payload 'Install.ps1') -PayloadDirectory $bad -NoLaunch}catch{if($_.Exception.Message -match 'SHA-256 mismatch'){$rejected=$true}else{throw}}
  Check 'Tampered update rejected' $rejected
  Check 'Tampered update leaves installed executable intact' ((Get-FileHash $target).Hash -eq $expected)
  Check 'Tampered update leaves settings intact' ((Get-FileHash $settings).Hash -eq $baselineSettings)
  & (Join-Path $payload 'Uninstall.ps1') -Confirm:$false
 }
 Add-Content $report 'COMPLETE'
}finally{
 if(Test-Path $target){try{& (Join-Path $payload 'Uninstall.ps1') -Confirm:$false}catch{Write-Warning $_}}
}
