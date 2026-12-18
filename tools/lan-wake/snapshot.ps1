# 試しの前とあとに、電源・機器・LAN の設定を丸ごと写す（管理者で動かす）
# 使い方: snapshot.ps1 -Out <フォルダ> -Tag before|after [-Since '2026-12-18 20:00']
# Tag が after で Since があれば、その時刻からの Windows の記録を全部の記録帳から書き出す
param(
  [Parameter(Mandatory=$true)][string]$Out,
  [Parameter(Mandatory=$true)][string]$Tag,
  [string]$Since = ''
)
$ErrorActionPreference = 'Continue'
$d = Join-Path $Out "snap-$Tag"
New-Item -ItemType Directory -Force -Path $d | Out-Null
function Save($name, [scriptblock]$sb) { try { & $sb *>&1 | Out-String -Width 400 | Out-File (Join-Path $d "$name.txt") -Encoding UTF8 } catch { "ERR $_" | Out-File (Join-Path $d "$name.txt") -Encoding UTF8 } }

Save 'time'            { Get-Date -Format o }
Save 'powercfg-qh'     { powercfg /qh }
Save 'powercfg-a'      { powercfg /a }
Save 'wake-armed'      { powercfg /devicequery wake_armed }
Save 'wake-prog'       { powercfg /devicequery wake_programmable }
Save 'wake-from-any'   { powercfg /devicequery wake_from_any }
Save 'lastwake'        { powercfg /lastwake }
Save 'waketimers'      { powercfg /waketimers }
Save 'requests'        { powercfg /requests }
Save 'battery'         { Get-CimInstance Win32_Battery | Format-List * }
Save 'netadapter'      { Get-NetAdapter -IncludeHidden | Format-List * }
Save 'netadv'          { Get-NetAdapterAdvancedProperty -AllProperties -IncludeHidden | Format-Table -AutoSize Name,DisplayName,DisplayValue,RegistryKeyword,RegistryValue }
Save 'netpm'           { Get-NetAdapterPowerManagement | Format-List * }
Save 'wmi-ndis-pm'     { foreach ($c in 'MSNdis_PMCapabilities','MSNdis_PMAdminConfig') { Get-CimInstance -Namespace root\wmi -ClassName $c | ForEach-Object { "--- $c $($_.InstanceName)"; $v = $_.CimInstanceProperties | Where-Object { $_.Name -like 'PM*Param' } | Select-Object -ExpandProperty Value; foreach ($q in $v.CimInstanceProperties) { if ($q.Value -is [Microsoft.Management.Infrastructure.CimInstance]) { '  ' + $q.Name + ': ' + (($q.Value.CimInstanceProperties | ForEach-Object { $_.Name + '=' + $_.Value }) -join ', ') } } } } }
Save 'wmi-wakeenable'  { Get-CimInstance -Namespace root\wmi -ClassName MSPower_DeviceWakeEnable | Format-Table -AutoSize InstanceName,Enable }
Save 'wmi-magiconly'   { Get-CimInstance -Namespace root\wmi -ClassName MSNdis_DeviceWakeOnMagicPacketOnly | Format-Table -AutoSize InstanceName,EnableWakeOnMagicPacketOnly }
Save 'pnp-usb'         { pnputil /enum-devices /connected /class USB /properties }
Save 'pnp-net'         { pnputil /enum-devices /connected /class Net /properties /drivers }
Save 'pnp-hid'         { pnputil /enum-devices /connected /class HIDClass /properties }
Save 'pnp-all'         { pnputil /enum-devices /connected }

if ($Tag -eq 'after') {
  # Windows の記録を全部の記録帳から（この時刻から）
  powercfg /sleepstudy /xml /output (Join-Path $d 'sleepstudy.xml') /duration 1 *> $null
  if ($Since) {
    $t = ([datetime]$Since).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ss.000Z')
    $ev = Join-Path $d 'evtx'
    New-Item -ItemType Directory -Force -Path $ev | Out-Null
    $logs = Get-WinEvent -ListLog * -ErrorAction SilentlyContinue | Where-Object { $_.RecordCount -gt 0 -and $_.LastWriteTime -ge [datetime]$Since }
    foreach ($l in $logs) {
      $f = Join-Path $ev (($l.LogName -replace '[\\/:*?"<>| ]','_') + '.evtx')
      wevtutil epl "$($l.LogName)" "$f" "/q:*[System[TimeCreated[@SystemTime>='$t']]]" 2>$null
    }
    $logs | Select-Object LogName,RecordCount,LastWriteTime | Format-Table -AutoSize | Out-String -Width 300 | Out-File (Join-Path $d 'evtx-list.txt') -Encoding UTF8
  }
}
"snapshot $Tag done $(Get-Date -Format o)" | Out-File (Join-Path $d 'done.txt') -Encoding UTF8
