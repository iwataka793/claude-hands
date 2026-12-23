# claude-hands：Claude モードの台本（claude-mode.ps1）の、ロック中の見張りとスリープの試し。本物の PC は触らない（まねの関数に置き換える）。CI で動かす
$src = [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'claude-mode.ps1'))
$i = $src.IndexOf('function Restore()'); if ($i -lt 0) { 'NG 台本の形が変わった'; exit 1 }
$src = $src.Substring($i)
$d = Join-Path $env:TEMP 'claude-mode-test'; New-Item -ItemType Directory $d -Force | Out-Null
$onf = Join-Path $d 'on.txt'; $slp = Join-Path $d 'sleep.txt'; $saved = Join-Path $d 'saved.txt'
Add-Type -TypeDefinition @'
using System; using System.Collections.Generic;
namespace W { public static class U {
  public static List<string> Did = new List<string>();
  public static uint SetThreadExecutionState(uint f) { Did.Add("release"); return 1; }
  public static int NtPowerInformation(int level, IntPtr i, int il, IntPtr o, int ol) { Did.Add("ask " + level); return 0; }
  public static void mouse_event(uint f, int x, int y, uint d, IntPtr e) { Did.Add("mouse"); }
  public static uint GetTickCount() { return 0; }
} }
'@
$SUB = 's'; $IDLE = 'i'; $CONLOCK = 'c'; $o = @(1800, 180, 30, 30); $lastOff = Get-Date
function L($m) { [W.U]::Did.Add("log $m") }
function Mon($v) { } ; function Visible() { $false } ; function Idle() { $global:IdleSec }
function SetT($id, $ac, $dc) { [W.U]::Did.Add("set $id $ac $dc") }
function powercfg { }
function schtasks.exe { [W.U]::Did.Add("task " + $args[-1]) }
function rundll32.exe { }
function Get-Process { param($Name) if ($global:Lock -gt 0) { 1 } }
function Get-WinEvent { param($FilterHashtable, $MaxEvents, $ErrorAction)
  if (@($FilterHashtable.Id).Count -eq 2) { return [pscustomobject]@{ Id = $(if ($global:WakeAt -gt 0 -and $global:Tick -ge $global:WakeAt -and @([W.U]::Did | Where-Object { $_ -match '^ask' }).Count -lt 2) { 507 } else { 506 }) } }
  if ($global:Reason) { [pscustomobject]@{ Id = 506; Message = "The system is entering Modern Standby `r`nReason: $($global:Reason)." } } }
function Start-Sleep { param($Seconds) $global:Tick++; $global:Lock--; if ($global:Tick -eq $global:AskAt) { $global:OnSeen = Test-Path -LiteralPath $onf; Set-Content -LiteralPath $slp -Value x } }
$bad = 0
function T($name, $lock, $askAt, $reason, $wakeAt, $untouched, $want, $not) {
  [W.U]::Did.Clear(); $global:Lock = $lock; $global:Tick = 0; $global:AskAt = $askAt; $global:Reason = $reason; $global:WakeAt = $wakeAt; $global:IdleSec = $untouched; $global:OnSeen = $false; Set-Content $saved x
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
T 'マウスで起きて、ロックのまま 30 秒さわらない → また眠らせる' 90 7 'Screen Off Request' 25 40 @("(ask 73.*){1}still locked, sleep again.*ask 73.*$end") @('(ask 73.*){3}')
T '起きたばかり（さわっている）なら眠らせない' 90 7 'Screen Off Request' 25 3 @("ask 73.*$end") @('ask 73.*ask 73')
T 'スリープなしでロックを外す → 今までどおり' 20 0 '' 0 0 @($end) @('ask 73', 'set i.*set i')
if ($bad) { exit 1 }; exit 0
