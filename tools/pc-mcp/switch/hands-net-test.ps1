# claude-hands：回線の切り替え（hands-net.ps1）の試し。本物の回線は触らない（Windows の命令をまねの関数に置き換える）。CI で動かす。
#   -Tasks を付けると、管理者で hands-net-setup.ps1 を本当に動かして、タスクのきっかけが付くかも見る（CI の使い捨ての Windows だけ）
param([switch]$Tasks)
$log = Join-Path $env:TEMP 'claude-hands-net-test.txt'
Remove-Item -LiteralPath $log -ErrorAction SilentlyContinue
$src = [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'hands-net.ps1'))
$from = "Join-Path `$env:ProgramData 'claude-hands\status\net.txt'"
if (-not $src.Contains($from)) { 'NG 記録の場所の行が変わった'; exit 1 }
$global:TestLog = $log; $src = $src.Replace($from, '$global:TestLog')
function global:Get-NetAdapter { param($Name)
  if ($Name -eq 'Wi-Fi') { [pscustomobject]@{ Name = 'Wi-Fi'; InterfaceDescription = 'Intel'; Status = $global:W; ifIndex = 1 } }
  else { [pscustomobject]@{ Name = 'LAN'; InterfaceDescription = 'ASIX USB'; Status = $global:S; ifIndex = 2 } } }
function global:Disable-NetAdapter { param($InputObject, [switch]$Confirm) $global:S = 'Disabled'; $global:W = 'Up' }
function global:Enable-NetAdapter { param($InputObject, $Name, [switch]$Confirm) if ($Name) { $global:W = 'Up' } else { $global:S = 'Up' } }
function global:Get-NetConnectionProfile { param($InterfaceIndex) [pscustomobject]@{ IPv4Connectivity = $global:Net } }
function global:Get-Process { param($Name) if ($global:LockFor -gt 0) { $global:LockFor--; 1 } }
function global:Get-WinEvent { param($FilterHashtable, $MaxEvents) [pscustomobject]@{ Id = $global:Ev } }
function global:Start-Sleep { param($Seconds) }
$sb = [scriptblock]::Create($src); $bad = 0
function T($name, $mode, $lan, $wifi, $net, $lockfor, $ev, $expect) {
  $global:S = $lan; $global:W = $wifi; $global:Net = $net; $global:LockFor = $lockfor; $global:Ev = $ev
  & $sb -Mode $mode
  if ($global:S -eq $expect) { "OK $name" } else { $script:bad++; "NG $name：LAN は $($global:S)（$expect のはず）" }
}
T 'スリープに入る → LAN を止める' sleep Up Disconnected Internet 999 506 Disabled
T 'スリープ中に Wi-Fi がつながらなくても LAN は戻さない' sleep Up Disconnected None 999 506 Disabled
T 'もう止まっている' sleep Disabled Up Internet 999 506 Disabled
T 'Wi-Fi が無効なら有効にしてから止める' sleep Up Disabled Internet 999 506 Disabled
T 'ロック中に画面がついても LAN は戻さない' wake Disabled Up Internet 999 506 Disabled
T 'ロックを外すと LAN に戻す' wake Disabled Up Internet 0 507 Up
T 'ロックの画面が 5 秒残っても LAN に戻す' wake Disabled Up Internet 5 507 Up
T 'Claude モード：Wi-Fi にする' wifi Up Disconnected Internet 999 506 Disabled
T 'Claude モード：Wi-Fi がだめなら LAN に戻す' wifi Up Disconnected None 999 506 Up
T 'Claude モード：LAN に戻す' lan Disabled Up Internet 0 507 Up
# 見張り役の流れ（画面の合図とロックの様子をまねの型で流す）。合図 -1 は「1 秒たった」、-99 は終わり
Add-Type -TypeDefinition @'
using System.Collections.Generic;
public static class HandsDisplay {
  public static Queue<int[]> Q = new Queue<int[]>(); static int ses = 1; public static bool Logon;
  public static uint Start() { return 0; } public static void Hold(bool on) { }
  public static int Next(int ms) { if (Q.Count == 0) return -99; var e = Q.Dequeue(); if (e[0] == -1 && ms == -1) return -99; ses = e[1]; Logon = e[2] == 1; return e[0]; }
  public static int Session() { return ses; }
}
'@
function global:Get-Process { param($Name) if ([HandsDisplay]::Logon) { 1 } }
# 1 つの合図＝（合図・ロックの様子 0 ロック中／1 開いている・ロックの画面のプログラムが出ているか）
function W($name, $events, $expect, $start = 'Up') {
  [HandsDisplay]::Q.Clear(); foreach ($e in $events) { [HandsDisplay]::Q.Enqueue([int[]]$e) }
  $global:S = $start; $global:W = 'Disconnected'; $global:Net = 'Internet'
  & $sb -Mode watch
  if ($global:S -eq $expect) { "OK 見張り役：$name" } else { $script:bad++; "NG 見張り役：$name：LAN は $($global:S)（$expect のはず）" }
}
W 'スリープに入る → 止める' @((1,1,0), (0,1,0)) Disabled
W '11:04 の形（ロックせずに起きたがロックの画面のプログラムだけ残る）→ 戻す' @((1,1,0), (0,1,1), (1,1,1)) Up
W 'ロック中に画面がついただけ → 止めたまま' @((0,1,0), (1,0,1), (-1,0,1), (-1,0,1), (0,0,1)) Disabled
W 'ロックを外した（合図は来ない）→ 1 秒おきに見て戻す' @((0,1,0), (1,0,1), (-1,0,1), (-1,1,1)) Up
W 'ロックの様子が分からなくても、ロックの画面が消えたら戻す' @((0,1,0), (1,-1,1), (-1,-1,1), (-1,-1,0)) Up
W 'スリープを 2 回くり返しても戻す' @((0,1,0), (1,1,1), (0,1,0), (1,1,1)) Up
W 'Claude モードが止めた LAN には触らない' @((1,0,1), (2,0,1), (1,0,1)) Disabled Disabled
if (Select-String -LiteralPath $log -Pattern 'error:' -Quiet) { $bad++; 'NG 記録にエラーがある'; Get-Content -LiteralPath $log -Encoding UTF8 }
if ($Tasks) {
  New-Item -ItemType Directory -Force -Path "$env:ProgramData\claude-hands\bin" | Out-Null
  & (Join-Path $PSScriptRoot 'hands-net-setup.ps1') -User $env:USERNAME
  $q = Get-ScheduledTask -TaskPath '\claude-hands\' | ForEach-Object TaskName
  if ($q -contains 'NetSleep') { $bad++; 'NG 前の NetSleep が残っている' }
  $x = Export-ScheduledTask -TaskPath '\claude-hands\' -TaskName 'NetWake'
  if ($x.Contains('SessionUnlock')) { 'OK NetWake：ロックを外したときのきっかけ' } else { $bad++; 'NG NetWake にロックを外したときのきっかけが無い' }
  # 見張り役が動き続け、Windows から画面の合図を受け取れているか（登録した瞬間に今の様子が 1 回来る）
  $end = (Get-Date).AddSeconds(60); $ev = @()
  do { [Threading.Thread]::Sleep(2000)
    $ev = @(Microsoft.PowerShell.Diagnostics\Get-WinEvent -FilterHashtable @{ LogName = 'Application'; ProviderName = 'claude-hands' } -ErrorAction SilentlyContinue | ForEach-Object Message)
  } until (($ev -match 'display \d') -or (Get-Date) -gt $end)
  $ev | Select-Object -First 6 | ForEach-Object { "   記録：$_" }
  if ($ev -match 'watch start rc=0') { 'OK 見張り役が始まった' } else { $bad++; 'NG 見張り役が始まらない' }
  if ($ev -match 'display \d') { 'OK 画面の合図を受け取った' } else { $bad++; 'NG 画面の合図が来ない' }
  if ((Get-ScheduledTask -TaskPath '\claude-hands\' -TaskName 'NetWatch').State -eq 'Running') { 'OK 見張り役は動いたまま' } else { $bad++; 'NG 見張り役が止まった' }
  Stop-ScheduledTask -TaskPath '\claude-hands\' -TaskName 'NetWatch'
}
if ($bad) { "NG が $bad 個"; exit 1 }
'全部 OK'
