param([switch]$Rollback,[switch]$ValidateOnly,[string]$PayloadDirectory,[ValidateSet("Preserve","On","Off")][string]$Startup="Preserve",[ValidateSet("Preserve","Full","Lite")][string]$Edition="Preserve",[ValidateSet("Preserve","On","Off")][string]$DesktopShortcut="Preserve",[switch]$NoLaunch)
$ErrorActionPreference='Stop'
. (Join-Path $PSScriptRoot 'Lifecycle.ps1')
$dir=Join-Path $env:LOCALAPPDATA 'AdShh'
$target=Join-Path $dir 'AdShh.exe'
$backup=Join-Path $dir 'AdShh.previous.exe'
$backupHash=Join-Path $dir 'AdShh.previous.sha256'
if($Rollback -and $PayloadDirectory){throw 'Rollback and update payload are mutually exclusive'}
if($Rollback){$src=$backup;$hashPath=$backupHash}else{
 $payload=if($PayloadDirectory){$PayloadDirectory}else{$PSScriptRoot}
 $src=Join-Path $payload 'AdShh.exe';$hashPath=Join-Path $payload 'SHA256SUMS.txt'
}
$expected=Test-AdShhPackage $src $hashPath

foreach($name in @('Install.ps1','Lifecycle.ps1','Uninstall.ps1','Uninstall.cmd','Rollback.cmd','Update.ps1','UpdateTrust.ps1','Setup.ps1','Setup.cmd','Setup.ico','SetupLogo.png','NativeHost.ps1')){
 if(-not(Test-Path -LiteralPath (Join-Path $PSScriptRoot $name) -PathType Leaf)){throw "Missing installer component: $name"}
}
. (Join-Path $PSScriptRoot 'NativeHost.ps1')
if([version](Get-Item $src).VersionInfo.FileVersion -ge [version]'2.0.0.55'){Assert-AdShhNativeHostAvailable $dir}
if($ValidateOnly){Write-Output "Validated: $((Get-Item $src).VersionInfo.ProductVersion); $expected";return}
Stop-InstalledAdShh $target
$created=$false
$lock=[System.Threading.Mutex]::new($false,'Local\AdShhSingleInstanceV1',[ref]$created)
try {
 if(-not $created){throw 'Another AdShh instance is running; close it from the tray.'}
 New-Item -ItemType Directory -Force -Path $dir|Out-Null
 $temp=Join-Path $dir ('AdShh-'+[guid]::NewGuid().ToString()+'.tmp')
 try {
  Copy-Item -LiteralPath $src -Destination $temp
  if((Get-FileHash -LiteralPath $temp -Algorithm SHA256).Hash -ne $expected){throw 'Copy verification failed.'}
  if(Test-Path -LiteralPath $target -PathType Leaf){
   $oldHash=(Get-FileHash -LiteralPath $target -Algorithm SHA256).Hash
   if($oldHash -ne $expected){
    [System.IO.File]::Replace($temp,$target,$backup,$true)
    Set-Content -LiteralPath $backupHash -Value $oldHash -Encoding ASCII
   }
  }else{[System.IO.File]::Move($temp,$target)}
 }finally{if(Test-Path -LiteralPath $temp){Remove-Item -LiteralPath $temp -Force}}
 $programs=[Environment]::GetFolderPath('Programs')
 $shell=New-Object -ComObject WScript.Shell
 $shortcut=$shell.CreateShortcut((Join-Path $programs 'AdShh.lnk'))
 $shortcut.TargetPath=$target;$shortcut.Arguments="--show";$shortcut.WorkingDirectory=$dir;$shortcut.Save()
 if($Edition -ne "Preserve"){Set-Content -LiteralPath (Join-Path $dir "edition.txt") -Value $Edition -Encoding ASCII}
 $desktop=Join-Path ([Environment]::GetFolderPath("DesktopDirectory")) "AdShh.lnk"
 if($DesktopShortcut -eq "On"){$ds=$shell.CreateShortcut($desktop);$ds.TargetPath=$target;$ds.Arguments="--show";$ds.WorkingDirectory=$dir;$ds.Save()}
 if($DesktopShortcut -eq "Off" -and (Test-Path $desktop)){if($shell.CreateShortcut($desktop).TargetPath -eq $target){Remove-Item -LiteralPath $desktop -Force}}
 foreach($name in @('Install.ps1','Lifecycle.ps1','Uninstall.ps1','Uninstall.cmd','Rollback.cmd','Update.ps1','UpdateTrust.ps1','Setup.ps1','Setup.cmd','Setup.ico','SetupLogo.png','NativeHost.ps1')){
  $from=Join-Path $PSScriptRoot $name;$to=Join-Path $dir $name
  if($from -ne $to){Copy-Item -LiteralPath $from -Destination $to -Force}
 }
 $license=Join-Path $PSScriptRoot 'LICENSE'; if((Test-Path -LiteralPath $license) -and ($license -ne (Join-Path $dir 'LICENSE'))){Copy-Item -LiteralPath $license -Destination (Join-Path $dir 'LICENSE') -Force}
 if($Startup -ne 'Preserve'){
  $runKey='HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
  $approval='HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run'
  if($Startup -eq 'On'){
   if(-not(Test-Path $runKey)){New-Item -Path $runKey -Force|Out-Null}
   Set-ItemProperty -Path $runKey -Name AdShh -Value ('"'+$target+'" --background')
   if(Test-Path $approval){Remove-ItemProperty -Path $approval -Name AdShh -ErrorAction SilentlyContinue}
  }else{
   $run=(Get-ItemProperty -Path $runKey -Name AdShh -ErrorAction SilentlyContinue).AdShh
   if($run -eq ('"'+$target+'" --background')){Remove-ItemProperty -Path $runKey -Name AdShh}
  }
 }
 $uninstallKey='HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\AdShh'
 if(-not(Test-Path $uninstallKey)){New-Item -Path $uninstallKey -Force|Out-Null}
 $uninstallCommand='"'+(Join-Path $PSHOME 'powershell.exe')+'" -NoProfile -STA -WindowStyle Hidden -File "'+(Join-Path $dir 'Setup.ps1')+'" -Uninstall'
 $properties=@{DisplayName='AdShh';DisplayVersion=(Get-Item $target).VersionInfo.ProductVersion;Publisher='AdShh';InstallLocation=$dir;DisplayIcon=($target+',0');UninstallString=$uninstallCommand}
 foreach($name in $properties.Keys){New-ItemProperty -Path $uninstallKey -Name $name -Value $properties[$name] -PropertyType String -Force|Out-Null}
 foreach($name in 'NoModify','NoRepair'){New-ItemProperty -Path $uninstallKey -Name $name -Value 1 -PropertyType DWord -Force|Out-Null}
 . (Join-Path $dir 'NativeHost.ps1')
 if([version](Get-Item $target).VersionInfo.FileVersion -ge [version]'2.0.0.55'){Register-AdShhNativeHost $dir}
 else{Unregister-AdShhNativeHost $dir}
 Write-Output "Installed: $target"
}finally{$lock.Dispose()}
if(-not $NoLaunch){Start-Process -FilePath $target -ArgumentList '--background'}
