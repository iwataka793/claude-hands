# claude-hands：Claude モードの台本（claude-mode.ps1）の、ロック中の見張りとスリープの試し。本物の PC は触らない（まねの関数に置き換える）。CI で動かす
$src = [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'claude-mode.ps1'))
$i = $src.IndexOf('function Restore()'); if ($i -lt 0) { 'NG 台本の形が変わった'; exit 1 }
if ($src -notmatch 'function Idle\(\) \{[^\r\n]*GetLastInputInfo[^\r\n]*; \$p\.t \}') { 'NG Idle の返す値が変わった（下のまねも直す）'; exit 1 }
$src = $src.Substring($i)
$d = Join-Path $env:TEMP 'claude-mode-test'; New-Item -ItemType Directory $d -Force | Out-Null
$onf = Join-Path $d 'on.txt'; $slp = Join-Path $d 'sleep.txt'; $saved = Join-Path $d 'saved.txt'; $runf = Join-Path $d 'run.txt'
Add-Type -TypeDefinition @'
using System; using System.Collections.Generic;
namespace W { public static class U {
  public static List<string> Did = new List<string>();
  public static uint SetThreadExecutionState(uint f) { Did.Add("release"); return 1; }
  public static int NtPowerInformation(int level, IntPtr i, int il, IntPtr o, int ol) { Did.Add("ask " + level); return 0; }
  public static void mouse_event(uint f, int x, int y, uint d, IntPtr e) { Did.Add("mouse"); }
  public static uint GetTickCount() { return 90000000; }
} }
'@
$SUB = 's'; $IDLE = 'i'; $CONLOCK = 'c'; $o = @(1800, 180, 30, 30); $lastOff = Get-Date
function L($m) { [W.U]::Did.Add("log $m") }
function Mon($v) { } ; function Visible() { $false } ; function Idle() { [uint32](90000000 - 1000 * $global:IdleSec) }   # 本物と同じで「最後にさわった時刻（ミリ秒）」を返す（秒数を返すまねにしていて、2026-12-24 の誤りを見のがした）
function SetT($id, $ac, $dc) { [W.U]::Did.Add("set $id $ac $dc") }
function powercfg { }
function schtasks.exe { [W.U]::Did.Add("task " + $args[-1]) }
function rundll32.exe { }
function Get-Process { param($Name) if ($global:Lock -gt 0) { 1 } }
function Get-WinEvent { param($FilterHashtable, $MaxEvents, $ErrorAction)
  if (@($FilterHashtable.Id).Count -eq 2) { return [pscustomobject]@{ TimeCreated = (Get-Date).AddSeconds(-$global:WokeSec); Id = $(if ($global:WakeAt -gt 0 -and $global:Tick -ge $global:WakeAt -and @([W.U]::Did | Where-Object { $_ -match '^ask' }).Count -lt 2) { 507 } else { 506 }) } }
  if ($global:Reason) { [pscustomobject]@{ Id = 506; Message = "The system is entering Modern Standby `r`nReason: $($global:Reason)." } } }
function Start-Sleep { param($Seconds) $global:Tick++; $global:Lock--; if ($global:Tick -eq $global:AskAt) { $global:OnSeen = Test-Path -LiteralPath $onf; Set-Content -LiteralPath $slp -Value x } }
$bad = 0
function T($name, $lock, $askAt, $reason, $wakeAt, $untouched, $want, $not, $woke = 0) {
  [W.U]::Did.Clear(); $global:Lock = $lock; $global:Tick = 0; $global:AskAt = $askAt; $global:Reason = $reason; $global:WakeAt = $wakeAt; $global:IdleSec = $untouched; $global:WokeSec = $woke; $global:OnSeen = $false; Set-Content $saved x; Set-Content $runf $PID
  & ([scriptblock]::Create($src))
  $s = [W.U]::Did -join ' | '; $ng = @()
  foreach ($w in $want) { if ($s -notmatch $w) { $ng += "無い：$w" } }
  foreach ($w in $not) { if ($s -match $w) { $ng += "あってはいけない：$w" } }
  if ((Test-Path $onf) -or (Test-Path $slp) -or (Test-Path $saved)) { $ng += '印か控えが残っている' }
  if ($askAt -gt 0 -and -not $global:OnSeen) { $ng += 'Claude モードの印（on.txt）が無かった' }
  if ($ng) { $script:bad++; "NG $name"; $ng; $s } else { "OK $name" }
}
$end = 'unlocked.*NetLan.*release.*set i 1800 180.*set c 30 30'
T 'スリープを頼む → 眠る命令 → ロックを外してから時間を戻す' 60 7 'Screen Off Request' 0 0 @("sleep requested.*ask 73.*standby reason 'Screen Off Request.'.*$end") @('ask 73.*ask 73', 'set i.*set i', 'mouse', 'set i.*ask 73')
T '放置の画面オフになったら（昨夜の形）、成功にせず 3 回までやり直す' 90 7 'Idle Timeout' 0 0 @("(ask 73.*){3}failed after 3.*$end") @('(ask 73.*){4}')
T '記録が出なければ 3 回までやり直す' 90 7 '' 0 0 @("(ask 73.*){3}failed after 3.*$end") @('(ask 73.*){4}')
T 'マウスで起きて、ロックのまま 2 分さわらない → また眠らせる' 90 7 'Screen Off Request' 25 130 @("(ask 73.*){1}still locked, sleep again.*ask 73.*$end") @('(ask 73.*){3}') 130
T '起きて 5 秒。さわったことが数に入らなくても（12-24 朝の形）眠らせない' 90 7 'Screen Off Request' 25 38000 @("ask 73.*$end") @('ask 73.*ask 73') 5
T '起きて 10 分、いまパスワードを打っている → 眠らせない' 90 7 'Screen Off Request' 25 3 @("ask 73.*$end") @('ask 73.*ask 73') 600
T '起きたばかり（さわっている）なら眠らせない' 90 7 'Screen Off Request' 25 3 @("ask 73.*$end") @('ask 73.*ask 73') 3
T 'スリープなしでロックを外す → 今までどおり' 20 0 '' 0 0 @($end) @('ask 73', 'set i.*set i')
# あとから始めた Claude モードがあれば、前の方は何も戻さずに終わる（戻すと、新しい方の「画面を消さない」が消える）
[W.U]::Did.Clear(); $global:Lock = 20; $global:Tick = 0; $global:AskAt = 0; Set-Content $saved x; Set-Content $runf 1
& ([scriptblock]::Create($src)); $s = [W.U]::Did -join ' | '
if ($s -match 'took over' -and $s -notmatch 'NetLan|release|set ' -and (Test-Path $saved)) { 'OK 新しい方に任せて終わる' } else { $bad++; 'NG 新しい方に任せて終わる'; $s }
# 順番：ロック → アプリを閉じる → モニターを切る（前はアプリを 8 秒待ってからロックした。2026-12-24）
$all = [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'claude-mode.ps1'))
$at = @('SetT $CONLOCK 0 0', 'rundll32.exe user32.dll,LockWorkStation', '$p.CloseMainWindow()', "`nMon 5;", 'NetWifi''', 'still open') | ForEach-Object { $all.IndexOf($_) }
if ($at -notcontains -1 -and "$at" -eq "$($at | Sort-Object)") { 'OK 順番：画面を消さない設定 → ロック → 閉じる → モニター → Wi-Fi' } else { $bad++; "NG 順番 $at" }
if ($bad) { exit 1 }; exit 0
