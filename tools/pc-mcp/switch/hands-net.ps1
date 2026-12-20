# claude-hands：Claude モードの回線の切り替え（2026-12-20 カオル「Claude モードのときは Wi-Fi に。ロックを外したら LAN に戻す」。
#   ルーターの LAN の LED がまぶしいため）。予定のタスク \claude-hands\NetWifi・NetLan（SYSTEM）から動く。
#   置き場所は %ProgramData%\claude-hands\bin（カオルの権限では読むだけ）。カオルの権限でできるのはタスクを「起こす」ことだけ
#   wifi：有線 LAN（ASIX）を止める → Wi-Fi が登録済みの接続先につながるのを待つ。40 秒でネットにつながらなければ LAN を戻す（PC が切れたままにならないように）
#   lan ：有線 LAN を戻す（Wi-Fi はそのまま。Windows が有線を優先する）
param([Parameter(Mandatory)][ValidateSet('wifi', 'lan')][string]$Mode)
$log = Join-Path $env:ProgramData 'claude-hands\status\net.txt'
function L($m) { Add-Content -LiteralPath $log -Value ("{0:yyyy-MM-dd HH:mm:ss} {1} {2}" -f (Get-Date), $Mode, $m) -Encoding UTF8 }
function Lan { Get-NetAdapter -ErrorAction SilentlyContinue | Where-Object { $_.InterfaceDescription -like '*ASIX*' } }
function WifiOnline {
  $w = Get-NetAdapter -Name 'Wi-Fi' -ErrorAction SilentlyContinue
  if (-not $w -or $w.Status -ne 'Up') { return $false }
  $p = Get-NetConnectionProfile -InterfaceIndex $w.ifIndex -ErrorAction SilentlyContinue
  [bool]($p -and $p.IPv4Connectivity -eq 'Internet')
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
  } else {
    $lan = Lan
    if ($lan -and $lan.Status -eq 'Disabled') { Enable-NetAdapter -InputObject $lan -Confirm:$false; L ('LAN on: ' + $lan.Name) } else { L 'LAN already on' }
  }
} catch { L ('error: ' + $_.Exception.Message) }
# 記録は 300 行まで
$all = @(Get-Content -LiteralPath $log -ErrorAction SilentlyContinue)
if ($all.Count -gt 300) { Set-Content -LiteralPath $log -Value $all[-300..-1] -Encoding UTF8 }
