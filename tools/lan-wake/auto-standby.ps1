# 寝ている間に有線 LAN（ハブの中の ASIX）が落ち着くかを、設定を変えながら自動で調べる（管理者で動かす）
# PwrTest /cs（仮想の電源ボタン）で PC を眠らせて自動で起こす。人の手は要らない
# 使い方: auto-standby.ps1 -Out <フォルダ> -PwrTest <pwrtest.exe> [-SleepSec 180]
param(
  [Parameter(Mandatory=$true)][string]$Out,
  [Parameter(Mandatory=$true)][string]$PwrTest,
  [int]$SleepSec = 180
)
$ErrorActionPreference = 'Continue'
New-Item -ItemType Directory -Force -Path $Out | Out-Null
$res = Join-Path $Out 'results.txt'
function Log($m) { "$(Get-Date -Format 'HH:mm:ss') $m" | Out-File $res -Append -Encoding UTF8 }

$nic  = Get-NetAdapter | Where-Object { $_.InterfaceDescription -like 'ASIX*' } | Select-Object -First 1
$wifi = Get-NetAdapter | Where-Object { $_.InterfaceDescription -like '*Wi-Fi*' } | Select-Object -First 1
$hw   = 'USB\VID_0B95&PID_1790&REV_0200'
function GetInf { (Get-CimInstance Win32_PnPSignedDriver -Filter "DeviceClass='NET'" | Where-Object { $_.DeviceID -like 'USB\VID_0B95&PID_1790*' } | Select-Object -First 1).InfName }
$extra = 'ms_l2bridge','ms_l1vhlwf','ms_lldp','ms_rspndr','ms_lltdio'

# 元の値を控える
$orig = [ordered]@{
  connAC   = ((powercfg /qh SCHEME_CURRENT SUB_NONE CONNECTIVITYINSTANDBY | Select-String '現在の AC') -replace '.*: ','').Trim()
  bindings = (Get-NetAdapterBinding -Name $nic.Name | Where-Object Enabled | ForEach-Object ComponentID) -join ','
  driver   = (GetInf)
  wifi     = $wifi.Status
}
$orig.GetEnumerator() | ForEach-Object { "$($_.Key)=$($_.Value)" } | Out-File (Join-Path $Out 'original.txt') -Encoding UTF8
Log "start nic=$($nic.Name) orig: $(($orig.GetEnumerator() | ForEach-Object { "$($_.Key)=$($_.Value)" }) -join ' ; ')"

Add-Type -TypeDefinition @'
using System; using System.Runtime.InteropServices;
public static class Drv { [DllImport("newdev.dll",SetLastError=true,CharSet=CharSet.Unicode)] public static extern bool UpdateDriverForPlugAndPlayDevices(IntPtr h,string hw,string inf,int fl,out bool rb); }
'@
function SetDriver($inf) { $rb=$false; $ok=[Drv]::UpdateDriverForPlugAndPlayDevices([IntPtr]::Zero,$hw,"C:\Windows\INF\$inf",1,[ref]$rb); Log "driver -> $inf ok=$ok"; Start-Sleep 15 }
function WaitNet { for($i=0;$i -lt 30;$i++){ if(Test-Connection 100.64.1.1 -Count 1 -Quiet){ return $true }; Start-Sleep 2 }; Log 'net NOT back'; return $false }

function RunVar($name) {
  $etl = Join-Path $Out "$name.etl"; $csv = Join-Path $Out "$name.csv"
  logman stop cr-auto -ets *> $null
  logman start cr-auto -p Microsoft-Windows-NDIS 0xFFFFFFFFFFFFFFFF 5 -o $etl -mode Circular -max 2048 -ets *> $null
  Start-Sleep 10
  $t0 = Get-Date
  & $PwrTest /cs /c:1 /d:5 /p:$SleepSec /lf:(Join-Path $Out "$name-pwr") *> (Join-Path $Out "$name-pwr.txt")
  $t1 = Get-Date
  Start-Sleep 5
  logman stop cr-auto -ets *> $null
  tracerpt $etl -o $csv -of CSV -y *> $null
  # ASIX の休み（Dx）に入っていた長さを数える
  $cycles=0; $dxAt=$null; $dwell=New-Object System.Collections.Generic.List[double]
  foreach ($l in [IO.File]::ReadLines($csv)) {
    if ($l -notmatch 'ASIX') { continue }
    $c = $l.Split(',',20); if ($c.Count -lt 20) { continue }
    $ft=0L; if(-not [long]::TryParse($c[16].Trim(),[ref]$ft)){ continue }
    $ts=[DateTime]::FromFileTime($ft)
    if ($l -match 'Dx_Complete') { $dxAt=$ts; $cycles++ }
    elseif ($l -match 'D0_NicActive' -and $dxAt) { $dwell.Add(($ts-$dxAt).TotalSeconds); $dxAt=$null }
  }
  if ($dxAt) { $dwell.Add(($t1-$dxAt).TotalSeconds) }
  $max = if($dwell.Count){ ($dwell | Measure-Object -Maximum).Maximum } else { 0 }
  $sum = if($dwell.Count){ ($dwell | Measure-Object -Sum).Sum } else { 0 }
  $ev = Get-WinEvent -FilterHashtable @{LogName='System';ProviderName='Microsoft-Windows-Kernel-Power';Id=506,507,172;StartTime=$t0} -ErrorAction SilentlyContinue | Sort-Object TimeCreated | ForEach-Object { '{0:HH:mm:ss}/{1}' -f $_.TimeCreated,$_.Id }
  Log ("RESULT {0}: 眠った {1:N0}秒 / LAN が休みに入った回数 {2} / 休みの長さ 最長 {3:N1}秒・合計 {4:N1}秒 / 電源 {5}" -f $name, ($t1-$t0).TotalSeconds, $cycles, $max, $sum, ($ev -join ' '))
  Remove-Item $etl,$csv -Force -ErrorAction SilentlyContinue
  Start-Sleep 20
}

try {
  RunVar 'v1-今の設定'
  powercfg /setacvalueindex SCHEME_CURRENT SUB_NONE CONNECTIVITYINSTANDBY 0; powercfg /setactive SCHEME_CURRENT
  RunVar 'v2-ネット接続を切る'
  Disable-NetAdapterBinding -Name $nic.Name -ComponentID $extra -ErrorAction SilentlyContinue; WaitNet | Out-Null
  RunVar 'v3-余分な部品を外す'
  Disable-NetAdapterBinding -Name $nic.Name -ComponentID ms_tcpip6 -ErrorAction SilentlyContinue; WaitNet | Out-Null
  RunVar 'v4-IPv6も外す'
  SetDriver 'oem134.inf'; WaitNet | Out-Null
  RunVar 'v5-ドライバー4.20'
  if ($wifi) { Disable-NetAdapter -Name $wifi.Name -Confirm:$false; Start-Sleep 5 }
  RunVar 'v6-WiFiも止める'
}
finally {
  Log 'restore'
  if ($wifi -and $orig.wifi -ne 'Disabled') { Enable-NetAdapter -Name $wifi.Name -Confirm:$false }
  $drvNow = (GetInf)
  if ($drvNow -ne $orig.driver) { SetDriver $orig.driver }
  foreach ($b in ($orig.bindings -split ',')) { Enable-NetAdapterBinding -Name $nic.Name -ComponentID $b -ErrorAction SilentlyContinue }
  $ac = [Convert]::ToInt32($orig.connAC,16); powercfg /setacvalueindex SCHEME_CURRENT SUB_NONE CONNECTIVITYINSTANDBY $ac; powercfg /setactive SCHEME_CURRENT
  WaitNet | Out-Null
  $after = [ordered]@{
    connAC   = ((powercfg /qh SCHEME_CURRENT SUB_NONE CONNECTIVITYINSTANDBY | Select-String '現在の AC') -replace '.*: ','').Trim()
    bindings = (Get-NetAdapterBinding -Name $nic.Name | Where-Object Enabled | ForEach-Object ComponentID) -join ','
    driver   = (GetInf)
    wifi     = (Get-NetAdapter -Name $wifi.Name).Status
  }
  Log "restored: $(($after.GetEnumerator() | ForEach-Object { "$($_.Key)=$($_.Value)" }) -join ' ; ')"
  Log 'DONE'
}
