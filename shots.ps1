param([string]$Lang)
$ErrorActionPreference = 'Continue'
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
Add-Type @'
using System; using System.Text; using System.Runtime.InteropServices;
public class W {
  public struct R { public int L, T, Ri, B; }
  public delegate bool P(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] public static extern bool EnumWindows(P p, IntPtr l);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out R r);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern int GetClassName(IntPtr h, StringBuilder s, int n);
  // Topmost visible installer dialog.
  public static IntPtr Find() { IntPtr f = IntPtr.Zero;
    EnumWindows((h, l) => { var s = new StringBuilder(64); GetClassName(h, s, 64);
      if (f == IntPtr.Zero && IsWindowVisible(h) && s.ToString().StartsWith("MsiDialog")) f = h; return true; }, IntPtr.Zero);
    return f; }
}
'@
New-Item -ItemType Directory -Force out | Out-Null
$out = (Resolve-Path out).Path
function Log { process { "$((Get-Date).ToString('HH:mm:ss')) $_" | Out-File -Append -Encoding utf8 "$out\result.txt" } }
function Shot($name) {
  $h = [W]::Find()
  if ($h -eq [IntPtr]::Zero) { ("${name}: no dialog") | Log; return }
  [W]::SetForegroundWindow($h) | Out-Null
  Start-Sleep -Milliseconds 150
  $r = New-Object W+R
  [W]::GetWindowRect($h, [ref]$r) | Out-Null
  if ($r.Ri -le $r.L) { ("${name}: dialog closed") | Log; return }
  $bmp = New-Object System.Drawing.Bitmap ($r.Ri - $r.L), ($r.B - $r.T)
  [System.Drawing.Graphics]::FromImage($bmp).CopyFromScreen($r.L, $r.T, 0, 0, $bmp.Size)
  $bmp.Save("$out\$name.png")
}
function Keys($k) {
  [W]::SetForegroundWindow([W]::Find()) | Out-Null
  Start-Sleep -Milliseconds 300
  [System.Windows.Forms.SendKeys]::SendWait($k)
  Start-Sleep 1
}
function Quiet($a) {
  $p = Start-Process msiexec -ArgumentList $a -PassThru
  if (-not $p.WaitForExit(40000)) { ("TIMEOUT: msiexec $a") | Log; Stop-Process -Id $p.Id -Force }
  $p
}
function WaitDialog { for ($i = 0; $i -lt 30 -and [W]::Find() -eq [IntPtr]::Zero; $i++) { Start-Sleep -Milliseconds 500 }; Start-Sleep 3 }
function Walk($id) {
  $msi = (Resolve-Path "$id.msi").Path
  $p = Start-Process msiexec -ArgumentList "/i `"$msi`" /l*v `"$out\$id-ui.log`"" -PassThru
  WaitDialog; Shot "$id-1-welcome"
  Keys '{ENTER}'; Shot "$id-2-license"
  Keys ' '; Keys '{ENTER}'; Shot "$id-3-folder"
  Keys '{ENTER}'; Shot "$id-4-settings"
  Keys '{DEL}'; Keys '{ENTER}'; Shot "$id-5-required"
  Keys '{ENTER}'; Keys '+{TAB}+{TAB}'; Keys 'https://test.example.com'; Keys '{TAB}'; Keys 'secret1'; Shot "$id-6-filled"
  Keys '{ENTER}'; Shot "$id-7-ready"
  [System.Windows.Forms.SendKeys]::SendWait('{ENTER}'); foreach ($i in 1..4) { Start-Sleep -Milliseconds 150; Shot "$id-9-progress$i" }
  Start-Sleep 7; Shot "$id-9b-finish"; Keys '{ENTER}'
  ("$id wizard finished: $($p.WaitForExit(5000)) exit code $($p.ExitCode)") | Log
  if (-not $p.HasExited) { Shot "$id-9bb-stuck"; Stop-Process -Id $p.Id -Force }
  $p = Start-Process msiexec -ArgumentList "/i `"$msi`"" -PassThru
  WaitDialog; Shot "$id-9c-maint-welcome"
  Keys '{ENTER}'; Shot "$id-10-maint-type"
  Stop-Process -Id $p.Id -Force
  Start-Sleep 2
}
Walk $Lang
Get-ItemProperty 'HKLM:\Software\Demo Co\*' -ErrorAction SilentlyContinue | ForEach-Object { "registry: $($_.PSChildName): SERVER_URL=$($_.SERVER_URL) InstallFolder=$($_.InstallFolder)" } | Log
Get-ItemProperty 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*' | Where-Object Publisher -eq 'Demo Co' | ForEach-Object { "installed app: $($_.DisplayName) $($_.DisplayVersion)" } | Log
Get-ChildItem "$env:ProgramData\Microsoft\Windows\Start Menu\Programs", "$env:PUBLIC\Desktop" -Recurse -Filter *.lnk | Where-Object LastWriteTime -gt (Get-Date).AddMinutes(-9) | ForEach-Object { "shortcut: $($_.FullName)" } | Log
Get-ChildItem "$env:ProgramFiles\Demo Co" -Recurse -File | ForEach-Object { "file: $($_.FullName)" } | Log
Get-Service DemoAgent -ErrorAction SilentlyContinue | ForEach-Object { "service: $($_.Name) $($_.Status)" } | Log
Get-ChildItem "$env:ProgramData\Demo Co" -Recurse -Filter install.log | ForEach-Object { "--- $($_.FullName)"; Get-Content -Encoding UTF8 $_.FullName } | Log
foreach ($id in @($Lang)) {
  $si = (New-Object -ComObject WindowsInstaller.Installer).SummaryInformation((Resolve-Path "$id.msi").Path, 0)
  ("$id summary: codepage $($si.Property(1)) subject '$($si.Property(3))' author '$($si.Property(4))' template $($si.Property(7))") | Log
}
foreach ($id in @($Lang)) {
  $q = Quiet ("/x `"$((Resolve-Path "$id.msi").Path)`" /qn")
  ("$id uninstall exit code: $($q.ExitCode)") | Log
}
# Hebrew values in properties, in both kinds of database.
$heb = -join [char[]](0x5D1, 0x5D3, 0x5D9, 0x5E7, 0x5D4)
foreach ($id in @($Lang)) {
  Get-ChildItem "$env:ProgramData\Demo Co" -Recurse -Filter install.log | Remove-Item
  $q = Quiet ("/i `"$((Resolve-Path "$id.msi").Path)`" /qn INSTALLFOLDER=`"C:\$heb\app\`" SERVER_URL=`"$heb end`" /l*v `"$out\$id-hebpath.log`"")
  ("=== $id with Hebrew folder and value: exit code $($q.ExitCode)") | Log
  Get-ItemProperty 'HKLM:\Software\Demo Co\*' -ErrorAction SilentlyContinue | ForEach-Object { "registry: SERVER_URL=$($_.SERVER_URL) InstallFolder=$($_.InstallFolder)" } | Log
  Get-ChildItem "$env:ProgramData\Demo Co" -Recurse -Filter install.log | ForEach-Object { Get-Content -Encoding UTF8 $_.FullName } | Log
  (Get-ChildItem "C:\$heb" -Recurse -File -ErrorAction SilentlyContinue).FullName | Log
  $q = Quiet ("/x `"$((Resolve-Path "$id.msi").Path)`" /qn /l*v `"$out\$id-remove.log`"")
  "second uninstall exit code: $($q.ExitCode)" | Log
}
("left behind: " + ((Get-ChildItem "$env:ProgramFiles\Demo Co" -Recurse -ErrorAction SilentlyContinue).FullName -join ', ')) | Log
"done" | Log
