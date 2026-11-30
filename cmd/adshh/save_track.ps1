$ErrorActionPreference='Stop'
[Console]::InputEncoding=[Text.UTF8Encoding]::new($false)
[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
$attempted=$false
try {
 $q=ConvertFrom-Json ([Console]::ReadLine())
 Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
 $A=[System.Windows.Automation.AutomationElement]
 $scope=[System.Windows.Automation.TreeScope]::Descendants
 $bc=[System.Windows.Automation.PropertyCondition]::new($A::ControlTypeProperty,[System.Windows.Automation.ControlType]::Button)
 # Only explicit Liked Songs states. Generic library membership can mean another playlist.
 $add=@('Add to Liked Songs','Save to Liked Songs','Add to your Liked Songs','Добавить в «Любимые треки»','Добавить в «Любимые песни»','Сохранить в любимые треки','Сохранить в понравившиеся треки','Добавить в любимые треки','Добавить в понравившиеся треки','Добавить в любимые песни','Добавить в плейлист «Любимые треки»','Добавить в плейлист «Любимые песни»')
 $saved=@('Remove from Liked Songs','Remove from your Liked Songs','Удалить из «Любимые треки»','Удалить из «Любимых треков»','Удалить из «Любимые песни»','Удалить из любимых треков','Удалить из понравившихся треков','Удалить из любимых песен','Added to Liked Songs','Добавлено в любимые треки','Удалить из плейлиста «Любимые треки»','Удалить из плейлиста «Любимые песни»','Любимые треки Удалить из плейлиста «Любимые треки»','Liked Songs Remove from Liked Songs')
 $generic=@('Add to playlist','Добавить в плейлист')
 $likedNames=@('Liked Songs','Любимые треки','Любимые песни')
 function Norm([string]$s){return (($s -replace '\s+',' ').Trim().ToLowerInvariant())}
 $titles=@(foreach($sep in @(' - ',' — ',' – ')){Norm ($q.Artist+$sep+$q.Title);Norm ($q.Title+$sep+$q.Artist)})
 function FindTarget {
  $hits=@()
  foreach($p in @(Get-Process -Name Spotify -ErrorAction SilentlyContinue)){
   if($p.MainWindowHandle -eq 0 -or (Norm $p.MainWindowTitle) -notin $titles){continue}
   $root=$A::FromHandle($p.MainWindowHandle)
   $r=$root.Current.BoundingRectangle
   if($r.IsEmpty -or $r.Width -lt 200 -or $r.Height -lt 100){continue}
   foreach($b in $root.FindAll($scope,$bc)){
    $name=$b.Current.Name;$bounds=$b.Current.BoundingRectangle
    # Some Chromium versions expose the explicit action as HelpText rather than Name.
    $help=$b.Current.HelpText
    if($name -notin $add -and $name -notin $saved -and ($help -in $add -or $help -in $saved)){$name=$help}
    if($b.Current.IsOffscreen -or -not $b.Current.IsEnabled -or $bounds.IsEmpty){continue}
    # Now Playing bar only, allow for high-DPI scaling.
    if($bounds.Left -lt $r.Left -or $bounds.Right -gt ($r.Left+$r.Width*0.49) -or $bounds.Top -lt ($r.Bottom-[Math]::Max(150.0,$r.Height*0.18)) -or $bounds.Bottom -gt $r.Bottom){continue}
    if($name -in $add -or $name -in $saved -or $name -in $generic){$hits+=@{Element=$b;Name=$name;Process=$p.Id;Handle=$p.MainWindowHandle}}
   }
  }
  if($hits.Count -eq 1){return $hits[0]}
  return $null
 }
 # The current Spotify client uses a generic playlist button after a save.
 # Inspect its actual Liked Songs checkbox; generic library membership alone is not proof.
 function TargetUnchanged($h) {
  $p=Get-Process -Id $h.Process -ErrorAction SilentlyContinue
  return ($null -ne $p -and $p.MainWindowHandle -eq $h.Handle -and (Norm $p.MainWindowTitle) -in $titles)
 }
  function SameTarget($original,$candidate) {
  return ($null -ne $candidate -and $candidate.Process -eq $original.Process -and $candidate.Handle -eq $original.Handle -and (TargetUnchanged $original))
 }
 function InvokeElement($e) {
  $p=$null
  if($null -eq $e -or -not $e.Current.IsEnabled -or $e.Current.IsOffscreen -or -not $e.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$p)){return $false}
  $p.Invoke();return $true
 }
 function PlaylistCheckbox($root,$bar) {
  $cc=[System.Windows.Automation.PropertyCondition]::new($A::ControlTypeProperty,[System.Windows.Automation.ControlType]::CheckBox)
  $hits=@(foreach($e in $root.FindAll($scope,$cc)){
   $c=$e.Current;$b=$c.BoundingRectangle
   if($c.Name -in $likedNames -and $c.IsEnabled -and -not $c.IsOffscreen -and -not $b.IsEmpty -and $b.Bottom -le ($bar.Bottom+8) -and $b.Right -ge ($bar.Left-32) -and $b.Left -le ($bar.Right+64)){$e}
  })
  if($hits.Count -eq 1){return $hits[0]};return $null
 }
 function PlaylistFooter($root,$box,$labels) {
  $r=$box.Current.BoundingRectangle
  $hits=@(foreach($e in $root.FindAll($scope,$bc)){
   $c=$e.Current;$b=$c.BoundingRectangle
   if($c.Name -in $labels -and $c.IsEnabled -and -not $c.IsOffscreen -and -not $b.IsEmpty -and $b.Left -ge ($r.Left-12) -and $b.Right -le ($r.Right+12) -and $b.Top -ge $r.Bottom){$e}
  })
  if($hits.Count -eq 1){return $hits[0]};return $null
 }
 function ConfirmPlaylistMembership($h,[bool]$allowAdd) {
  if(-not (TargetUnchanged $h)){return 'track-changed'}
  $root=$A::FromHandle($h.Handle);$bar=$h.Element.Current.BoundingRectangle
  # Do not interact with a menu that was already open before our request.
  if($null -ne (PlaylistCheckbox $root $bar)){return 'unconfirmed'}
  if($h.Element.Current.Name -notin $generic -or -not (InvokeElement $h.Element)){return 'unconfirmed'}
  $box=$null
  for($j=0;$j -lt 6;$j++){
   if(-not (TargetUnchanged $h)){return 'track-changed'}
   $box=PlaylistCheckbox $root $bar
   if($null -ne $box){break};Start-Sleep -Milliseconds 100
  }
  if($null -eq $box){return 'unconfirmed'}
  $toggle=$null
  if(-not $box.TryGetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern,[ref]$toggle)){return 'unconfirmed'}
  $state=$toggle.Current.ToggleState.ToString()
  if($state -eq 'On' -or -not $allowAdd){
   if(TargetUnchanged $h){$cancel=PlaylistFooter $root $box @('Cancel','Отмена');if($null -ne $cancel){$null=InvokeElement $cancel}}
   if($state -eq 'On'){return 'saved'};if($state -eq 'Off'){return 'not-saved'};return 'unconfirmed'
  }
  if($state -ne 'Off' -or -not (TargetUnchanged $h)){return 'unconfirmed'}
  # Only an explicitly unchecked Liked Songs checkbox may be changed.
  $toggle.Toggle()
  Start-Sleep -Milliseconds 150
  if(-not (TargetUnchanged $h)){return 'track-changed'}
  $box=PlaylistCheckbox $root $bar
  $verify=$null
  if($null -eq $box -or -not $box.TryGetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern,[ref]$verify) -or $verify.Current.ToggleState.ToString() -ne 'On'){return 'unconfirmed'}
  $done=PlaylistFooter $root $box @('Done','Готово')
  if($null -eq $done -or -not (TargetUnchanged $h) -or -not (InvokeElement $done)){return 'unconfirmed'}
  Start-Sleep -Milliseconds 250
  if(-not (TargetUnchanged $h)){return 'track-changed'}
  $v=FindTarget
  if(SameTarget $h $v){
   if($v.Name -in $saved){return 'saved'}
   if($v.Name -in $generic){return (ConfirmPlaylistMembership $v $false)}
  }
  return 'unconfirmed'
 }
 # Context fallback: focus only the exact track title in the foreground
 # Now Playing bar. Shift+F10 merely opens its context menu, not a like toggle.
 # Never invoke a generic library or playlist toggle.
 if($q.ContextMenu){
  Add-Type -AssemblyName System.Windows.Forms
  Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public static class AdShhFocus { [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow(); }'
  $fg=[AdShhFocus]::GetForegroundWindow()
  $ps=@(Get-Process -Name Spotify -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowHandle -eq $fg -and (Norm $_.MainWindowTitle) -in $titles })
  if($ps.Count -ne 1){[Console]::WriteLine('fallback');exit}
  $proc=$ps[0];$root=$A::FromHandle($fg);$r=$root.Current.BoundingRectangle
  if($r.IsEmpty -or $r.Width -lt 200 -or $r.Height -lt 100){[Console]::WriteLine('fallback');exit}
  function StillCurrent {
   $p=Get-Process -Id $proc.Id -ErrorAction SilentlyContinue
   return ($null -ne $p -and $p.MainWindowHandle -eq $fg -and [AdShhFocus]::GetForegroundWindow() -eq $fg -and (Norm $p.MainWindowTitle) -in $titles)
  }
  $nameCondition=[System.Windows.Automation.PropertyCondition]::new($A::NameProperty,[string]$q.Title)
  $targets=@(foreach($e in $root.FindAll($scope,$nameCondition)){
   $c=$e.Current;$b=$c.BoundingRectangle
   if($c.IsKeyboardFocusable -and $c.IsEnabled -and -not $c.IsOffscreen -and -not $b.IsEmpty -and $b.Left -ge $r.Left -and $b.Right -le ($r.Left+$r.Width*0.49) -and $b.Top -ge ($r.Bottom-[Math]::Max(150.0,$r.Height*0.18)) -and $b.Bottom -le $r.Bottom){$e}
  })
  if($targets.Count -ne 1 -or -not (StillCurrent)){[Console]::WriteLine('fallback');exit}
  $target=$targets[0];$target.SetFocus()
  Start-Sleep -Milliseconds 80
  $focused=$A::FocusedElement
  if(-not (StillCurrent) -or $null -eq $focused -or ($focused.GetRuntimeId() -join ',') -ne ($target.GetRuntimeId() -join ',')){[Console]::WriteLine('fallback');exit}
  [System.Windows.Forms.SendKeys]::SendWait('+{F10}')
  $menuCondition=[System.Windows.Automation.PropertyCondition]::new($A::ControlTypeProperty,[System.Windows.Automation.ControlType]::MenuItem)
  $items=@()
  for($i=0;$i -lt 8;$i++){
   if(-not (StillCurrent)){[Console]::WriteLine('track-changed');exit}
   $items=@(foreach($e in $root.FindAll($scope,$menuCondition)){
    $c=$e.Current
    if(-not $c.IsOffscreen -and $c.IsEnabled -and ($c.Name -in $add -or $c.Name -in $saved)){$e}
   })
   if($items.Count -gt 0){break};Start-Sleep -Milliseconds 80
  }
  if($items.Count -ne 1){[Console]::WriteLine('fallback');exit}
  $item=$items[0]
  if($item.Current.Name -in $saved){[Console]::WriteLine('saved');exit}
  if($q.ReadOnly -or -not (StillCurrent) -or $item.Current.Name -notin $add){[Console]::WriteLine('fallback');exit}
  $pattern=$null
  if(-not $item.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$pattern)){[Console]::WriteLine('fallback');exit}
  $attempted=$true
  if(-not (StillCurrent)){[Console]::WriteLine('track-changed');exit}
  $pattern.Invoke()
  # The menu may close after invocation. Require an explicit liked state
  # before reporting success; otherwise the operation is never retried.
  for($i=0;$i -lt 5;$i++){
   Start-Sleep -Milliseconds 180
   if(-not (StillCurrent)){break}
   $v=FindTarget
   if($null -ne $v -and $v.Process -eq $proc.Id -and $v.Handle -eq $fg -and (StillCurrent) -and $v.Name -in $saved){[Console]::WriteLine('saved');exit}
   if($null -ne $v -and $v.Process -eq $proc.Id -and $v.Handle -eq $fg -and (StillCurrent) -and $v.Name -in $generic){[Console]::WriteLine((ConfirmPlaylistMembership $v $false));exit}
  }
  [Console]::WriteLine('unconfirmed');exit
 }
 $h=FindTarget
 if($null -eq $h){[Console]::WriteLine('fallback');exit}
 if(-not (TargetUnchanged $h)){[Console]::WriteLine('track-changed');exit}
 if($h.Name -in $saved){[Console]::WriteLine('saved');exit}
 if($h.Name -in $generic){$attempted=$true;[Console]::WriteLine((ConfirmPlaylistMembership $h (-not $q.ReadOnly)));exit}
 if($q.ReadOnly){[Console]::WriteLine('not-saved');exit}
 $p=Get-Process -Id $h.Process
 if(-not (TargetUnchanged $h) -or ($h.Element.Current.Name -notin $add -and ($h.Element.Current.Name -in $saved -or $h.Element.Current.HelpText -notin $add))){[Console]::WriteLine('track-changed');exit}
 $pattern=$null
 if(-not $h.Element.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$pattern)){[Console]::WriteLine('fallback');exit}
 # Never send a toggle after an invocation that might have succeeded.
 if(-not (TargetUnchanged $h)){[Console]::WriteLine('track-changed');exit}
 $attempted=$true
 $pattern.Invoke()
 for($i=0;$i -lt 5;$i++){
  Start-Sleep -Milliseconds 180
  if(-not (TargetUnchanged $h)){[Console]::WriteLine('track-changed');exit}
  $v=FindTarget
  if((SameTarget $h $v) -and $v.Name -in $saved){[Console]::WriteLine('saved');exit}
   if((SameTarget $h $v) -and $v.Name -in $generic){[Console]::WriteLine((ConfirmPlaylistMembership $v $false));exit}
 }
 [Console]::WriteLine('unconfirmed')
}catch{if($attempted){[Console]::WriteLine('unconfirmed')}else{[Console]::WriteLine('fallback')}}
