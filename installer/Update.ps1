param(
 [string]$PackageDir,
 [string]$FeedUri,
 [string]$TrustedKeyPath = (Join-Path $PSScriptRoot 'update-public-key.xml'),
 [switch]$Apply
)
$ErrorActionPreference='Stop'
. (Join-Path $PSScriptRoot 'UpdateTrust.ps1')
if([bool]$PackageDir -eq [bool]$FeedUri){throw 'Specify exactly one local package directory or HTTPS feed URI'}
if(-not(Test-Path -LiteralPath $TrustedKeyPath -PathType Leaf)){throw 'Trusted update public key has not been provisioned'}
$keyFile=Get-Item -LiteralPath $TrustedKeyPath
if($keyFile.Length -gt 16384){throw 'Public key too large'}
$key=[IO.File]::ReadAllText($keyFile.FullName)
$installed=Join-Path $env:LOCALAPPDATA 'AdShh\AdShh.exe'
if(-not(Test-Path -LiteralPath $installed -PathType Leaf)){throw 'AdShh is not installed'}
$version=(Get-Item -LiteralPath $installed).VersionInfo.ProductVersion
$arch=Get-AdShhPEArchitecture $installed
$stage=Join-Path ([IO.Path]::GetTempPath()) ('AdShh-update-'+[guid]::NewGuid().ToString('N'))
function Read-BoundedFile([string]$Path,[long]$Max){
 $f=Get-Item -LiteralPath $Path
 if($f.Length -gt $Max){throw 'File too large'}
 return ,([IO.File]::ReadAllBytes($f.FullName))
}
function Save-FeedFile([uri]$Base,[string]$Name,[string]$Target,[long]$Max){
 $url=[uri]::new($Base,$Name)
 $req=[Net.HttpWebRequest]::Create($url)
 $req.AllowAutoRedirect=$false;$req.Timeout=15000;$req.ReadWriteTimeout=15000
 $req.UseDefaultCredentials=$false;$req.Credentials=$null
 $res=$req.GetResponse()
 try{
  if([int]$res.StatusCode -ne 200 -or $res.ContentLength -gt $Max){throw 'Invalid feed response'}
  $inputStream=$res.GetResponseStream()
  try{
   $out=[IO.File]::Create($Target)
   try{
    $buf=New-Object byte[] 65536;$total=0L
    while(($n=$inputStream.Read($buf,0,$buf.Length)) -gt 0){
     $total+=$n;if($total -gt $Max){throw 'Feed file exceeds size limit'}
     $out.Write($buf,0,$n)
    }
   }finally{$out.Dispose()}
  }finally{$inputStream.Dispose()}
 }finally{$res.Dispose()}
}
try{
 New-Item -ItemType Directory -Path $stage|Out-Null
 if($FeedUri){
  $base=[uri]$FeedUri
  if(-not $base.IsAbsoluteUri -or $base.Scheme -cne 'https' -or $base.UserInfo -or $base.Query -or $base.Fragment -or -not $base.AbsolutePath.EndsWith('/')){throw 'Use a trusted HTTPS directory URI ending in /'}
  Save-FeedFile $base 'manifest.json' (Join-Path $stage 'manifest.json') 65536
  Save-FeedFile $base 'manifest.sig' (Join-Path $stage 'manifest.sig') 1024
  $manifestDir=$stage
 }else{
  $manifestDir=(Resolve-Path -LiteralPath $PackageDir).Path
  if([IO.Path]::GetFullPath($keyFile.FullName).StartsWith([IO.Path]::GetFullPath($manifestDir).TrimEnd('\')+'\',[StringComparison]::OrdinalIgnoreCase)){throw 'Trust key must be provisioned independently of the update package'}
 }
 $bytes=Read-BoundedFile (Join-Path $manifestDir 'manifest.json') 65536
 $sig=Read-BoundedFile (Join-Path $manifestDir 'manifest.sig') 1024
 $m=Test-AdShhSignedManifest $bytes $sig $key $version $arch
 if(-not $Apply){Write-Output ('Verified update available: '+$m.version);return}
 $payload=Join-Path $stage 'AdShh.exe'
 if($FeedUri){Save-FeedFile $base 'AdShh.exe' $payload ([long]$m.size)}
 else{
  $src=Join-Path $manifestDir 'AdShh.exe'
  if((Get-Item -LiteralPath $src).Length -ne $m.size){throw 'Update size mismatch'}
  Copy-Item -LiteralPath $src -Destination $payload
 }
 Test-AdShhUpdateBinary $payload $m
 Set-Content -LiteralPath (Join-Path $stage 'SHA256SUMS.txt') -Value $m.sha256 -Encoding ASCII
 # Use only the installed, trusted installer. Never execute update-package scripts.
 & (Join-Path $PSScriptRoot 'Install.ps1') -PayloadDirectory $stage
}finally{
 if(Test-Path -LiteralPath $stage -PathType Container){Remove-Item -LiteralPath $stage -Recurse -Force}
}
