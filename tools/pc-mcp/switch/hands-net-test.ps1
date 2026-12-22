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
T '止めている間に戻ってきたら LAN を戻す' sleep Up Disconnected Internet 0 507 Up
T 'もう止まっている' sleep Disabled Up Internet 999 506 Disabled
T 'Wi-Fi が無効なら有効にしてから止める' sleep Up Disabled Internet 999 506 Disabled
T 'ロック中に 507 が出ても LAN は戻さない' wake Disabled Up Internet 999 506 Disabled
T 'ロックを外すと LAN に戻す' wake Disabled Up Internet 0 507 Up
T 'ロックの画面が 5 秒残っても LAN に戻す' wake Disabled Up Internet 5 507 Up
T 'Claude モード：Wi-Fi にする' wifi Up Disconnected Internet 999 506 Disabled
T 'Claude モード：Wi-Fi がだめなら LAN に戻す' wifi Up Disconnected None 999 506 Up
T 'Claude モード：LAN に戻す' lan Disabled Up Internet 0 507 Up
if (Select-String -LiteralPath $log -Pattern 'error:' -Quiet) { $bad++; 'NG 記録にエラーがある'; Get-Content -LiteralPath $log -Encoding UTF8 }
if ($Tasks) {
  New-Item -ItemType Directory -Force -Path "$env:ProgramData\claude-hands\bin" | Out-Null
  & (Join-Path $PSScriptRoot 'hands-net-setup.ps1') -User $env:USERNAME
  foreach ($c in @(@('NetSleep', 1, 'EventID=506'), @('NetWake', 3, 'EventID=507'))) {
    [xml]$x = Export-ScheduledTask -TaskPath '\claude-hands\' -TaskName $c[0]
    $n = @($x.Task.Triggers.ChildNodes).Count
    if ($n -eq $c[1] -and $x.OuterXml.Contains($c[2])) { "OK $($c[0]) のきっかけ $n 個" } else { $bad++; "NG $($c[0])"; $x.Task.Triggers.OuterXml }
    if ($c[0] -eq 'NetWake' -and -not $x.OuterXml.Contains('SessionUnlock')) { $bad++; 'NG NetWake にロックを外したときのきっかけが無い' }
  }
}
if ($bad) { "NG が $bad 個"; exit 1 }
'全部 OK'
