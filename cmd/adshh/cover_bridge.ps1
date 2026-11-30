$ErrorActionPreference='Stop'
[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
$r=@{Source='';Title='';Artist='';Album='';Art='';ArtState='session-error'}
$stream=$null;$bitmap=$null;$output=$null;$reader=$null;$managed=$null
try {
 Add-Type -AssemblyName System.Runtime.WindowsRuntime
 $null=[Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager,Windows.Media.Control,ContentType=WindowsRuntime]
 $null=[Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties,Windows.Media.Control,ContentType=WindowsRuntime]
 $null=[Windows.Storage.Streams.IRandomAccessStreamWithContentType,Windows.Storage.Streams,ContentType=WindowsRuntime]
 $null=[Windows.Storage.Streams.InMemoryRandomAccessStream,Windows.Storage.Streams,ContentType=WindowsRuntime]
 $null=[Windows.Storage.Streams.DataReader,Windows.Storage.Streams,ContentType=WindowsRuntime]
 $null=[Windows.Graphics.Imaging.BitmapDecoder,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
 $null=[Windows.Graphics.Imaging.BitmapEncoder,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
 $null=[Windows.Graphics.Imaging.SoftwareBitmap,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
 $null=[Windows.Graphics.Imaging.BitmapTransform,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
 $null=[Windows.Graphics.Imaging.BitmapPixelFormat,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
 $null=[Windows.Graphics.Imaging.BitmapAlphaMode,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
 $null=[Windows.Graphics.Imaging.ExifOrientationMode,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
 $null=[Windows.Graphics.Imaging.ColorManagementMode,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
 $methods=[System.WindowsRuntimeSystemExtensions].GetMethods()
 $asTask=$methods | Where-Object { $_.Name -eq 'AsTask' -and $_.IsGenericMethod -and $_.GetGenericArguments().Count -eq 1 -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation`1' } | Select-Object -First 1
 $asAction=$methods | Where-Object { $_.Name -eq 'AsTask' -and -not $_.IsGenericMethod -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncAction' } | Select-Object -First 1
 function Await($op,[type]$type) {
  $task=$asTask.MakeGenericMethod($type).Invoke($null,@($op))
  if(-not $task.Wait(3000)){throw 'WinRT timeout'}
  return $task.Result
 }
 function AwaitAction($op) {
  $task=$asAction.Invoke($null,@($op));if(-not $task.Wait(3000)){throw 'WinRT timeout'}
 }
 $mgr=Await ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager]::RequestAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager])
 $sessions=@($mgr.GetSessions() | Where-Object { $_.SourceAppUserModelId -in @('Spotify.exe','Spotify','SpotifyAB.SpotifyMusic_zpdnekdrzrea0!Spotify') })
 if($sessions.Count -eq 0){$r.ArtState='no-session'}
 elseif($sessions.Count -ne 1){$r.ArtState='multiple-sessions'}
 else {
  $s=$sessions[0];$m=Await ($s.TryGetMediaPropertiesAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties])
  $r.Source=[string]$s.SourceAppUserModelId;$r.Title=[string]$m.Title;$r.Artist=[string]$m.Artist;$r.Album=[string]$m.AlbumTitle
  $r.ArtState='no-thumbnail'
  if($null -ne $m.Thumbnail){
   $r.ArtState='open-error'
   $stream=Await ($m.Thumbnail.OpenReadAsync()) ([Windows.Storage.Streams.IRandomAccessStreamWithContentType])
   if($stream.Size -eq 0){$r.ArtState='empty-stream'}
   elseif($stream.Size -gt 8388608){$r.ArtState='too-large'}
   else {
    $r.ArtState='codec-error'
    $decoder=Await ([Windows.Graphics.Imaging.BitmapDecoder]::CreateAsync($stream)) ([Windows.Graphics.Imaging.BitmapDecoder])
    $w=[long]$decoder.PixelWidth;$h=[long]$decoder.PixelHeight
    if($w -lt 1 -or $h -lt 1 -or $w -gt 8192 -or $h -gt 8192){$r.ArtState='invalid-size'}
    else {
     $scale=[Math]::Min(1.0,256.0/[Math]::Max($w,$h));$transform=[Windows.Graphics.Imaging.BitmapTransform]::new()
     $transform.ScaledWidth=[uint32][Math]::Max(1,[Math]::Round($w*$scale));$transform.ScaledHeight=[uint32][Math]::Max(1,[Math]::Round($h*$scale))
     $bitmap=Await ($decoder.GetSoftwareBitmapAsync([Windows.Graphics.Imaging.BitmapPixelFormat]::Bgra8,[Windows.Graphics.Imaging.BitmapAlphaMode]::Premultiplied,$transform,[Windows.Graphics.Imaging.ExifOrientationMode]::IgnoreExifOrientation,[Windows.Graphics.Imaging.ColorManagementMode]::ColorManageToSRgb)) ([Windows.Graphics.Imaging.SoftwareBitmap])
     $r.ArtState='encode-error';$output=[Windows.Storage.Streams.InMemoryRandomAccessStream]::new()
     $encoder=Await ([Windows.Graphics.Imaging.BitmapEncoder]::CreateAsync([Windows.Graphics.Imaging.BitmapEncoder]::PngEncoderId,$output)) ([Windows.Graphics.Imaging.BitmapEncoder])
     $encoder.SetSoftwareBitmap($bitmap);AwaitAction ($encoder.FlushAsync())
     $r.ArtState='read-error';$size=[long]$output.Size
     if($size -eq 0){$r.ArtState='empty-stream'}elseif($size -gt 1048576){$r.ArtState='too-large'}else{
      $bytes=[byte[]]::new([int]$size);$offset=0
      try {
       $output.Seek(0);$managed=[System.IO.WindowsRuntimeStreamExtensions]::AsStreamForRead($output)
       while($offset -lt $size){$n=$managed.Read($bytes,$offset,[int]($size-$offset));if($n -le 0){break};$offset+=$n}
      }catch{$offset=0}
      if($offset -ne $size){
       $reader=[Windows.Storage.Streams.DataReader]::new($output.GetInputStreamAt(0))
       $n=Await ($reader.LoadAsync([uint32]$size)) ([uint32])
       if($n -eq $size){$reader.ReadBytes($bytes);$offset=$n}
      }
      if($offset -ne $size){$r.ArtState='partial-read'}else{$r.Art=[Convert]::ToBase64String($bytes);$r.ArtState='ready'}
     }
    }
   }
  }
 }
}catch{}finally{
 foreach($resource in @($reader,$managed,$bitmap,$output,$stream)){if($null -ne $resource){try{$resource.Dispose()}catch{}}}
 [Console]::WriteLine(($r | ConvertTo-Json -Compress))
}
