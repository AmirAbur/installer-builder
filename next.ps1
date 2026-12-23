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
foreach ($v in 'cond', 'combo', 'plain') {
  $p = Start-Process msiexec -ArgumentList "/i `"$((Resolve-Path "$v.msi").Path)`"" -PassThru
  WaitDialog; Keys '{ENTER}'; Keys ' '; Keys '{ENTER}'; Keys '{ENTER}'
  State "he-$v-1-open"
  if ($v -eq 'plain') { [B]::Enable((Next), $false); State "he-$v-1b-disabled-from-outside" }
  Keys 'http'; State "he-$v-2-typed"
  if ($v -eq 'plain') { [B]::Enable((Next), $true); State "he-$v-2b-enabled-from-outside" }
  [B]::Click((Next)); Start-Sleep 1; State "he-$v-3-clicked-next"
  Stop-Process -Id $p.Id -Force; Start-Sleep 1
}
"done" | Log
