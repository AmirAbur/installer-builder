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
  public static string All(IntPtr w) { var o = new StringBuilder();
    EnumChildWindows(w, (h, l) => { var s = new StringBuilder(99); GetWindowText(h, s, 99);
      if (s.Length > 0) o.Append("[" + s + (IsWindowEnabled(h) ? " +" : " OFF") + "] "); return true; }, IntPtr.Zero);
    return o.ToString(); }
}
'@
function State($n) { "${n}: $([B]::All([W]::Find()))" | Log; Shot $n }
$msi = (Resolve-Path he.msi).Path
foreach ($run in 'default', 'empty') {
  $extra = if ($run -eq 'empty') { ' SERVER_URL=""' } else { '' }
  $p = Start-Process msiexec -ArgumentList "/i `"$msi`"$extra" -PassThru
  WaitDialog; Keys '{ENTER}'; Keys ' '; Keys '{ENTER}'; Keys '{ENTER}'
  State "he-$run-1-open"
  Keys '{DEL}'; State "he-$run-2-cleared"
  Keys '{ENTER}'; State "he-$run-3-enter-while-empty"
  Keys 'h'; State "he-$run-4-one-letter"
  Keys 'ttps'; State "he-$run-5-typed"
  Keys '{TAB}'; State "he-$run-6-tab"
  Keys '+{TAB}'; Keys '{DEL}'; State "he-$run-7-cleared-again"
  Keys 'abc'; Keys '{ENTER}'; State "he-$run-8-enter-after-typing"
  Stop-Process -Id $p.Id -Force; Start-Sleep 2
}
"done" | Log
