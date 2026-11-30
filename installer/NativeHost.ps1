function Assert-AdShhNativeHostAvailable([string]$Dir) {
 $manifest=Join-Path $Dir 'browser-native-host.json'
 foreach($key in Get-AdShhNativeKeys){
  if(Test-Path $key){
   $existing=(Get-Item $key).GetValue('')
   if($existing -and $existing -ne $manifest){throw 'Native host name is registered to another location'}
  }
 }
}
# Per-user browser integration. No browser settings or other extensions are changed.
function Get-AdShhNativeKeys {
 @('HKCU:\Software\Google\Chrome\NativeMessagingHosts\com.adshh.status','HKCU:\Software\Microsoft\Edge\NativeMessagingHosts\com.adshh.status')
}
function Register-AdShhNativeHost([string]$Dir) {
 $manifest=Join-Path $Dir 'browser-native-host.json'
 $exe=Join-Path $Dir 'AdShh.exe'
 if(-not(Test-Path -LiteralPath $exe -PathType Leaf)){throw 'Native host executable missing'}
 $data=[ordered]@{name='com.adshh.status';description='AdShh browser status';path=$exe;type='stdio';allowed_origins=@('chrome-extension://bkjjeakceligknaepnllflokglejcjgh/')}
 Assert-AdShhNativeHostAvailable $Dir
 [IO.File]::WriteAllText($manifest,($data|ConvertTo-Json -Depth 5),[Text.UTF8Encoding]::new($false))
 foreach($key in Get-AdShhNativeKeys){
  if(-not(Test-Path $key)){New-Item -Path $key -Force|Out-Null}
  Set-Item -Path $key -Value $manifest
 }
}
function Unregister-AdShhNativeHost([string]$Dir) {
 $manifest=Join-Path $Dir 'browser-native-host.json'
 foreach($key in Get-AdShhNativeKeys){
  if((Test-Path $key) -and (Get-Item $key).GetValue('') -eq $manifest){Remove-Item -Path $key -Force}
 }
 if(Test-Path -LiteralPath $manifest -PathType Leaf){Remove-Item -LiteralPath $manifest -Force}
}
