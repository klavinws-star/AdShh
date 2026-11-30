param([Parameter(Mandatory=$true)][string]$Binary)
$ErrorActionPreference='Stop'
. (Join-Path (Split-Path $PSScriptRoot) 'installer\UpdateTrust.ps1')
$rsa=[Security.Cryptography.RSACryptoServiceProvider]::new(2048)
$rsa.PersistKeyInCsp=$false
$oid=[Security.Cryptography.CryptoConfig]::MapNameToOID('SHA256')
$passes=0
function Assert-Rejected($Name,[scriptblock]$Action){
 $rejected=$false
 try{& $Action|Out-Null}catch{$rejected=$true}
 if(-not $rejected){throw "Accepted invalid case: $Name"}
 $script:passes++;Write-Output "PASS $Name"
}
try{
 $pub=$rsa.ToXmlString($false)
 $f=Get-Item -LiteralPath $Binary
 $arch=Get-AdShhPEArchitecture $f.FullName
 $m=[ordered]@{schema=1;product='AdShh';architecture=$arch;file='AdShh.exe';version=$f.VersionInfo.ProductVersion;size=$f.Length;sha256=(Get-FileHash -LiteralPath $f.FullName).Hash}
 $bytes=[Text.Encoding]::UTF8.GetBytes(($m|ConvertTo-Json -Compress))
 $sig=$rsa.SignData($bytes,$oid)
 $ok=Test-AdShhSignedManifest $bytes $sig $pub '2.0.0-beta.42' $arch
 Test-AdShhUpdateBinary $f.FullName $ok
 $passes++;'PASS valid signed manifest and binary'
 Assert-Rejected 'same version' {Test-AdShhSignedManifest $bytes $sig $pub $m.version $arch}
 Assert-Rejected 'downgrade' {Test-AdShhSignedManifest $bytes $sig $pub '2.0.0' $arch}
 Assert-Rejected 'wrong architecture' {Test-AdShhSignedManifest $bytes $sig $pub '2.0.0-beta.42' 'other'}
 $bad=$bytes.Clone();$bad[5]=$bad[5] -bxor 1
 Assert-Rejected 'tampered manifest' {Test-AdShhSignedManifest $bad $sig $pub '2.0.0-beta.42' $arch}
 $badSig=$sig.Clone();$badSig[0]=$badSig[0] -bxor 1
 Assert-Rejected 'invalid signature' {Test-AdShhSignedManifest $bytes $badSig $pub '2.0.0-beta.42' $arch}
 Assert-Rejected 'private key rejected' {Test-AdShhSignedManifest $bytes $sig ($rsa.ToXmlString($true)) '2.0.0-beta.42' $arch}
 $wrong=($m|ConvertTo-Json|ConvertFrom-Json);$wrong.sha256='0'*64
 Assert-Rejected 'binary hash mismatch' {Test-AdShhUpdateBinary $f.FullName $wrong}
 $wrong=($m|ConvertTo-Json|ConvertFrom-Json);$wrong.version='0.0.1'
 Assert-Rejected 'binary version mismatch' {Test-AdShhUpdateBinary $f.FullName $wrong}
 if((Get-AdShhVersionOrder '2.0.0-beta.99') -ge (Get-AdShhVersionOrder '2.0.0')){throw 'bad stable order'}
 if((Get-AdShhVersionOrder '2.0.0-beta.9') -ge (Get-AdShhVersionOrder '2.0.0-beta.10')){throw 'bad beta order'}
  if((Get-AdShhVersionOrder '2.0.0-beta.999999999') -ge (Get-AdShhVersionOrder '2.0.0-rc.1')){throw 'bad beta/RC order'}
 if((Get-AdShhVersionOrder '2.0.0-rc.1') -ge (Get-AdShhVersionOrder '2.0.0-rc.2')){throw 'bad RC order'}
 if((Get-AdShhVersionOrder '2.0.0-rc.999999999') -ge (Get-AdShhVersionOrder '2.0.0')){throw 'bad RC/stable order'}
 $passes++;'PASS version ordering'
 "Update tests passed: $passes"
}finally{$rsa.Dispose()}
