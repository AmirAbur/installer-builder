Add-Type -AssemblyName System.Windows.Forms, System.Drawing
New-Item -ItemType Directory -Force out | Out-Null
$out = (Resolve-Path out).Path
$msi = (Resolve-Path test.msi).Path
function Shot($name) {
  $b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
  $bmp = New-Object System.Drawing.Bitmap $b.Width, $b.Height
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.CopyFromScreen(0, 0, 0, 0, $bmp.Size)
  $bmp.Save("$out\$name.png")
}
$ws = New-Object -ComObject WScript.Shell
$p = Start-Process msiexec -ArgumentList "/i `"$msi`" /l*v `"$out\ui.log`"" -PassThru
Start-Sleep 12
Shot '1-welcome'
foreach ($n in '2-folder', '3-settings', '4-ready') {
  $null = $ws.AppActivate($p.Id)
  Start-Sleep 1
  [System.Windows.Forms.SendKeys]::SendWait('{ENTER}')
  Start-Sleep 3
  Shot $n
}
Stop-Process -Id $p.Id -Force
Start-Sleep 3
$q = Start-Process msiexec -ArgumentList "/i `"$msi`" /qn /l*v `"$out\silent.log`"" -PassThru -Wait
$r = @("silent exit code: $($q.ExitCode)", "culture: $((Get-Culture).Name), system locale: $((Get-WinSystemLocale).Name)")
$r += Get-ChildItem "$env:ProgramData\Microsoft\Windows\Start Menu\Programs" -Recurse -Filter *.lnk | Where-Object LastWriteTime -gt (Get-Date).AddMinutes(-5) | ForEach-Object { "shortcut: $($_.FullName)" }
$r += Get-ItemProperty 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*' | Where-Object Publisher -eq 'Demo Co' | ForEach-Object { "installed app: $($_.DisplayName)" }
$r | Set-Content -Encoding UTF8 "$out\result.txt"
