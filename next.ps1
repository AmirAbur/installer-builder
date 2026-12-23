# Is Next enabled at each step of filling in the settings page?
$src = Get-Content -Raw shots.ps1
$a = $src.IndexOf('Add-Type -Assembly'); $src = $src.Substring($a, $src.IndexOf('function Walk(') - $a)
Invoke-Expression $src
Add-Type @'
using System; using System.Text; using System.Runtime.InteropServices;
public class B {
  public delegate bool P(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] static extern bool EnumChildWindows(IntPtr w, P p, IntPtr l);
  [DllImport("user32.dll")] static extern bool IsWindowEnabled(IntPtr h);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] static extern bool EnableWindow(IntPtr h, bool on);
  public struct R { public int L, T, Ri, B; }
  [DllImport("user32.dll")] static extern bool GetWindowRect(IntPtr h, out R r);
  [DllImport("user32.dll")] static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] static extern void mouse_event(uint f, uint x, uint y, uint d, IntPtr e);
  public static IntPtr Btn(IntPtr w, string t) { IntPtr f = IntPtr.Zero;
    EnumChildWindows(w, (h, l) => { var s = new StringBuilder(99); GetWindowText(h, s, 99); if (s.ToString() == t) f = h; return true; }, IntPtr.Zero); return f; }
  public static void Enable(IntPtr h, bool on) { EnableWindow(h, on); }
  public static void Click(IntPtr h) { R r; GetWindowRect(h, out r); SetCursorPos((r.L + r.Ri) / 2, (r.T + r.B) / 2);
    mouse_event(2, 0, 0, 0, IntPtr.Zero); mouse_event(4, 0, 0, 0, IntPtr.Zero); }
  public static string All(IntPtr w) { var o = new StringBuilder();
    EnumChildWindows(w, (h, l) => { var s = new StringBuilder(99); GetWindowText(h, s, 99);
      if (s.Length > 0) o.Append("[" + s + (IsWindowEnabled(h) ? " +" : " OFF") + "] "); return true; }, IntPtr.Zero);
    return o.ToString(); }
}
'@
function State($n) { "${n}: $([B]::All([W]::Find()))" | Log; Shot $n }
$next = -join [char[]](0x5D4, 0x5D1, 0x5D0)
function Next { [B]::Btn([W]::Find(), $next) }
function Helper { "helper processes: $(@(Get-Process | Where-Object { $_.ProcessName -like 'MSI*.tmp' -or $_.ProcessName -like 'ib-run*' }).Count), temp files: $(@(Get-ChildItem $env:TEMP -Filter 'MSI*.tmp' -ErrorAction SilentlyContinue).Count)" | Log }
$msi = (Resolve-Path new.msi).Path
$p = Start-Process msiexec -ArgumentList "/i `"$msi`" /l*v `"$out\ui.log`"" -PassThru
WaitDialog; Helper; Keys '{ENTER}'; Keys ' '; Keys '{ENTER}'; Keys '{ENTER}'
State "he-1-open"
Keys 'http://a'; State "he-2-first-field"
Keys '{TAB}'; Keys 'k'; State "he-3-both-fields"
Keys '{BACKSPACE}'; State "he-4-secret-cleared"
[B]::Click((Next)); Start-Sleep 1; State "he-5-clicked-while-off"
Keys 'key1'; State "he-6-filled"
[B]::Click((Next)); Start-Sleep 1; State "he-7-next-page"
Keys '%x'; Shot "he-7b"
$back = -join [char[]](0x5D4, 0x5E7, 0x5D5, 0x5D3, 0x5DD)
[B]::Click([B]::Btn([W]::Find(), $back)); Start-Sleep 1; State "he-8-back"
[B]::Click((Next)); Start-Sleep 1; Keys '{ENTER}'; Start-Sleep 6; Shot "he-9-finish"; Helper; Keys '{ENTER}'
"finished: $($p.WaitForExit(5000)) exit $($p.ExitCode)" | Log; Start-Sleep 1; Helper
Get-ItemProperty 'HKLM:\Software\Demo Co\*' | ForEach-Object { "registry: SERVER_URL=$($_.SERVER_URL)" } | Log
$q = Quiet "/x `"$msi`" /qn"; "uninstall $($q.ExitCode)" | Log
$p = Start-Process msiexec -ArgumentList "/i `"$msi`"" -PassThru; WaitDialog; Keys '{ESC}'; Shot "he-10-cancel"; Keys '{TAB}'; Keys '{ENTER}'; Shot "he-11"; Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue; Start-Sleep 2; Helper
"done" | Log
