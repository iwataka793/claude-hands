# claude-hands：Claude モードの回線の切り替え（2026-12-20 カオル「Claude モードのときは Wi-Fi に。ロックを外したら LAN に戻す」。
#   ルーターの LAN の LED がまぶしいため）。予定のタスク \claude-hands\NetWifi・NetLan（SYSTEM）から動く。
#   置き場所は %ProgramData%\claude-hands\bin（カオルの権限では読むだけ）。カオルの権限でできるのはタスクを「起こす」ことだけ
#   wifi：有線 LAN（ASIX）を止める → Wi-Fi が登録済みの接続先につながるのを待つ。40 秒でネットにつながらなければ LAN を戻す（PC が切れたままにならないように）
#   lan ：有線 LAN を戻す（Wi-Fi はそのまま。Windows が有線を優先する）
# ふつうのスリープのとき（2026-12-22 カオル「スリープモード中に Wi-Fi にしてルーターの LED を消したい」）
#   watch：見張り役（予定のタスク NetWatch・起動のときから動いたまま）。画面が消えた合図（この PC では、その秒にスリープに入る）を Windows から直接受けて、
#          すぐ有線 LAN を止める。タスクのきっかけ（506）で動かす形は、スリープの間待たされて起きてから動いた（12-22 10:44:01 に入り 10:45:09 に動いた）ので使わない
#   sleep：有線 LAN を止める。Wi-Fi は Windows がつなぐ。つながらなくても LAN は戻さない（夜中に LED がつかないように）
#   wake ：ロック中でなければ LAN を戻す（ロックを外した・サインインしたときは予定のタスク NetWake から）
param([Parameter(Mandatory)][ValidateSet('wifi', 'lan', 'sleep', 'wake', 'watch')][string]$Mode)
$log = Join-Path $env:ProgramData 'claude-hands\status\net.txt'
function L($m) { Add-Content -LiteralPath $log -Value ("{0:yyyy-MM-dd HH:mm:ss} {1} {2}" -f (Get-Date), $Mode, $m) -Encoding UTF8
  # Windows の記録（Application・claude-hands）にも残す（守りの場所の外から読めるように）
  try { Write-EventLog -LogName Application -Source 'claude-hands' -EventId 100 -EntryType Information -Message "net $Mode $m" -ErrorAction Stop } catch {} }
function Lan { Get-NetAdapter -ErrorAction SilentlyContinue | Where-Object { $_.InterfaceDescription -like '*ASIX*' } }
function Locked { [bool](Get-Process -Name LogonUI -ErrorAction SilentlyContinue) }
function WifiOnline {
  $w = Get-NetAdapter -Name 'Wi-Fi' -ErrorAction SilentlyContinue
  if (-not $w -or $w.Status -ne 'Up') { return $false }
  $p = Get-NetConnectionProfile -InterfaceIndex $w.ifIndex -ErrorAction SilentlyContinue
  [bool]($p -and $p.IPv4Connectivity -eq 'Internet')
}
function SleepNet {
  $lan = Lan
  if (-not $lan -or $lan.Status -eq 'Disabled') { L 'LAN already off'; return }
  $w = Get-NetAdapter -Name 'Wi-Fi' -ErrorAction SilentlyContinue
  if (-not $w) { L 'no Wi-Fi adapter, stay on LAN'; return }
  Disable-NetAdapter -InputObject $lan -Confirm:$false; L ('LAN off: ' + $lan.Name)
  if ($w.Status -eq 'Disabled') { Enable-NetAdapter -Name 'Wi-Fi' -Confirm:$false; L 'Wi-Fi enabled' }
  $true
}
function WakeNet($sec, [switch]$Force) {
  # ロックを外した直後は LogonUI が少し残るので待つ
  for ($i = 0; $i -lt $sec -and (Locked); $i++) { Start-Sleep -Seconds 1 }
  if (-not $Force -and (Locked)) { L 'locked, LAN stays off'; return }
  $lan = Lan
  if ($lan -and $lan.Status -eq 'Disabled') { Enable-NetAdapter -InputObject $lan -Confirm:$false; L ('LAN on: ' + $lan.Name) }
}
function Watch {
  if (-not ('HandsDisplay' -as [type])) { Add-Type -TypeDefinition @'
using System; using System.Collections.Concurrent; using System.Runtime.InteropServices;
public static class HandsDisplay {
  delegate uint CB(IntPtr ctx, uint type, IntPtr setting);
  [StructLayout(LayoutKind.Sequential)] struct Sub { public CB cb; public IntPtr ctx; }
  [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)] struct Reason { public uint ver; public uint flags; [MarshalAs(UnmanagedType.LPWStr)] public string text; public IntPtr r1, r2, r3; }
  [DllImport("powrprof.dll")] static extern uint PowerSettingRegisterNotification(ref Guid g, uint flags, IntPtr recipient, out IntPtr handle);
  [DllImport("kernel32.dll", SetLastError = true)] static extern IntPtr PowerCreateRequest(ref Reason r);
  [DllImport("kernel32.dll", SetLastError = true)] static extern bool PowerSetRequest(IntPtr h, int type);
  [DllImport("kernel32.dll", SetLastError = true)] static extern bool PowerClearRequest(IntPtr h, int type);
  static CB keep; static IntPtr mem, handle, req; static readonly BlockingCollection<int> q = new BlockingCollection<int>();
  // 画面の様子（0＝消えた・1＝ついた・2＝暗くした）。消えた合図を受けたその場で「まだ動いていたい」を出し、LAN を止め終わるまで止められないようにする
  static uint On(IntPtr ctx, uint type, IntPtr s) { int v = Marshal.ReadInt32(s, 20); if (v == 0) Hold(true); q.Add(v); return 0; }
  public static void Hold(bool on) { foreach (int t in new[] { 1, 3 }) { if (on) PowerSetRequest(req, t); else PowerClearRequest(req, t); } }
  public static uint Start() {
    var r = new Reason { ver = 0, flags = 1, text = "claude-hands: LAN to Wi-Fi" }; req = PowerCreateRequest(ref r);
    keep = On; var sub = new Sub { cb = keep }; mem = Marshal.AllocHGlobal(Marshal.SizeOf(typeof(Sub))); Marshal.StructureToPtr(sub, mem, false);
    var g = new Guid("6fe69556-704a-47a0-8f24-c28d936fda47"); return PowerSettingRegisterNotification(ref g, 2, mem, out handle);
  }
  // 次の合図。ms 待って来なければ -1（ms が -1 なら来るまで待つ）
  public static int Next(int ms) { int v; return q.TryTake(out v, ms) ? v : -1; }
  [DllImport("kernel32.dll")] static extern uint WTSGetActiveConsoleSessionId();
  [DllImport("wtsapi32.dll", SetLastError = true)] static extern bool WTSQuerySessionInformationW(IntPtr srv, uint sid, int cls, out IntPtr buf, out uint n);
  [DllImport("wtsapi32.dll")] static extern void WTSFreeMemory(IntPtr p);
  // Windows が答えるロックの様子（0＝ロック中・1＝開いている・-1＝分からない）
  public static int Session() {
    IntPtr b; uint n; if (!WTSQuerySessionInformationW(IntPtr.Zero, WTSGetActiveConsoleSessionId(), 25, out b, out n)) return -1;
    try { return n >= 20 ? Marshal.ReadInt32(b, 16) : -1; } finally { WTSFreeMemory(b); }
  }
}
'@ }
  [void](Lan); [void](Locked)   # 先に 1 回呼んで、命令を読み込んでおく（消えた合図のあとを速くする）
  $rc = [HandsDisplay]::Start(); L "watch start rc=$rc"
  if ($rc -ne 0) { exit 1 }
  # $mine：この見張り役が LAN を止めた。画面がついている間は 1 秒おきに見て、開いていたら必ず戻す。
  # ロックの画面のプログラム（LogonUI）はロックしていなくても出ることがあり、そのときはロックを外した合図も来ない
  #（12-22 11:04:06 スリープ → 11:04:22 起きる：ロックの合図も外した合図も無く、LAN が止まったままになった）。だから合図は待たない
  $mine = $false; $on = $true
  while ($true) {
    $v = [HandsDisplay]::Next($(if ($mine -and $on) { 1000 } else { -1 }))
    if ($v -eq -99) { return }   # 試し（hands-net-test.ps1）の終わりの印
    if ($v -ge 0) { L "display $v (session $([HandsDisplay]::Session()))" }
    try {
      if ($v -eq 0) {
        $on = $false
        if (SleepNet) { $mine = $true }
        for ($i = 0; $i -lt 10 -and -not (WifiOnline); $i++) { Start-Sleep -Seconds 1 }
        if (WifiOnline) { L ("Wi-Fi online after {0} s" -f $i) } else { L 'Wi-Fi not online in 10 s (LAN stays off until unlock)' }
      } else {
        if ($v -eq 1) { $on = $true }
        if ($mine -and $on -and ([HandsDisplay]::Session() -eq 1 -or -not (Locked))) { WakeNet 0 -Force; $mine = $false }
      }
    } catch { L ('error: ' + $_.Exception.Message) }
    finally { if ($v -ge 0) { [HandsDisplay]::Hold($false) } }
  }
}
try {
  if ($Mode -eq 'wifi') {
    $w = Get-NetAdapter -Name 'Wi-Fi' -ErrorAction SilentlyContinue
    if (-not $w) { L 'no Wi-Fi adapter, stay on LAN'; return }
    if ($w.Status -eq 'Disabled') { Enable-NetAdapter -Name 'Wi-Fi' -Confirm:$false; L 'Wi-Fi enabled' }
    $lan = Lan
    if ($lan) { Disable-NetAdapter -InputObject $lan -Confirm:$false; L ('LAN off: ' + $lan.Name) }
    for ($i = 0; $i -lt 40 -and -not (WifiOnline); $i++) { Start-Sleep -Seconds 1 }
    if (WifiOnline) { L ("Wi-Fi online after {0} s" -f $i) }
    else { if ($lan) { Enable-NetAdapter -InputObject $lan -Confirm:$false }; L 'Wi-Fi not online in 40 s, LAN back on' }
  } elseif ($Mode -eq 'sleep') { [void](SleepNet)
  } elseif ($Mode -eq 'wake') { WakeNet 20
  } elseif ($Mode -eq 'watch') { Watch
  } else {
    $lan = Lan
    if ($lan -and $lan.Status -eq 'Disabled') { Enable-NetAdapter -InputObject $lan -Confirm:$false; L ('LAN on: ' + $lan.Name) } else { L 'LAN already on' }
  }
} catch { L ('error: ' + $_.Exception.Message) }
finally {
  # 記録は 300 行まで
  $all = @(Get-Content -LiteralPath $log -ErrorAction SilentlyContinue)
  if ($all.Count -gt 300) { Set-Content -LiteralPath $log -Value $all[-300..-1] -Encoding UTF8 }
}
