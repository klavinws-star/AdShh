param([switch]$Uninstall,[switch]$SmokeTest,[string]$PreviewPath,[ValidateSet("Auto","ru","en")][string]$Language="Auto")
$ErrorActionPreference='Stop'
$script:setupLanguage=if($Language -eq 'Auto'){if([Globalization.CultureInfo]::CurrentUICulture.TwoLetterISOLanguageName -eq 'ru'){'ru'}else{'en'}}else{$Language}
$setupStrings=@{
 'Не установлено'='Not installed';
 'Управление приложением'='Manage application';
 'Музыка.'='More music.';
 'Без лишнего шума.'='Less noise.';
 'ЕДИНЫЙ ДВИЖОК'='ONE ENGINE';
 'Две редакции.\nОдна технология\nзаглушения рекламы.'='Two editions.\nOne audio muting\nengine.';
 'УСТАНОВКА  /  НАСТРОЙКА'='INSTALLATION / SETUP';
 'Настройте AdShh'='Set up AdShh';
 '01   РЕДАКЦИЯ'='01   EDITION';
 'Плеер, обложки, статистика'='Player, artwork, statistics';
 'Только заглушение, работа в трее'='Ad muting, tray menu';
 '02   ПАРАМЕТРЫ'='02   OPTIONS';
 'Запускать вместе с Windows'='Start with Windows';
 'Создать ярлык на рабочем столе'='Create a desktop shortcut';
 'Запустить после установки в трее'='Launch to tray after setup';
 'Без прав администратора. Пакет не подписан.'='No administrator rights. Package is unsigned.';
 'Обновить / установить'='Update / install';
 'Установить AdShh'='Install AdShh';
 'Откат'='Rollback';
 'Удалить'='Uninstall';
 'Удаление сохранит настройки и статистику.'='Uninstall keeps settings and statistics.';
 'Выполняется операция...'='Working...';
 'Готово.'='Done.';
 'Операция успешно завершена.'='Operation completed successfully.';
 'Операция не завершена.'='Operation failed.';
 'Вернуть предыдущую версию?'='Restore the previous version?';
 'Удалить AdShh? Настройки и статистика останутся.'='Uninstall AdShh? Settings and statistics will be kept.'
}
function T([string]$s){if($script:setupLanguage -eq 'en' -and $setupStrings.ContainsKey($s)){return $setupStrings[$s]};return $s}

Add-Type -AssemblyName System.Windows.Forms,System.Drawing
[Windows.Forms.Application]::EnableVisualStyles()
try{[Windows.Forms.Application]::SetCompatibleTextRenderingDefault($false)}catch{}
$root=$PSScriptRoot
$dir=Join-Path $env:LOCALAPPDATA 'AdShh'
$target=Join-Path $dir 'AdShh.exe'
$installed=Test-Path $target
$payload=Join-Path $root 'AdShh.exe'
$hasPackage=(Test-Path (Join-Path $root 'SHA256SUMS.txt')) -and (Test-Path $payload)
$hasBackup=(Test-Path (Join-Path $dir 'AdShh.previous.exe')) -and (Test-Path (Join-Path $dir 'AdShh.previous.sha256'))
$actual=if($installed){(Get-Item $target).VersionInfo.ProductVersion}else{''}
$release=if($hasPackage){(Get-Item $payload).VersionInfo.ProductVersion}else{''}
$run=(Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run' -Name AdShh -ErrorAction SilentlyContinue).AdShh
$approval=(Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run' -Name AdShh -ErrorAction SilentlyContinue).AdShh
$startup=($run -eq ('"'+$target+'" --background')) -and (-not $approval -or $approval[0] -notin 3,7)
function Color($hex){[Drawing.ColorTranslator]::FromHtml($hex)}
$bg='#181D19';$surface='#242C25';$border='#3C493D';$cream='#F0E9D7';$muted='#A9B6A7';$accent='#C6D5B0'
$f=New-Object Windows.Forms.Form
$f.Text='AdShh | Setup';$f.ClientSize=[Drawing.Size]::new(740,570)
$f.StartPosition='CenterScreen';$f.FormBorderStyle='FixedDialog';$f.MaximizeBox=$false;$f.MinimizeBox=$false
$f.AutoScaleDimensions=[Drawing.SizeF]::new(96,96);$f.AutoScaleMode='Dpi';$f.Font=[Drawing.Font]::new('Segoe UI',10)
$f.BackColor=Color $bg;$f.ForeColor=Color $cream
$f.Icon=[Drawing.Icon]::new((Join-Path $root 'Setup.ico'))
if(-not ('AdShhSetupTheme' -as [type])){Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class AdShhSetupTheme { [DllImport("dwmapi.dll")] public static extern int DwmSetWindowAttribute(IntPtr h,int a,ref int v,int n); }'}; $f.Add_HandleCreated({try{[int]$dark=1;[void][AdShhSetupTheme]::DwmSetWindowAttribute($f.Handle,20,[ref]$dark,4)}catch{}})
function Panel($parent,$x,$y,$w,$h,$hex){
 $p=New-Object Windows.Forms.Panel
 $p.SetBounds($x,$y,$w,$h);$p.BackColor=Color $hex;$parent.Controls.Add($p);return $p
}
function Label($parent,$text,$x,$y,$w,$h,$size,$hex,[switch]$Bold){
 $l=New-Object Windows.Forms.Label
 $l.Tag=$text;$l.Text=T $text;$l.SetBounds($x,$y,$w,$h);$l.ForeColor=Color $hex
 $style=if($Bold){[Drawing.FontStyle]::Bold}else{[Drawing.FontStyle]::Regular}
 $l.Font=[Drawing.Font]::new('Segoe UI',$size,$style);$l.BackColor=[Drawing.Color]::Transparent
 $parent.Controls.Add($l);return $l
}
function Button($text,$x,$y,$w,$primary){
 $b=New-Object Windows.Forms.Button
 $b.Tag=$text;$b.Text=T $text;$b.SetBounds($x,$y,$w,43)
 $b.FlatStyle='Flat';$b.Cursor=[Windows.Forms.Cursors]::Hand
 $b.Font=[Drawing.Font]::new('Segoe UI Semibold',10)
 if($primary){$b.BackColor=Color $accent;$b.ForeColor=Color $bg;$b.FlatAppearance.BorderSize=0;$b.FlatAppearance.MouseOverBackColor=Color '#D9E4C9'}
 else{$b.BackColor=Color $surface;$b.ForeColor=Color $cream;$b.FlatAppearance.BorderColor=Color $border;$b.FlatAppearance.MouseOverBackColor=Color '#344235'}
 $f.Controls.Add($b);return $b
}
$side=Panel $f 0 0 218 570 '#222B23'
$null=Panel $f 217 0 1 570 $border
$pic=New-Object Windows.Forms.PictureBox
$pic.SetBounds(27,48,96,96);$pic.SizeMode='Zoom';$pic.Image=[Drawing.Image]::FromFile((Join-Path $root 'SetupLogo.png'));$pic.BackColor=[Drawing.Color]::Transparent;$side.Controls.Add($pic)
$null=Label $side 'AdShh' 24 163 175 47 29 $cream -Bold
$null=Label $side 'Музыка.' 27 216 172 29 15 $cream
$null=Label $side 'Без лишнего шума.' 27 247 179 56 13 $muted
$null=Panel $side 27 331 158 1 $border
$null=Label $side 'ЕДИНЫЙ ДВИЖОК' 27 348 177 20 9 $accent -Bold
$engineText=Label $side 'Две редакции.\nОдна технология\nзаглушения рекламы.' 27 378 170 88 11 $muted
$null=Label $side 'WINDOWS  •  X64' 27 524 179 24 9 $muted -Bold
$null=Label $f 'УСТАНОВКА  /  НАСТРОЙКА' 244 24 320 22 9 $accent -Bold
$langEN=Button 'EN' 621 18 42 $false;$langEN.Height=26;$langEN.AccessibleName='English';$langEN.Font=[Drawing.Font]::new('Segoe UI Semibold',9)
$langRU=Button 'RU' 670 18 42 $false;$langRU.Height=26;$langRU.AccessibleName='Русский';$langRU.Font=[Drawing.Font]::new('Segoe UI Semibold',9)
$null=Label $f 'Настройте AdShh' 242 52 475 43 23 $cream -Bold
$versionLabel=Label $f '' 245 100 468 27 10 $muted
$null=Label $f '01   РЕДАКЦИЯ' 245 136 440 23 10 $accent -Bold
$editionPath=Join-Path $dir 'edition.txt'
$edition=if((Test-Path $editionPath) -and ((Get-Content $editionPath -Raw).Trim() -eq 'Lite')){'Lite'}else{'Full'}
$cards=Panel $f 244 166 468 128 $bg
# Radio buttons remain in the same container for keyboard and accessibility.
function EditionCard($name,$description,$x){
 $r=New-Object Windows.Forms.RadioButton
 $r.Appearance='Button';$r.FlatStyle='Flat';$r.FlatAppearance.BorderSize=1;$r.FlatAppearance.BorderColor=Color $border
 $r.FlatAppearance.CheckedBackColor=Color '#364637';$r.FlatAppearance.MouseOverBackColor=Color '#303B31'
 $r.BackColor=Color $surface;$r.ForeColor=Color $cream;$r.TextAlign='TopLeft';$r.Padding=[Windows.Forms.Padding]::new(13,10,9,0)
 $r.Font=[Drawing.Font]::new('Segoe UI Semibold',11);$r.Text=$name;$r.AccessibleName=$name+' - '+$description
 $r.SetBounds($x,0,226,123);$r.Cursor=[Windows.Forms.Cursors]::Hand;$cards.Controls.Add($r)
 return $r
}
$full=EditionCard 'Full' 'Плеер, обложки, статистика' 0
$lite=EditionCard 'Lite' 'Только заглушение, работа в трее' 242
$full.Text="Full`n`nПлеер, обложки,`nстатистика"
$lite.Text="Lite`n`nЗаглушение рекламы.`nМеню в трее."
function RefreshCards { foreach($r in @($full,$lite)){$r.FlatAppearance.BorderColor=Color $(if($r.Checked){$accent}else{$border})} }
$full.Add_CheckedChanged({RefreshCards});$lite.Add_CheckedChanged({RefreshCards})
$lite.Checked=$edition -eq 'Lite';$full.Checked=-not $lite.Checked;RefreshCards
$full.Enabled=$hasPackage -and -not $Uninstall;$lite.Enabled=$full.Enabled
$null=Label $f '02   ПАРАМЕТРЫ' 245 309 440 23 10 $accent -Bold
function Option($title,$y,$checked){
 $c=New-Object Windows.Forms.CheckBox
 $c.Tag=$title;$c.Text=T $title;$c.SetBounds(245,$y,466,30);$c.Checked=$checked;$c.ForeColor=Color $cream
 $c.FlatStyle='Flat';$c.FlatAppearance.BorderColor=Color $accent;$c.FlatAppearance.CheckedBackColor=Color $accent;$c.Cursor=[Windows.Forms.Cursors]::Hand;$c.Enabled=$hasPackage -and -not $Uninstall;$f.Controls.Add($c);return $c
}
$check=Option 'Запускать вместе с Windows' 340 $startup
$desktop=Option 'Создать ярлык на рабочем столе' 375 $(if($installed){Test-Path (Join-Path ([Environment]::GetFolderPath('DesktopDirectory')) 'AdShh.lnk')}else{$true})
$launch=Option 'Запустить после установки в трее' 410 $true
$null=Panel $f 244 453 468 1 $border
$status=Label $f 'Без прав администратора. Пакет не подписан.' 245 465 468 26 9 $muted
$install=Button $(if($installed){'Обновить / установить'}else{'Установить AdShh'}) 244 509 240 $true
$rollback=Button 'Откат' 494 509 100 $false
$remove=Button 'Удалить' 604 509 108 $false
$install.Enabled=$hasPackage -and -not $Uninstall
$rollback.Enabled=$installed -and $hasBackup -and -not $Uninstall
$remove.Enabled=$installed
if($Uninstall){$status.Tag='Удаление сохранит настройки и статистику.';$status.Text=T $status.Tag;$f.AcceptButton=$remove}else{$f.AcceptButton=$install}

function Execute($action){
 $install.Enabled=$false;$rollback.Enabled=$false;$remove.Enabled=$false;$check.Enabled=$false;$full.Enabled=$false;$lite.Enabled=$false;$desktop.Enabled=$false;$launch.Enabled=$false
 $status.Text=T 'Выполняется операция...';$f.Refresh()
 try{
  switch($action){
   'install'{& (Join-Path $root 'Install.ps1') -Startup $(if($check.Checked){'On'}else{'Off'}) -Edition $(if($lite.Checked){'Lite'}else{'Full'}) -DesktopShortcut $(if($desktop.Checked){'On'}else{'Off'}) -NoLaunch:(!$launch.Checked)|Out-Null}
   'rollback'{& (Join-Path $root 'Install.ps1') -Rollback|Out-Null}
   'remove'{& (Join-Path $root 'Uninstall.ps1') -Confirm:$false|Out-Null}
  }
  $status.Text=T 'Готово.';$f.Refresh()
  [void][Windows.Forms.MessageBox]::Show($f,(T 'Операция успешно завершена.'),'AdShh','OK','Information')
  $f.Close()
 }catch{
  $status.Text=T 'Операция не завершена.'
  [void][Windows.Forms.MessageBox]::Show($f,$_.Exception.Message,'AdShh','OK','Error')
  $install.Enabled=$hasPackage -and -not $Uninstall;$rollback.Enabled=$installed -and $hasBackup -and -not $Uninstall;$remove.Enabled=$installed;$check.Enabled=$install.Enabled;$full.Enabled=$install.Enabled;$lite.Enabled=$install.Enabled;$desktop.Enabled=$install.Enabled;$launch.Enabled=$install.Enabled
 }
}


function RefreshLocale {
 foreach($b in @($langEN,$langRU)){$selected=($b -eq $langEN -and $script:setupLanguage -eq 'en') -or ($b -eq $langRU -and $script:setupLanguage -eq 'ru');$b.BackColor=Color $(if($selected){$accent}else{$surface});$b.ForeColor=Color $(if($selected){$bg}else{$cream});$b.FlatAppearance.BorderColor=Color $(if($selected){$accent}else{$border})}
 function Walk($parent){foreach($c in $parent.Controls){if($c.Tag -is [string]){$c.Text=(T $c.Tag).Replace('\n',"`n")};if($c.Controls.Count){Walk $c}}}
 Walk $f
 if($script:setupLanguage -eq 'en'){
  $versionLabel.Text=if($hasPackage){'Version '+$release+'  ·  '+$(if($installed){'Installed: '+$actual}else{'Fresh install'})}else{'Manage application'}
  $full.Text="Full`n`nPlayer, artwork,`nstatistics";$lite.Text="Lite`n`nAd muting.`nTray menu."
  $full.AccessibleName='Full - player, artwork, statistics';$lite.AccessibleName='Lite - ad muting, tray menu'
 }else{
  $versionLabel.Text=if($hasPackage){'Версия '+$release+'  ·  '+$(if($installed){'Установлено: '+$actual}else{'Новая установка'})}else{'Управление приложением'}
  $full.Text="Full`n`nПлеер, обложки,`nстатистика";$lite.Text="Lite`n`nЗаглушение рекламы.`nМеню в трее."
  $full.AccessibleName='Full - Плеер, обложки, статистика';$lite.AccessibleName='Lite - Заглушение рекламы, меню в трее'
 }
}
$langEN.Add_Click({$script:setupLanguage='en';RefreshLocale})
$langRU.Add_Click({$script:setupLanguage='ru';RefreshLocale})
RefreshLocale

$install.Add_Click({Execute 'install'})
$rollback.Add_Click({
 if([Windows.Forms.MessageBox]::Show($f,(T 'Вернуть предыдущую версию?'),'AdShh','YesNo','Question') -eq 'Yes'){Execute 'rollback'}
})
$remove.Add_Click({
 if([Windows.Forms.MessageBox]::Show($f,(T 'Удалить AdShh? Настройки и статистика останутся.'),'AdShh','YesNo','Question') -eq 'Yes'){Execute 'remove'}
})
if($PreviewPath){$f.StartPosition="Manual";$f.Location=[Drawing.Point]::new(-20000,-20000);$f.ShowInTaskbar=$false;$f.Show();[Windows.Forms.Application]::DoEvents();$bmp=New-Object Drawing.Bitmap($f.Width,$f.Height);$f.DrawToBitmap($bmp,[Drawing.Rectangle]::new(0,0,$bmp.Width,$bmp.Height));$bmp.Save($PreviewPath,[Drawing.Imaging.ImageFormat]::Png);$bmp.Dispose();$pic.Image.Dispose();$f.Dispose();return}
if($SmokeTest){
 if($f.Controls.Count -lt 9 -or $remove.Enabled -ne $installed){throw 'UI state invalid'}
 $chosen=$script:setupLanguage;$selected=$lite.Checked;$auto=$check.Checked;$desk=$desktop.Checked;$runAfter=$launch.Checked
 foreach($locale in 'en','ru'){$script:setupLanguage=$locale;RefreshLocale;$expected=if($locale -eq 'en'){'Start with Windows'}else{'Запускать вместе с Windows'};if($check.Text -cne $expected -or $lite.Checked -ne $selected -or $check.Checked -ne $auto -or $desktop.Checked -ne $desk -or $launch.Checked -ne $runAfter){throw 'Locale or settings state invalid'}}
 $script:setupLanguage=$chosen;RefreshLocale
 'GUI initialized; package='+$hasPackage+'; installed='+$installed+'; rollback='+$hasBackup
 $pic.Image.Dispose();$f.Dispose();return
}
try{[void]$f.ShowDialog()}finally{$pic.Image.Dispose();$f.Dispose()}
