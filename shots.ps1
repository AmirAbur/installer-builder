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
$script:log = @()
function Shot($name) {
  $h = [W]::Find()
  if ($h -eq [IntPtr]::Zero) { $script:log += "${name}: no dialog"; return }
  [W]::SetForegroundWindow($h) | Out-Null
  Start-Sleep -Milliseconds 400
  $r = New-Object W+R
  [W]::GetWindowRect($h, [ref]$r) | Out-Null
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
function WaitDialog { for ($i = 0; $i -lt 40 -and [W]::Find() -eq [IntPtr]::Zero; $i++) { Start-Sleep -Milliseconds 500 }; Start-Sleep 3 }
function Walk($id) {
  $msi = (Resolve-Path "$id.msi").Path
  $p = Start-Process msiexec -ArgumentList "/i `"$msi`" /l*v `"$out\$id-ui.log`"" -PassThru
  WaitDialog; Shot "$id-1-welcome"
  Keys '{ENTER}'; Shot "$id-2-license"
  Keys ' '; Keys '{ENTER}'; Shot "$id-3-folder"
  Keys '{ENTER}'; Shot "$id-4-settings"
  Keys '{DEL}'; Keys '{ENTER}'; Shot "$id-5-required"
  Keys '{ENTER}'; Keys 'https://test.example.com'; Keys '{ENTER}'; Shot "$id-6-ready"
  Keys '{ESC}'; Shot "$id-7-cancel"; Keys '{ESC}'
  # Install is the focused button's neighbour; Enter presses the default one.
  Keys '{TAB}{TAB}'
  Shot "$id-8-ready-again"
  Keys '%{F6}'
  if (-not $p.HasExited) { Stop-Process -Id $p.Id -Force }
  Start-Sleep 2
  # The rest of the wizard: progress and finish, by a basic full-UI run from the command line.
  $q = Start-Process msiexec -ArgumentList "/i `"$msi`" /qn /l*v `"$out\$id-silent.log`"" -PassThru -Wait
  $script:log += "$id silent install exit code: $($q.ExitCode)"
  $p = Start-Process msiexec -ArgumentList "/i `"$msi`"" -PassThru
  WaitDialog; Shot "$id-9-maint-welcome"
  Keys '{ENTER}'; Shot "$id-10-maint-type"
  Stop-Process -Id $p.Id -Force
  Start-Sleep 2
}
Walk he
Walk en
$log += Get-ItemProperty 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*' | Where-Object Publisher -eq 'Demo Co' | ForEach-Object { "installed app: $($_.DisplayName) $($_.DisplayVersion)" }
$log += Get-ChildItem "$env:ProgramData\Microsoft\Windows\Start Menu\Programs", "$env:PUBLIC\Desktop" -Recurse -Filter *.lnk | Where-Object LastWriteTime -gt (Get-Date).AddMinutes(-9) | ForEach-Object { "shortcut: $($_.FullName)" }
$log += Get-ChildItem "$env:ProgramFiles\Demo Co" -Recurse -File | ForEach-Object { "file: $($_.FullName)" }
$log += Get-Service DemoAgent -ErrorAction SilentlyContinue | ForEach-Object { "service: $($_.Name) $($_.Status)" }
$log += Get-ChildItem "$env:ProgramData\Demo Co" -Recurse -Filter install.log | ForEach-Object { "--- $($_.FullName)"; Get-Content $_.FullName }
foreach ($id in 'he', 'en') {
  $si = (New-Object -ComObject WindowsInstaller.Installer).SummaryInformation((Resolve-Path "$id.msi").Path, 0)
  $log += "$id summary: codepage $($si.Property(1)) subject '$($si.Property(3))' author '$($si.Property(4))' template $($si.Property(7))"
}
foreach ($id in 'he', 'en') {
  $q = Start-Process msiexec -ArgumentList "/x `"$((Resolve-Path "$id.msi").Path)`" /qn" -PassThru -Wait
  $log += "$id uninstall exit code: $($q.ExitCode)"
}
$log += "left behind: " + ((Get-ChildItem "$env:ProgramFiles\Demo Co" -Recurse -ErrorAction SilentlyContinue).FullName -join ', ')
$log | Set-Content -Encoding UTF8 "$out\result.txt"
