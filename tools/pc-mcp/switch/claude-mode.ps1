# Claude モード（スリープ・シャットダウンの代わり。docs/REMOTE-DESIGN.md）：
#   Claude デスクトップと claude-hands だけ残してほかのアプリを閉じ、Claude デスクトップが動いていなければ開き、
#   省電力にしてロックし、モニターを DDC/CI で切る（Windows の画面は消さない＝スリープに入らない。スマホの Claude から使える）。
#   回線は Wi-Fi にする（ルーターの LAN の LED がまぶしい。\claude-hands\NetWifi）。ロックを外すと、LAN に戻し、画面を消す時間の設定を元に戻す
#   動かすのはスイッチの窓の CLAUDE MODE と、スマホの HandsKey（Face ID）。pc-setup.bat が devkit\claude-mode に置く
$log = Join-Path $PSScriptRoot 'claude-mode.log'
function L($m) { Add-Content -Path $log -Value ("{0:yyyy-MM-dd HH:mm:ss} {1}" -f (Get-Date), $m) -Encoding UTF8 }
L "start"
# スマホの SLEEP（2026-12-22）：Claude モードの間 on.txt を書き直し続け（スマホのボタンが SLEEP に変わる）、sleep.txt が置かれたらスリープにする
$onf = Join-Path $PSScriptRoot 'on.txt'; $slp = Join-Path $PSScriptRoot 'sleep.txt'
Remove-Item -LiteralPath $onf, $slp -ErrorAction SilentlyContinue
# 2 つ同時に動かないように：あとから始めた方が受け持つ。前の方は自分の番号でなくなったら、何も戻さずに終わる
$runf = Join-Path $PSScriptRoot 'run.txt'; Set-Content -LiteralPath $runf -Value $PID
$keep = 'claude','claude-hands-switch','claude-hands-live','pc-agent','iphone-mcp','pc-mcp','explorer','TextInputHost','OneDrive','ShellExperienceHost','StartMenuExperienceHost','SearchHost','SystemSettings','LockApp'
function OpenApps() { Get-Process | Where-Object { $_.MainWindowHandle -ne 0 -and $keep -notcontains $_.ProcessName -and $_.Path -notlike 'C:\Program Files\S*' } }
# Claude デスクトップ（ふだんの起動では開かない。Claude モードのときだけ開く。2026-12-14 カオルが決めた）。開くのを待つのはロックのあと
$hadClaude = [bool](Get-Process -Name claude -ErrorAction SilentlyContinue)
if (-not $hadClaude) { L "open Claude desktop"; Start-Process explorer.exe 'shell:AppsFolder\Claude_pzs8sxrjxfjjc!Claude' }
Add-Type -Namespace W -Name U -MemberDefinition @'
[DllImport("kernel32.dll")] public static extern uint SetThreadExecutionState(uint f);
[DllImport("kernel32.dll")] public static extern uint GetTickCount();
[DllImport("user32.dll")] public static extern void mouse_event(uint f, int x, int y, uint d, IntPtr e);
[DllImport("user32.dll")] public static extern bool GetLastInputInfo(ref LII p);
[StructLayout(LayoutKind.Sequential)] public struct LII { public uint cb; public uint t; }
[DllImport("ntdll.dll")] public static extern int NtPowerInformation(int level, IntPtr i, int il, IntPtr o, int ol);
[DllImport("user32.dll")] public static extern IntPtr MonitorFromWindow(IntPtr h, uint f);
[DllImport("user32.dll")] public static extern IntPtr GetDesktopWindow();
[DllImport("dxva2.dll")] public static extern bool GetNumberOfPhysicalMonitorsFromHMONITOR(IntPtr h, out uint n);
[DllImport("dxva2.dll")] public static extern bool GetPhysicalMonitorsFromHMONITOR(IntPtr h, uint n, [Out] PM[] a);
[DllImport("dxva2.dll")] public static extern bool SetVCPFeature(IntPtr h, byte c, uint v);
[StructLayout(LayoutKind.Sequential, CharSet=CharSet.Unicode)] public struct PM { public IntPtr h; [MarshalAs(UnmanagedType.ByValTStr, SizeConst=128)] public string d; }
'@
# Windows が画面を消すと、この PC は「眠らない合図」があってもその秒にモダンスタンバイに入り、Claude が届かなくなる（LOG.md 12-20）。
# だから Windows の画面は消さない：画面を消すまでの時間（ふだん・ロック中）を Claude モードの間だけ「しない」にして、
# 見た目はモニターを DDC/CI で切る（05＝切る。赤い LED も消える。12-20）。ふたを閉じていれば本体の画面は消えている。
# このモニター（JAPANNEXT）は 05 でも 04 でも約 10 秒で PC から見えなくなり、DDC ではつけ直せない（12-20 21:07 の記録）。つけるのはモニターの電源ボタン
$SUB = '7516b95f-f776-4464-8c53-06167f40cc99'; $IDLE = '3c0bc021-c8a8-4e07-a973-6b14cbcb2b7e'; $CONLOCK = '8ec4b3a5-6868-48c2-be75-4f3044be88a7'
$saved = Join-Path $PSScriptRoot 'saved-timeouts.txt'
function Q($id) { @(powercfg /q SCHEME_CURRENT $SUB $id | Select-String '(Current|現在).*(0x[0-9a-fA-F]+)' | ForEach-Object { [Convert]::ToUInt32($_.Matches[0].Groups[2].Value, 16) }) }
# ロック中に画面を消す時間は隠れた設定で powercfg /q に出ないので、設定の記録（レジストリ）から読む（無ければ既定の値）
function QLock() {
  $g = (powercfg /getactivescheme) -replace '.*: ([0-9a-f-]{36}).*', '$1'
  foreach ($k in "HKLM:\SYSTEM\CurrentControlSet\Control\Power\User\PowerSchemes\$g\$SUB\$CONLOCK", "HKLM:\SYSTEM\CurrentControlSet\Control\Power\PowerSettings\$SUB\$CONLOCK\DefaultPowerSchemeValues\$g") {
    $v = Get-ItemProperty $k -ErrorAction SilentlyContinue
    if ($v -and $null -ne $v.ACSettingIndex) { return @([uint32]$v.ACSettingIndex, [uint32]$v.DCSettingIndex) }
  }
  @()
}
function SetT($id, $ac, $dc) { powercfg /setacvalueindex SCHEME_CURRENT $SUB $id $ac; powercfg /setdcvalueindex SCHEME_CURRENT $SUB $id $dc }
# モニターが起きた直後などは見つからない・答えないことがある（12-20 21:00 に「no monitor」）ので、2 秒おきに 5 回まで試す
function Mon($v) {
  for ($try = 1; $try -le 5; $try++) {
    $hm = [W.U]::MonitorFromWindow([W.U]::GetDesktopWindow(), 1); $n = 0
    if ([W.U]::GetNumberOfPhysicalMonitorsFromHMONITOR($hm, [ref]$n) -and $n -gt 0) {
      $a = New-Object 'W.U+PM[]' $n; [void][W.U]::GetPhysicalMonitorsFromHMONITOR($hm, $n, $a)
      $ok = $true; foreach ($m in $a) { if (-not [W.U]::SetVCPFeature($m.h, 0xD6, $v)) { $ok = $false } }
      if ($ok) { L ("DDC power " + $v + " ok (try " + $try + ")"); return }
    }
    Start-Sleep -Seconds 2
  }
  L ("DDC power " + $v + " failed 5 times")
}
function Visible() { $hm = [W.U]::MonitorFromWindow([W.U]::GetDesktopWindow(), 1); $n = 0; [W.U]::GetNumberOfPhysicalMonitorsFromHMONITOR($hm, [ref]$n) -and $n -gt 0 }
function Idle() { $p = New-Object W.U+LII; $p.cb = 8; [void][W.U]::GetLastInputInfo([ref]$p); $p.t }
# スマホから Claude モードにしたときなどは、もう Windows が画面を消していて（＝モダンスタンバイ）、この先の「画面を消さない」が効かない。
# 12-20 21:19:43 に画面が消えたあと 21:21 に Claude モードにして、記録はスタンバイのまま（507 なし）だった。だから先にマウスを 0 だけ動かして画面をつける
# いま触ったばかり（PC で押した）なら画面はついているので、待たない
if ([W.U]::GetTickCount() - (Idle) -gt 10000) { [W.U]::mouse_event(0x0001, 0, 0, 0, [IntPtr]::Zero); Start-Sleep -Seconds 2; L "display woken (mouse move 0)" }
# 前回の Claude モードが途中で止まって控えが残っていたら、その控え（元の値）を使う（「しない」を元の値と取り違えない）
if (Test-Path $saved) { $o = (Get-Content $saved) -split ','; L "saved timeouts found (previous run did not restore)" }
else { $o = @((Q $IDLE) + (QLock)); if ($o.Count -eq 4) { Set-Content $saved ($o -join ',') } else { L ("could not read timeouts: " + ($o -join ',')) } }
if ($o.Count -eq 4) { SetT $IDLE 0 0; SetT $CONLOCK 0 0; powercfg /setactive SCHEME_CURRENT; L ("display timeouts off (was idle " + $o[0] + "/" + $o[1] + " lock " + $o[2] + "/" + $o[3] + ")") }
[void][W.U]::SetThreadExecutionState(0x80000003)   # ES_CONTINUOUS|ES_SYSTEM_REQUIRED|ES_DISPLAY_REQUIRED（念のため。効かなくても上の設定で画面は消えない）
# 先にロックして画面を消し、アプリはそのあとで閉じる（2026-12-24 カオル「かなり遅い」。前はアプリを 8 秒待ってからロックした）
rundll32.exe user32.dll,LockWorkStation; L "locked"
$apps = @(OpenApps); foreach ($p in $apps) { L ("close " + $p.ProcessName); [void]$p.CloseMainWindow() }
Start-Sleep -Seconds 2
$sawLock = [bool](Get-Process -Name LogonUI -ErrorAction SilentlyContinue)
Mon 5; $lastOff = Get-Date
L "monitor off (DDC 05)"
schtasks.exe /run /tn '\claude-hands\NetWifi' 2>&1 | Out-Null; L ("Wi-Fi task: " + $LASTEXITCODE)
for ($i = 0; $i -lt 8 -and @(OpenApps).Count; $i++) { Start-Sleep -Seconds 1 }
foreach ($p in @(OpenApps)) { L ("still open (保存の確認などで閉じなかった。止めていない): " + $p.ProcessName) }
if (-not $hadClaude) {
  for ($i = 0; $i -lt 30 -and -not (Get-Process -Name claude -ErrorAction SilentlyContinue); $i++) { Start-Sleep -Seconds 1 }
  if (Get-Process -Name claude -ErrorAction SilentlyContinue) { L "Claude desktop running" } else { L "Claude desktop did not start in 30 s" }
}
powercfg /overlaysetactive 961cc777-2547-4f9d-8174-7d86181b8a7a 2>$null
function Restore() {
  [void][W.U]::SetThreadExecutionState([uint32]2147483648)   # ES_CONTINUOUS だけ＝合図をやめる（0x80000000 と書くと PowerShell 5.1 では負の数になりエラー）
  if ($o.Count -eq 4) { SetT $IDLE $o[0] $o[1]; SetT $CONLOCK $o[2] $o[3]; powercfg /setactive SCHEME_CURRENT; Remove-Item $saved -ErrorAction SilentlyContinue; L "display timeouts restored" }
}
# 前の画面オフの記録（Kernel-Power 506）の理由。$t0 のあとに無ければ ''
function OffReason($t0) { $e = Get-WinEvent -FilterHashtable @{ LogName = 'System'; ProviderName = 'Microsoft-Windows-Kernel-Power'; Id = 506; StartTime = $t0 } -MaxEvents 1 -ErrorAction SilentlyContinue; if ($e) { (($e.Message -replace '\s+', ' ') -replace '.*Reason:\s*', '').Trim() } else { '' } }
# 起きてから何秒か（最後の記録が 507＝スリープや画面オフから出た、のとき）。まだ眠っている（506）なら -1
function WakeAge() { $e = Get-WinEvent -FilterHashtable @{ LogName = 'System'; ProviderName = 'Microsoft-Windows-Kernel-Power'; Id = 506, 507 } -MaxEvents 1 -ErrorAction SilentlyContinue; if ($e -and $e.Id -eq 507) { [int]((Get-Date) - $e.TimeCreated).TotalSeconds } else { -1 } }
# 最後にさわってから何秒か。Idle は「最後にさわった時刻」（起動してからのミリ秒）で、秒数ではない
# （2026-12-24 朝：Idle をそのまま 30 と比べていて、起きるたびに 5 秒以内でまた眠らせた。4 分で 18 回）
function IdleAge() { $d = [int64][W.U]::GetTickCount() - [int64](Idle); if ($d -lt 0) { $d += 4294967296 }; [int]($d / 1000) }
# いまも自分の受け持ちか（あとから始めた Claude モードがあれば、そちらに任せる）
function Mine() { [string](Get-Content -LiteralPath $runf -ErrorAction SilentlyContinue | Select-Object -First 1) -eq [string]$PID }
$stay = 120   # 起きたあと、ロックのままでも眠らせない秒数（パスワードを打つ時間）
# スタートの「スリープ」と同じ命令（ScreenOff。記録の理由は Screen Off Request）で眠らせる。3 回まで。
# **画面を消す時間を戻すのは、ロックを外してから**：先に戻すと、その瞬間に「放置で画面オフ」（Idle Timeout）になり、
# 電源につないでいる間は放置ではスリープしない設定なので、画面が消えただけで朝まで動いたままだった（2026-12-22 夜。LOG.md 12-23）
function GoSleep() {
  for ($try = 1; $try -le 3; $try++) {
    $t0 = (Get-Date).AddSeconds(-1)
    $rc = [W.U]::NtPowerInformation(73, [IntPtr]::Zero, 0, [IntPtr]::Zero, 0); L ("sleep: request rc=0x{0:X8} (try {1})" -f $rc, $try)
    for ($i = 0; $i -lt 8; $i++) {
      Start-Sleep -Seconds 1; $r = OffReason $t0
      if ($r) { L "sleep: standby reason '$r'"; if ($r -notmatch 'Idle Timeout') { return } ; break }
    }
    [W.U]::mouse_event(0x0001, 0, 0, 0, [IntPtr]::Zero); Start-Sleep -Seconds 1   # 画面オフから出して、やり直す
  }
  L "sleep: failed after 3 tries"
}
# ロックの画面（LogonUI）が出ている間：モニターがボタンでつけられて（PC から見える）60 秒触られなければ、また切る
$seen = [bool]$sawLock   # アプリを閉じている間にロックを外されていたら、下の待ちはとばす
for ($i = 0; $i -lt 12 -and -not $seen; $i++) { if (Get-Process -Name LogonUI -ErrorAction SilentlyContinue) { $seen = $true } else { Start-Sleep -Seconds 5 } }
if ($seen) {
  $slept = $false
  while (Get-Process -Name LogonUI -ErrorAction SilentlyContinue) {
    if (-not (Mine)) { L "a newer run took over"; return }
    if ($slept) {   # スリープのあと：ロックを外すのを待つ（Claude モードには戻らない）。マウスなどで起きて、外さないまま、起きてからも最後にさわってからも 2 分たったら、また眠らせる
      Start-Sleep -Seconds 5
      $wa = WakeAge; $ia = IdleAge
      if ($wa -ge $stay -and $ia -ge $stay -and (Get-Process -Name LogonUI -ErrorAction SilentlyContinue)) { L "awake $wa s, untouched $ia s, still locked, sleep again"; GoSleep }
      continue
    }
    Set-Content -LiteralPath $onf -Value (Get-Date -Format o)
    for ($k = 0; $k -lt 5 -and -not (Test-Path -LiteralPath $slp); $k++) { Start-Sleep -Seconds 1 }
    if (Test-Path -LiteralPath $slp) {
      Remove-Item -LiteralPath $onf, $slp -ErrorAction SilentlyContinue   # sleep.txt が消える＝受け取った合図
      L "sleep requested"; $slept = $true
      Start-Sleep -Seconds 4   # 返事がスマホに届くまで
      GoSleep; continue
    }
    if (((Get-Date) - $lastOff).TotalSeconds -gt 30 -and ([W.U]::GetTickCount() - (Idle)) -gt 60000 -and (Visible)) { Mon 5; $lastOff = Get-Date; L "monitor on but no input 60 s, off again" }
  }
  L "unlocked"
} else { L "lock screen not seen in 60 s" }
if (-not (Mine)) { L "a newer run took over"; return }
schtasks.exe /run /tn '\claude-hands\NetLan' 2>&1 | Out-Null; L ("LAN task: " + $LASTEXITCODE)
Remove-Item -LiteralPath $onf -ErrorAction SilentlyContinue
Restore
