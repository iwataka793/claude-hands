# claude-hands：Claude モードの回線の切り替え（2026-12-20 カオル「Claude モードのときは Wi-Fi に。ロックを外したら LAN に戻す」。
#   ルーターの LAN の LED がまぶしいため）。予定のタスク \claude-hands\NetWifi・NetLan（SYSTEM）から動く。
#   置き場所は %ProgramData%\claude-hands\bin（カオルの権限では読むだけ）。カオルの権限でできるのはタスクを「起こす」ことだけ
#   wifi：有線 LAN（ASIX）を止める → Wi-Fi が登録済みの接続先につながるのを待つ。40 秒でネットにつながらなければ LAN を戻す（PC が切れたままにならないように）
#   lan ：有線 LAN を戻す（Wi-Fi はそのまま。Windows が有線を優先する）
# ふつうのスリープのとき（2026-12-22 カオル「スリープモード中に Wi-Fi にしてルーターの LED を消したい」）。予定のタスク NetSleep・NetWake から動く
#   sleep：スリープに入った（Kernel-Power 506）→ 有線 LAN を止める。Wi-Fi は Windows がつなぐ。つながらなくても LAN は戻さない（夜中に LED がつかないように）
#   wake ：スリープを出た（507）・ロックを外した・サインインした → ロック中でなければ LAN を戻す。
#          スリープ中も 507 と 506 が同じ秒に出ることがある（12-21〜22 の記録）ので、ロック中は何もしない
param([Parameter(Mandatory)][ValidateSet('wifi', 'lan', 'sleep', 'wake')][string]$Mode)
$log = Join-Path $env:ProgramData 'claude-hands\status\net.txt'
function L($m) { Add-Content -LiteralPath $log -Value ("{0:yyyy-MM-dd HH:mm:ss} {1} {2}" -f (Get-Date), $Mode, $m) -Encoding UTF8 }
function Lan { Get-NetAdapter -ErrorAction SilentlyContinue | Where-Object { $_.InterfaceDescription -like '*ASIX*' } }
function Locked { [bool](Get-Process -Name LogonUI -ErrorAction SilentlyContinue) }
function LastPower { (Get-WinEvent -FilterHashtable @{ LogName = 'System'; ProviderName = 'Microsoft-Windows-Kernel-Power'; Id = 506, 507 } -MaxEvents 1 -ErrorAction SilentlyContinue).Id }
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
  } elseif ($Mode -eq 'sleep') {
    $w = Get-NetAdapter -Name 'Wi-Fi' -ErrorAction SilentlyContinue
    if (-not $w) { L 'no Wi-Fi adapter, stay on LAN'; return }
    if ($w.Status -eq 'Disabled') { Enable-NetAdapter -Name 'Wi-Fi' -Confirm:$false; L 'Wi-Fi enabled' }
    $lan = Lan
    if (-not $lan -or $lan.Status -eq 'Disabled') { L 'LAN already off'; return }
    Disable-NetAdapter -InputObject $lan -Confirm:$false; L ('LAN off: ' + $lan.Name)
    # 止めている間にカオルが戻っていたら、すぐ戻す
    if ((LastPower) -eq 507 -and -not (Locked)) { Enable-NetAdapter -InputObject $lan -Confirm:$false; L 'already awake, LAN back on'; return }
    for ($i = 0; $i -lt 40 -and -not (WifiOnline); $i++) { Start-Sleep -Seconds 1 }
    if (WifiOnline) { L ("Wi-Fi online after {0} s" -f $i) } else { L 'Wi-Fi not online in 40 s (LAN stays off until unlock)' }
  } elseif ($Mode -eq 'wake') {
    # ロックを外した直後は LogonUI が少し残るので、20 秒まで待つ
    for ($i = 0; $i -lt 20 -and (Locked); $i++) { Start-Sleep -Seconds 1 }
    if (Locked) { L 'locked, LAN stays off'; return }
    $lan = Lan
    if ($lan -and $lan.Status -eq 'Disabled') { Enable-NetAdapter -InputObject $lan -Confirm:$false; L ('LAN on: ' + $lan.Name) }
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
