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
  public static bool PostMessage(IntPtr h, uint m, IntPtr w, IntPtr l) { Did.Add("displayoff " + (m == 0x0112 && w.ToInt64() == 0xF170 && l.ToInt64() == 2)); return true; }
  public static void mouse_event(uint f, int x, int y, uint d, IntPtr e) { Did.Add("mouse"); }
  public static uint GetTickCount() { return 0; }
} }
'@
$SUB = 's'; $IDLE = 'i'; $CONLOCK = 'c'; $o = @(1800, 180, 30, 30); $lastOff = Get-Date
function L($m) { [W.U]::Did.Add("log $m") }
function Mon($v) { } ; function Visible() { $false } ; function Idle() { 0 }
function SetT($id, $ac, $dc) { [W.U]::Did.Add("set $id $ac $dc") }
function powercfg { }
function schtasks.exe { [W.U]::Did.Add("task " + $args[-1]) }
function rundll32.exe { }
function Get-Process { param($Name) if ($global:Lock -gt 0) { 1 } }
function Get-WinEvent { param($FilterHashtable, $MaxEvents) if ($global:Standby) { 1 } }
function Start-Sleep { param($Seconds) $global:Tick++; $global:Lock--; if ($global:Tick -eq $global:AskAt) { $global:OnSeen = Test-Path -LiteralPath $onf; Set-Content -LiteralPath $slp -Value x } }
$bad = 0
function T($name, $lock, $askAt, $standby, $want, $not) {
  [W.U]::Did.Clear(); $global:Lock = $lock; $global:Tick = 0; $global:AskAt = $askAt; $global:Standby = $standby; $global:OnSeen = $false; Set-Content $saved x
  & ([scriptblock]::Create($src))
  $s = [W.U]::Did -join ' | '; $ng = @()
  foreach ($w in $want) { if ($s -notmatch $w) { $ng += "無い：$w" } }
  foreach ($w in $not) { if ($s -match $w) { $ng += "あってはいけない：$w" } }
  if ((Test-Path $onf) -or (Test-Path $slp) -or (Test-Path $saved)) { $ng += '印か控えが残っている' }
  if ($askAt -gt 0 -and -not $global:OnSeen) { $ng += 'Claude モードの印（on.txt）が無かった' }
  if ($ng) { $script:bad++; "NG $name"; $ng; $s } else { "OK $name" }
}
T 'スリープを頼む → 時間を戻す → 画面を消す → ロックを外すと LAN' 60 7 $true @('sleep requested.*release.*set i 1800 180.*set c 30 30.*displayoff True.*entered standby.*unlocked.*NetLan') @('displayoff.*displayoff', 'set i.*set i', 'mouse')
T 'スリープに入らなければ 3 回までやり直す' 90 7 $false @('(displayoff True.*){3}no standby record.*unlocked.*NetLan') @('(displayoff.*){4}')
T 'スリープなしでロックを外す → 今までどおり' 20 0 $false @('unlocked.*NetLan.*release.*set i 1800 180') @('displayoff', 'set i.*set i')
if ($bad) { exit 1 }; exit 0
