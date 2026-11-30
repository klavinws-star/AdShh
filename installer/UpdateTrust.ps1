# Trusted release validation. Never execute scripts from an update package.
function Get-AdShhVersionOrder([string]$Version) {
 if($Version -notmatch '^(0|[1-9][0-9]{0,4})\.(0|[1-9][0-9]{0,4})\.(0|[1-9][0-9]{0,4})(?:-(beta|rc)\.(0|[1-9][0-9]{0,8}))?$'){throw 'Invalid release version'}
 $pre=if($Matches[4] -eq "beta"){[int]$Matches[5]}elseif($Matches[4] -eq "rc"){1000000000+[int]$Matches[5]}else{[int]::MaxValue}
 return [version]::new([int]$Matches[1],[int]$Matches[2],[int]$Matches[3],$pre)
}
function Get-AdShhPEArchitecture([string]$Path) {
 $f=[IO.File]::OpenRead($Path);$r=[IO.BinaryReader]::new($f)
 try{
  if($f.Length -lt 64 -or $r.ReadUInt16() -ne 0x5A4D){throw 'Invalid PE'}
  $f.Position=60;$off=$r.ReadInt32()
  if($off -lt 64 -or $off -gt ($f.Length-6)){throw 'Invalid PE offset'}
  $f.Position=$off;if($r.ReadUInt32() -ne 0x4550){throw 'Invalid PE signature'}
  switch($r.ReadUInt16()){0x8664{'amd64'};0xAA64{'arm64'};0x14c{'386'};default{throw 'Unsupported PE architecture'}}
 }finally{$r.Dispose();$f.Dispose()}
}
function Test-AdShhSignedManifest([byte[]]$Bytes,[byte[]]$Signature,[string]$TrustedPublicKey,[string]$CurrentVersion,[string]$Architecture){
 if($Bytes.Length -gt 65536 -or $Bytes.Length -eq 0 -or $Signature.Length -gt 1024){throw 'Invalid manifest size'}
 $rsa=[Security.Cryptography.RSACryptoServiceProvider]::new()
 try{
  $rsa.PersistKeyInCsp=$false;$rsa.FromXmlString($TrustedPublicKey)
  if($rsa.KeySize -lt 2048 -or -not $rsa.PublicOnly){throw 'Expected RSA public key, minimum 2048 bits'}
  if(-not $rsa.VerifyData($Bytes,[Security.Cryptography.CryptoConfig]::MapNameToOID('SHA256'),$Signature)){throw 'Release signature invalid'}
 }finally{$rsa.Dispose()}
 $m=[Text.UTF8Encoding]::new($false,$true).GetString($Bytes)|ConvertFrom-Json
 if($m.schema -ne 1 -or $m.product -cne 'AdShh' -or $m.architecture -cne $Architecture -or $m.file -cne 'AdShh.exe'){throw 'Incompatible release manifest'}
 if($m.sha256 -notmatch '^[a-fA-F0-9]{64}$' -or $m.size -isnot [ValueType] -or $m.size -lt 1024 -or $m.size -gt 67108864 -or [double]$m.size -ne [Math]::Floor([double]$m.size)){throw 'Invalid artifact metadata'}
 if((Get-AdShhVersionOrder $m.version) -le (Get-AdShhVersionOrder $CurrentVersion)){throw 'Update is not newer'}
 return $m
}
function Test-AdShhUpdateBinary([string]$Path,$Manifest){
 $f=Get-Item -LiteralPath $Path
 if($f.Length -ne $Manifest.size -or (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash -ne $Manifest.sha256){throw 'Update binary hash or size mismatch'}
 if($f.VersionInfo.ProductName -cne 'AdShh' -or $f.VersionInfo.ProductVersion -cne $Manifest.version -or (Get-AdShhPEArchitecture $Path) -cne $Manifest.architecture){throw 'Update executable identity mismatch'}
}
