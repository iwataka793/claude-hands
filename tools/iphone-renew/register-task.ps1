# register-task.ps1：iphone-renew.ps1 をタスク スケジューラに登録する（管理者は要らない）。
#   引数なし                        … いつもの登録（3 時間ごと。PC が眠っていた回は、起きたらすぐ）
#   -TestAt 12:35 -TestArgs '-TestFail' … その時刻に 1 回だけ動く試しの登録（名前は「iPhone 期限の更新（試し）」）
#   -RemoveTest                     … 試しの登録を外す
param([string]$TestAt, [string]$TestArgs = '', [switch]$RemoveTest)
$ErrorActionPreference = 'Stop'
$name = 'iPhone 期限の更新'
$test = 'iPhone 期限の更新（試し）'
if ($RemoveTest) { Get-ScheduledTask -TaskName $test -ErrorAction SilentlyContinue | Unregister-ScheduledTask -Confirm:$false; '試しの登録を外した'; return }
$ps1 = Join-Path $PSScriptRoot 'iphone-renew.ps1'
$arg = "--headless powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -File `"$ps1`" $TestArgs".Trim()
$act = New-ScheduledTaskAction -Execute "$env:SystemRoot\System32\conhost.exe" -Argument $arg -WorkingDirectory $PSScriptRoot
$set = New-ScheduledTaskSettingsSet -StartWhenAvailable -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -MultipleInstances IgnoreNew -ExecutionTimeLimit (New-TimeSpan -Minutes 10)
$who = New-ScheduledTaskPrincipal -UserId "$env:USERDOMAIN\$env:USERNAME" -LogonType Interactive -RunLevel Limited
if ($TestAt) {
  $tr = New-ScheduledTaskTrigger -Once -At ([datetime]$TestAt); $n = $test
} else {
  $tr = New-ScheduledTaskTrigger -Once -At (Get-Date).Date.AddMinutes(10) -RepetitionInterval (New-TimeSpan -Hours 3); $n = $name
}
Register-ScheduledTask -TaskName $n -Action $act -Trigger $tr -Settings $set -Principal $who -Description 'iPhone の LiveContainer・WebDriverAgent の期限を延ばして通知する（claude-hands の tools/iphone-renew）' -Force | Out-Null
$i = Get-ScheduledTaskInfo -TaskName $n
"登録した：$n・次は $($i.NextRunTime)"
