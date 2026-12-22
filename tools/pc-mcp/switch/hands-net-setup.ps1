# claude-hands：Claude モードの回線の切り替えの仕事を入れる（管理者で。hands-protect.ps1 から呼ぶ・単独でも動く。UAC はカオル）
#   hands-net.ps1 を %ProgramData%\claude-hands\bin に置き、予定のタスク \claude-hands\NetWifi・NetLan（SYSTEM）を作る。
#   ふつうのスリープ用に NetSleep（スリープに入ったとき）・NetWake（出たとき・ロックを外したとき・サインインしたとき）も作る（2026-12-22）
#   カオルの権限では「起こす」だけできる（中身は変えられない）。PhoneAllow と同じ作り
param([Parameter(Mandatory)][string]$User)
$ErrorActionPreference = 'Stop'
$H = Join-Path $env:ProgramData 'claude-hands'
if (-not (Test-Path -LiteralPath "$H\bin")) { throw "$H\bin が無い（先に pc-setup.bat の守りの場所を作る）" }
$usr = (New-Object System.Security.Principal.NTAccount($User)).Translate([System.Security.Principal.SecurityIdentifier])
Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'hands-net.ps1') -Destination "$H\bin\hands-net.ps1" -Force
$svc = New-Object -ComObject Schedule.Service; $svc.Connect()
foreach ($m in 'wifi', 'lan') {
  $name = @{ wifi = 'NetWifi'; lan = 'NetLan' }[$m]
  $act = New-ScheduledTaskAction -Execute 'powershell.exe' -Argument "-NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File `"$H\bin\hands-net.ps1`" -Mode $m"
  $set = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Minutes 2) -MultipleInstances IgnoreNew
  $pri = New-ScheduledTaskPrincipal -UserId 'SYSTEM' -LogonType ServiceAccount -RunLevel Highest
  Register-ScheduledTask -TaskPath '\claude-hands\' -TaskName $name -Action $act -Settings $set -Principal $pri -Description "claude-hands：Claude モードの回線（$m）。claude-mode.ps1 が起こす" -Force | Out-Null
  $svc.GetFolder('\claude-hands').GetTask($name).SetSecurityDescriptor("D:(A;;FA;;;SY)(A;;FA;;;BA)(A;;GRGX;;;$($usr.Value))", 0)
  "OK 回線の仕事（\claude-hands\$name）"
}
# ふつうのスリープ：Windows の合図で自動で動く
$ns = 'root/Microsoft/Windows/TaskScheduler'
function EventTrig($id) {
  $t = New-CimInstance -CimClass (Get-CimClass -Namespace $ns -ClassName MSFT_TaskEventTrigger) -ClientOnly
  $t.Enabled = $true
  $t.Subscription = "<QueryList><Query Id='0' Path='System'><Select Path='System'>*[System[Provider[@Name='Microsoft-Windows-Kernel-Power'] and EventID=$id]]</Select></Query></QueryList>"
  $t
}
$unlock = New-CimInstance -CimClass (Get-CimClass -Namespace $ns -ClassName MSFT_TaskSessionStateChangeTrigger) -ClientOnly
$unlock.Enabled = $true; $unlock.StateChange = 8
foreach ($d in @(
    @{ name = 'NetSleep'; mode = 'sleep'; trig = @(EventTrig 506); text = 'スリープに入ったら有線 LAN を止めて Wi-Fi にする' },
    @{ name = 'NetWake'; mode = 'wake'; trig = @((EventTrig 507), $unlock, (New-ScheduledTaskTrigger -AtLogOn)); text = 'ロックを外したら有線 LAN に戻す' })) {
  $act = New-ScheduledTaskAction -Execute 'powershell.exe' -Argument "-NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File `"$H\bin\hands-net.ps1`" -Mode $($d.mode)"
  $set = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Minutes 2) -MultipleInstances Queue
  $pri = New-ScheduledTaskPrincipal -UserId 'SYSTEM' -LogonType ServiceAccount -RunLevel Highest
  Register-ScheduledTask -TaskPath '\claude-hands\' -TaskName $d.name -Action $act -Settings $set -Principal $pri -Trigger $d.trig -Description "claude-hands：$($d.text)" -Force | Out-Null
  $svc.GetFolder('\claude-hands').GetTask($d.name).SetSecurityDescriptor("D:(A;;FA;;;SY)(A;;FA;;;BA)(A;;GRGX;;;$($usr.Value))", 0)
  "OK スリープの仕事（\claude-hands\$($d.name)）"
}
