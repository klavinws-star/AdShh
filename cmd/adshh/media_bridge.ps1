$ErrorActionPreference='Stop'
[Console]::InputEncoding = [Text.UTF8Encoding]::new($false)
[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$null=[Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager,Windows.Media.Control,ContentType=WindowsRuntime]
$null=[Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties,Windows.Media.Control,ContentType=WindowsRuntime]
$null=[Windows.Media.MediaPlaybackAutoRepeatMode,Windows.Media,ContentType=WindowsRuntime]
$asTask=[System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.IsGenericMethod -and $_.GetGenericArguments().Count -eq 1 -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation`1' } | Select-Object -First 1
function Await($op,[type]$type) {
 $task=$asTask.MakeGenericMethod($type).Invoke($null,@($op))
 if(-not $task.Wait(2500)){throw 'WinRT timeout'}
 return $task.Result
}
$mgr=Await ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager]::RequestAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager])
while($null -ne ($line=[Console]::ReadLine())){
 try {
  $q=ConvertFrom-Json $line
  $s=$null
  foreach($candidate in $mgr.GetSessions()){
   if($candidate.SourceAppUserModelId -in @('Spotify.exe','Spotify','SpotifyAB.SpotifyMusic_zpdnekdrzrea0!Spotify')){if($null -ne $s){$s=$null;break};$s=$candidate}
  }
  if($null -eq $s){[Console]::WriteLine('{}');continue}
  $p=$s.GetPlaybackInfo();$c=$p.Controls
  $m=Await ($s.TryGetMediaPropertiesAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties])
  $seekResult=''
  if($q.Action -eq 'seek'){$seekResult='track-changed'}
  if($q.Action -and $q.Action -ne 'poll' -and $q.Source -eq $s.SourceAppUserModelId -and $q.Title -ceq $m.Title -and $q.Artist -ceq $m.Artist -and [string]$q.Album -ceq [string]$m.AlbumTitle){
   $op=$null
   switch($q.Action){
    'next' {if($c.IsNextEnabled){$op=$s.TrySkipNextAsync()}}
    'previous' {if($c.IsPreviousEnabled){$op=$s.TrySkipPreviousAsync()}}
    'play' {if($c.IsPlayPauseToggleEnabled){$op=$s.TryTogglePlayPauseAsync()}elseif($p.PlaybackStatus.ToString() -eq 'Playing' -and $c.IsPauseEnabled){$op=$s.TryPauseAsync()}elseif($p.PlaybackStatus.ToString() -ne 'Playing' -and $c.IsPlayEnabled){$op=$s.TryPlayAsync()}}
    'seek' {
     $seekResult='unsupported'
     if($c.IsPlaybackPositionEnabled){try{
      $t=$s.GetTimelineProperties();$end=$t.EndTime.Ticks;$start=$t.StartTime.Ticks
      $seekResult='invalid-timeline'
      if($end -gt $start){
       $target=[long]($start+($end-$start)*[Math]::Max(0,[Math]::Min(1,[double]$q.Fraction)))
       $lo=[Math]::Max([long]$start,[long]$t.MinSeekTime.Ticks);$hi=[Math]::Min([long]$end,[long]$t.MaxSeekTime.Ticks)
       if($hi -gt $lo){$target=[Math]::Max($lo,[Math]::Min($hi,$target))}
       if(Await ($s.TryChangePlaybackPositionAsync($target)) ([bool])){$seekResult='accepted'}else{$seekResult='declined'}
      }
     }catch{$seekResult='command-error'}}
    }
    'shuffle' {if($c.IsShuffleEnabled){$op=$s.TryChangeShuffleActiveAsync(-not $p.IsShuffleActive)}}
    'repeat' {if($c.IsRepeatEnabled){$op=$s.TryChangeAutoRepeatModeAsync([Windows.Media.MediaPlaybackAutoRepeatMode](([int]$p.AutoRepeatMode+1)%3))}}
   }
   if($null -ne $op){if(-not (Await $op ([bool]))){throw 'Command declined'}}
   $p=$s.GetPlaybackInfo();$c=$p.Controls
   $m=Await ($s.TryGetMediaPropertiesAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties])
  }
  $t=$s.GetTimelineProperties();$duration=[Math]::Max(0,($t.EndTime-$t.StartTime).TotalSeconds);$pos=($t.Position-$t.StartTime).TotalSeconds
  if($p.PlaybackStatus.ToString() -eq 'Playing'){$delta=([DateTimeOffset]::UtcNow-$t.LastUpdatedTime).TotalSeconds;if($delta -gt 0 -and $delta -lt 3600){$pos+=$delta}}
  $res=@{Source=$s.SourceAppUserModelId;Title=[string]$m.Title;Artist=[string]$m.Artist;Album=[string]$m.AlbumTitle;SeekResult=$seekResult;Status=$p.PlaybackStatus.ToString();Position=[Math]::Max(0,[Math]::Min($duration,$pos));Duration=$duration;Next=[bool]$c.IsNextEnabled;Previous=[bool]$c.IsPreviousEnabled;Play=[bool]($c.IsPlayPauseToggleEnabled -or ($p.PlaybackStatus.ToString() -eq 'Playing' -and $c.IsPauseEnabled) -or ($p.PlaybackStatus.ToString() -ne 'Playing' -and $c.IsPlayEnabled));Seek=[bool]$c.IsPlaybackPositionEnabled;Shuffle=[bool]$c.IsShuffleEnabled;Repeat=[bool]$c.IsRepeatEnabled;Shuffled=[bool]$p.IsShuffleActive;RepeatMode=[int]$p.AutoRepeatMode}
  [Console]::WriteLine(($res | ConvertTo-Json -Compress))
 }catch{[Console]::WriteLine('{"BridgeError":true}')}
}
