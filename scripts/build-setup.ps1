param([Parameter(Mandatory=$true)][string]$Go,[Parameter(Mandatory=$true)][string]$Output)
$ErrorActionPreference='Stop'
$root=Split-Path $PSScriptRoot -Parent
Set-Location $root
New-Item -ItemType Directory -Force $Output|Out-Null
$stage=Join-Path $Output 'payload'
New-Item -ItemType Directory -Force $stage|Out-Null
$env:CGO_ENABLED='0'
& $Go test ./...
if($LASTEXITCODE -ne 0){throw 'Go tests failed'}
& $Go build -trimpath -ldflags '-s -w -H windowsgui' -o (Join-Path $stage 'AdShh.exe') ./cmd/adshh
if($LASTEXITCODE -ne 0){throw 'Go build failed'}
if((Get-Item (Join-Path $stage 'AdShh.exe')).VersionInfo.ProductName -ne 'AdShh'){throw 'Missing EXE version resource'}
Copy-Item (Join-Path $root 'installer\*.ps1') $stage -Force
Copy-Item (Join-Path $root 'installer\*.cmd') $stage -Force
Copy-Item (Join-Path $root 'installer\Setup.ico'),(Join-Path $root 'installer\SetupLogo.png') $stage -Force
Copy-Item (Join-Path $root 'browser-extension') $stage -Recurse -Force
Copy-Item (Join-Path $root 'SECURITY.md'),(Join-Path $root 'docs/development/rc1-acceptance.md'),(Join-Path $root 'CHANGELOG.md'),(Join-Path $root 'LICENSE') $stage
$hash=(Get-FileHash (Join-Path $stage 'AdShh.exe')).Hash.ToLowerInvariant()
Set-Content (Join-Path $stage 'SHA256SUMS.txt') "$hash  AdShh.exe" -Encoding ASCII
Add-Type -AssemblyName System.IO.Compression.FileSystem
$payload=Join-Path $Output 'payload.zip'
if(Test-Path $payload){Remove-Item $payload -Force}
[IO.Compression.ZipFile]::CreateFromDirectory($stage,$payload,[IO.Compression.CompressionLevel]::Optimal,$false)
$csc=Join-Path $env:windir 'Microsoft.NET\Framework64\v4.0.30319\csc.exe'
$exe=Join-Path $Output 'AdShh-Setup.exe'
$icon=Join-Path $root 'installer\Setup.ico'
$source=Join-Path $root 'installer\SetupLauncher.cs'
$versionInfo=(Get-Item (Join-Path $stage 'AdShh.exe')).VersionInfo
$metadata=Join-Path $Output 'SetupAssemblyInfo.cs'
@("using System.Reflection;",'[assembly: AssemblyTitle("AdShh Setup")]', '[assembly: AssemblyProduct("AdShh")]', ('[assembly: AssemblyVersion("'+$versionInfo.FileVersion+'")]'), ('[assembly: AssemblyFileVersion("'+$versionInfo.FileVersion+'")]'), ('[assembly: AssemblyInformationalVersion("'+$versionInfo.ProductVersion+'")]')) | Set-Content $metadata -Encoding ascii
& $csc /nologo /target:winexe /platform:anycpu /optimize+ /r:System.Windows.Forms.dll /r:System.IO.Compression.dll /r:System.IO.Compression.FileSystem.dll "/win32icon:$icon" "/resource:$payload,AdShh.Payload" "/out:$exe" $source $metadata
if($LASTEXITCODE -ne 0){throw 'Setup build failed'}
Get-FileHash $exe
'BUILD COMPLETE'
