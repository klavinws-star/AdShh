[CmdletBinding(SupportsShouldProcess=$true)]
param()
$ErrorActionPreference='Stop'
. (Join-Path $PSScriptRoot 'Lifecycle.ps1')
$dir=Join-Path $env:LOCALAPPDATA 'AdShh'
$target=Join-Path $dir 'AdShh.exe'
$recovery=Join-Path (Join-Path $env:APPDATA 'AdShh') 'mute-recovery.json'
function Assert-AudioRecoveryClear {
 if(Test-Path -LiteralPath $recovery){
  $j=Get-Content -LiteralPath $recovery -Raw|ConvertFrom-Json
  if($null -eq $j.sessions -or @($j.sessions.PSObject.Properties).Count -gt 0){throw 'Recover audio from AdShh settings before uninstalling.'}
 }
}
if(-not $PSCmdlet.ShouldProcess($dir,'Uninstall AdShh while keeping settings and statistics')){return}
$wasRunning=@(Get-InstalledAdShh $target).Count -gt 0
Stop-InstalledAdShh $target
try { Assert-AudioRecoveryClear } catch {
 if($wasRunning -and (Test-Path -LiteralPath $target)){Start-Process -FilePath $target -ArgumentList '--background'}
 throw
}
$created=$false
$lock=[System.Threading.Mutex]::new($false,'Local\AdShhSingleInstanceV1',[ref]$created)
try {
 if(-not $created){throw 'Another AdShh instance is running.'}
 $key='HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
 $run=(Get-ItemProperty -LiteralPath $key -Name AdShh -ErrorAction SilentlyContinue).AdShh
 if($run -eq ('"'+$target+'" --background')){Remove-ItemProperty -LiteralPath $key -Name AdShh}
 $shortcut=Join-Path ([Environment]::GetFolderPath('Programs')) 'AdShh.lnk'
 if(Test-Path -LiteralPath $shortcut){
  $shell=New-Object -ComObject WScript.Shell
  if($shell.CreateShortcut($shortcut).TargetPath -eq $target){Remove-Item -LiteralPath $shortcut -Force}
 }
 $desktop=Join-Path ([Environment]::GetFolderPath('DesktopDirectory')) 'AdShh.lnk'
 if(Test-Path $desktop){$shell=New-Object -ComObject WScript.Shell;if($shell.CreateShortcut($desktop).TargetPath -eq $target){Remove-Item -LiteralPath $desktop -Force}}
 . (Join-Path $PSScriptRoot 'NativeHost.ps1')
 Unregister-AdShhNativeHost $dir
 foreach($name in @('AdShh.exe','AdShh.previous.exe','AdShh.previous.sha256','Install.ps1','Lifecycle.ps1','Uninstall.ps1','Uninstall.cmd','Rollback.cmd','Update.ps1','UpdateTrust.ps1','Setup.ps1','Setup.cmd','Setup.ico','SetupLogo.png','update-public-key.xml','NativeHost.ps1','LICENSE')){
  $path=Join-Path $dir $name
  if(Test-Path -LiteralPath $path -PathType Leaf){Remove-Item -LiteralPath $path -Force}
 }
 $uninstallKey='HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\AdShh'
 if(Test-Path $uninstallKey){
  if((Get-ItemProperty $uninstallKey).InstallLocation -eq $dir){Remove-Item $uninstallKey -Force}
 }
 Write-Output 'AdShh removed. Settings, statistics and diagnostics preserved.'
}finally{$lock.Dispose()}
