$ErrorActionPreference='Stop'
[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
$r=@{Source='';Title='';Artist='';Album='';Art='';ArtState='session-error'}
$stream=$null;$reader=$null;$managed=$null;$inputStream=$null
try {
 Add-Type -AssemblyName System.Runtime.WindowsRuntime
 $null=[Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager,Windows.Media.Control,ContentType=WindowsRuntime]
 $null=[Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties,Windows.Media.Control,ContentType=WindowsRuntime]
 $null=[Windows.Storage.Streams.IRandomAccessStreamWithContentType,Windows.Storage.Streams,ContentType=WindowsRuntime]
 $null=[Windows.Storage.Streams.DataReader,Windows.Storage.Streams,ContentType=WindowsRuntime]
 $asTask=[System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.IsGenericMethod -and $_.GetGenericArguments().Count -eq 1 -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation`1' } | Select-Object -First 1
 function Await($op,[type]$type) {
  $task=$asTask.MakeGenericMethod($type).Invoke($null,@($op));if(-not $task.Wait(3000)){throw 'WinRT timeout'};return $task.Result
 }
 $mgr=Await ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager]::RequestAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager])
 $sessions=@($mgr.GetSessions() | Where-Object { $_.SourceAppUserModelId -in @('Spotify.exe','Spotify','SpotifyAB.SpotifyMusic_zpdnekdrzrea0!Spotify') })
 if($sessions.Count -eq 0){$r.ArtState='no-session'}elseif($sessions.Count -ne 1){$r.ArtState='multiple-sessions'}else{
  $s=$sessions[0];$m=Await ($s.TryGetMediaPropertiesAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties])
  $r.Source=[string]$s.SourceAppUserModelId;$r.Title=[string]$m.Title;$r.Artist=[string]$m.Artist;$r.Album=[string]$m.AlbumTitle
  $r.ArtState='no-thumbnail'
  if($null -ne $m.Thumbnail){
   $r.ArtState='open-error';$stream=Await ($m.Thumbnail.OpenReadAsync()) ([Windows.Storage.Streams.IRandomAccessStreamWithContentType])
   $size=[long]$stream.Size
   if($size -eq 0){$r.ArtState='empty-stream'}elseif($size -gt 1048576){$r.ArtState='too-large'}else{
    $r.ArtState='read-error';$bytes=[byte[]]::new([int]$size);$offset=0
    try {
     $inputStream=$stream.GetInputStreamAt(0)
     $reader=[Windows.Storage.Streams.DataReader]::new($inputStream)
     $n=Await ($reader.LoadAsync([uint32]$size)) ([uint32])
     if($n -eq $size){$reader.ReadBytes($bytes);$offset=$n}
    }catch{$offset=0}
    if($offset -ne $size){
     try{
      $stream.Seek(0);$managed=[System.IO.WindowsRuntimeStreamExtensions]::AsStreamForRead($stream);$offset=0
      while($offset -lt $size){$n=$managed.Read($bytes,$offset,[int]($size-$offset));if($n -le 0){break};$offset+=$n}
     }catch{$offset=0}
    }
    if($offset -ne $size){$r.ArtState='partial-read'}else{$r.Art=[Convert]::ToBase64String($bytes);$r.ArtState='ready'}
   }
  }
 }
}catch{}finally{
 foreach($resource in @($reader,$inputStream,$managed,$stream)){if($null -ne $resource){try{$resource.Dispose()}catch{}}}
 [Console]::WriteLine(($r | ConvertTo-Json -Compress))
}
