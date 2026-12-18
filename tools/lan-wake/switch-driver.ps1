# 有線 LAN（ハブの中の ASIX AX88179A）のドライバーを 4.22.1.0（oem122.inf）に切り替えて、起こす働きが Windows に見えるようになるかを記録する（2026-12-17）
# 管理者で動かす。切り替えたあと 90 秒以内にネットが戻らなければ、元の 4.20.2.0（oem134.inf）に自動で戻す
# 使い方：powershell -ExecutionPolicy Bypass -File switch-driver.ps1 [new|old]   （new＝4.22.1.0・old＝4.20.2.0 に戻す）
param([string]$to = "new")
$ErrorActionPreference = "Continue"
$log = Join-Path $PSScriptRoot "switch-driver.log"
function L($m){ $s = (Get-Date -Format "HH:mm:ss") + " " + $m; Add-Content -Path $log -Value $s -Encoding UTF8 }
$hw = 'USB\VID_0B95&PID_1790&REV_0200'; $id = (Get-PnpDevice -PresentOnly | Where-Object { $_.InstanceId -like 'USB\VID_0B95&PID_1790\*' } | Select-Object -First 1).InstanceId; $nic = 'イーサネット 2'; $gw = '100.64.1.1'
$inf = @{ new = "$env:windir\INF\oem122.inf"; old = "$env:windir\INF\oem134.inf" }
Add-Type -Namespace W -Name N -MemberDefinition @'
[DllImport("newdev.dll", CharSet=CharSet.Unicode, SetLastError=true)]
public static extern bool UpdateDriverForPlugAndPlayDevices(System.IntPtr hwnd, string hardwareId, string infPath, uint flags, out bool reboot);
'@
function State($tag){
  $v = (pnputil /enum-devices /instanceid $id /drivers 2>&1 | Select-String 'Driver Version' | Select-Object -First 1).ToString().Trim()
  L "[$tag] 入っている版: $v"
  try { $pm = Get-NetAdapterPowerManagement -Name $nic -ErrorAction Stop; L ("[$tag] 電源の働き：WakeOnMagicPacket=" + $pm.WakeOnMagicPacket + " DeviceSleepOnDisconnect=" + $pm.DeviceSleepOnDisconnect + " AllowComputerToTurnOffDevice=" + $pm.AllowComputerToTurnOffDevice) }
  catch { L "[$tag] 電源の働きの問い合わせ：エラー $($_.Exception.Message)" }
  L ("[$tag] 起こせる機器にできる: " + ((powercfg /devicequery wake_programmable) -join ' / '))
  L ("[$tag] 起こせる機器（今）: " + ((powercfg /devicequery wake_armed) -join ' / '))
}
function Swap($which){
  $r = $false; $ok = [W.N]::UpdateDriverForPlugAndPlayDevices([IntPtr]::Zero, $hw, $inf[$which], 1, [ref]$r)
  L "切り替え（$which・$($inf[$which])）：結果=$ok エラー=$([Runtime.InteropServices.Marshal]::GetLastWin32Error()) 再起動が要る=$r"
}
function NetOK(){ for($i=0; $i -lt 18; $i++){ Start-Sleep 5; if(Test-Connection $gw -Count 1 -Quiet){ return $true } }; return $false }
L "==== 始め（$to）管理者=$(([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator))"
State "前"
Swap $to
if (NetOK) { L "ネットが戻った" } else { L "90 秒でネットが戻らない → 元に戻す"; Swap ($(if($to -eq 'new'){'old'}else{'new'})); if (NetOK) { L "戻した版でネットが戻った" } else { L "戻してもネットが戻らない" } }
Start-Sleep 5
State "後"
L "==== おわり"
