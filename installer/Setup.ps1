param([switch]$Uninstall,[switch]$SmokeTest)
$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
[Windows.Forms.Application]::EnableVisualStyles()
$root=$PSScriptRoot
$dir=Join-Path $env:LOCALAPPDATA 'AdShh'
$target=Join-Path $dir 'AdShh.exe'
$installed=Test-Path $target
$payload=Join-Path $root 'AdShh.exe'
$hasPackage=(Test-Path (Join-Path $root 'SHA256SUMS.txt')) -and (Test-Path $payload)
$hasBackup=(Test-Path (Join-Path $dir 'AdShh.previous.exe')) -and (Test-Path (Join-Path $dir 'AdShh.previous.sha256'))
$actual=if($installed){(Get-Item $target).VersionInfo.ProductVersion}else{'Не установлено'}
$release=if($hasPackage){(Get-Item $payload).VersionInfo.ProductVersion}else{'Управление приложением'}
$run=(Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run' -Name AdShh -ErrorAction SilentlyContinue).AdShh
$approval=(Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run' -Name AdShh -ErrorAction SilentlyContinue).AdShh
$startup=($run -eq ('"'+$target+'" --background')) -and (-not $approval -or $approval[0] -notin 3,7)
function Color($hex){[Drawing.ColorTranslator]::FromHtml($hex)}
$f=New-Object Windows.Forms.Form
$f.Text='AdShh - Установка';$f.ClientSize=[Drawing.Size]::new(524,390)
$f.StartPosition='CenterScreen';$f.FormBorderStyle='FixedDialog';$f.MaximizeBox=$false
$f.AutoScaleMode='Dpi';$f.Font=[Drawing.Font]::new('Segoe UI',10)
$f.BackColor=Color '#202421';$f.ForeColor=Color '#EDEFE9'
$f.Icon=[Drawing.Icon]::new((Join-Path $root 'Setup.ico'))
function Label($text,$x,$y,$w,$h,$size,$color){
 $l=New-Object Windows.Forms.Label
 $l.Text=$text;$l.Location=[Drawing.Point]::new($x,$y);$l.Size=[Drawing.Size]::new($w,$h)
 $l.Font=[Drawing.Font]::new('Segoe UI',$size);$l.ForeColor=Color $color
 $f.Controls.Add($l);return $l
}
function Button($text,$x,$y,$w,$primary){
 $b=New-Object Windows.Forms.Button
 $b.Text=$text;$b.Location=[Drawing.Point]::new($x,$y);$b.Size=[Drawing.Size]::new($w,40)
 $b.FlatStyle='Flat';$b.FlatAppearance.BorderSize=0;$b.Cursor=[Windows.Forms.Cursors]::Hand
 if($primary){$b.BackColor=Color '#C4D6BF';$b.ForeColor=Color '#202421'}else{$b.BackColor=Color '#343C36';$b.ForeColor=$f.ForeColor}
 $f.Controls.Add($b);return $b
}

$pic=New-Object Windows.Forms.PictureBox
$pic.Location=[Drawing.Point]::new(24,25);$pic.Size=[Drawing.Size]::new(64,64)
$pic.SizeMode='Zoom';$pic.Image=$f.Icon.ToBitmap();$f.Controls.Add($pic)
$null=Label 'AdShh' 105 24 390 40 23 '#EDEFE9'
$null=Label 'Тихая музыка. Установка и обслуживание.' 107 69 390 25 10 '#AAB7AC'
$null=Label ('Пакет: '+$release+'  |  Сейчас: '+$actual) 26 111 478 30 10 '#C4D6BF'
$null=Label 'Приложение устанавливается для текущего пользователя. Настройки и статистика сохраняются.' 26 148 478 54 10 '#D4DCD3'
$check=New-Object Windows.Forms.CheckBox
$check.Text='Запускать AdShh вместе с Windows';$check.Location=[Drawing.Point]::new(26,209)
$check.Size=[Drawing.Size]::new(470,30);$check.Checked=$startup;$check.Enabled=$hasPackage -and -not $Uninstall;$f.Controls.Add($check)
$status=Label 'Без прав администратора. Пакет пока не подписан.' 26 252 478 47 10 '#AAB7AC'
$install=Button $(if($installed){'Обновить / восстановить'}else{'Установить'}) 26 324 232 $true
$rollback=Button 'Откат' 269 324 104 $false
$remove=Button 'Удалить' 384 324 114 $false
$install.Enabled=$hasPackage -and -not $Uninstall
$rollback.Enabled=$installed -and $hasBackup -and -not $Uninstall
$remove.Enabled=$installed
if($Uninstall){$status.Text='Удаление сохранит настройки и статистику.';$f.AcceptButton=$remove}else{$f.AcceptButton=$install}
function Execute($action){
 $install.Enabled=$false;$rollback.Enabled=$false;$remove.Enabled=$false;$check.Enabled=$false
 $status.Text='Выполняется операция...';$f.Refresh()
 try{
  switch($action){
   'install'{& (Join-Path $root 'Install.ps1') -Startup $(if($check.Checked){'On'}else{'Off'})|Out-Null}
   'rollback'{& (Join-Path $root 'Install.ps1') -Rollback|Out-Null}
   'remove'{& (Join-Path $root 'Uninstall.ps1') -Confirm:$false|Out-Null}
  }
  $status.Text='Готово.';$f.Refresh()
  [void][Windows.Forms.MessageBox]::Show($f,'Операция успешно завершена.','AdShh','OK','Information')
  $f.Close()
 }catch{
  $status.Text='Операция не завершена.'
  [void][Windows.Forms.MessageBox]::Show($f,$_.Exception.Message,'AdShh','OK','Error')
  $install.Enabled=$hasPackage -and -not $Uninstall;$rollback.Enabled=$installed -and $hasBackup -and -not $Uninstall;$remove.Enabled=$installed;$check.Enabled=$install.Enabled
 }
}

$install.Add_Click({Execute 'install'})
$rollback.Add_Click({
 if([Windows.Forms.MessageBox]::Show($f,'Вернуть предыдущую версию?','AdShh','YesNo','Question') -eq 'Yes'){Execute 'rollback'}
})
$remove.Add_Click({
 if([Windows.Forms.MessageBox]::Show($f,'Удалить AdShh? Настройки и статистика останутся.','AdShh','YesNo','Question') -eq 'Yes'){Execute 'remove'}
})
if($SmokeTest){
 if($f.Controls.Count -lt 9 -or $remove.Enabled -ne $installed){throw 'UI state invalid'}
 'GUI initialized; package='+$hasPackage+'; installed='+$installed+'; rollback='+$hasBackup
 $pic.Image.Dispose();$f.Dispose();return
}
try{[void]$f.ShowDialog()}finally{$pic.Image.Dispose();$f.Dispose()}
