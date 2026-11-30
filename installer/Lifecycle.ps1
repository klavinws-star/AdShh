# Shared installer lifecycle helpers. No forced process termination.
function Get-InstalledAdShh {
 param([string]$Target)
 @(Get-Process -Name AdShh -ErrorAction SilentlyContinue | Where-Object { $_.Path -and [string]::Equals($_.Path,$Target,[StringComparison]::OrdinalIgnoreCase) })
}
function Stop-InstalledAdShh {
 param([string]$Target)
 $processes=@(Get-InstalledAdShh $Target)
 if($processes.Count -eq 0){return}
 if($processes.Count -ne 1){throw 'More than one installed AdShh process; close it from the tray.'}
 if(-not ('AdShhInstallerNative' -as [type])){
 Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class AdShhInstallerNative {
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern IntPtr FindWindow(string c,string n);
 [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h,out uint p);
 [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h,uint m,IntPtr w,IntPtr l);
}
'@
 }
 $p=$processes[0]
 $h=[AdShhInstallerNative]::FindWindow('AdShhNativeWindow','AdShh')
 [uint32]$owner=0
 [void][AdShhInstallerNative]::GetWindowThreadProcessId($h,[ref]$owner)
 if($h -eq 0 -or $owner -ne $p.Id){throw 'Cannot identify installed AdShh window; exit from the tray.'}
 if(-not [AdShhInstallerNative]::PostMessage($h,0x111,[IntPtr]104,[IntPtr]0)){throw 'Could not request graceful shutdown.'}
 if(-not $p.WaitForExit(10000)){throw 'AdShh did not exit; installation cancelled to protect audio state.'}
}
function Test-AdShhPackage {
 param([string]$Source,[string]$Checksum)
 if(-not (Test-Path -LiteralPath $Source -PathType Leaf) -or -not (Test-Path -LiteralPath $Checksum -PathType Leaf)){throw 'Package or checksum missing.'}
 $expected=((Get-Content -LiteralPath $Checksum -TotalCount 1).Trim() -split '\s+')[0]
 if($expected -notmatch '^[a-fA-F0-9]{64}$' -or (Get-FileHash -LiteralPath $Source -Algorithm SHA256).Hash -ne $expected){throw 'SHA-256 mismatch.'}
 if((Get-Item -LiteralPath $Source).VersionInfo.ProductName -ne 'AdShh'){throw 'Not an AdShh executable.'}
 return $expected
}
