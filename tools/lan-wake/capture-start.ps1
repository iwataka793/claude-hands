# 寝ている間の記録を「取れるもの全部」始める（管理者で動かす）
# 使い方: powershell -ExecutionPolicy Bypass -File capture-start.ps1 -Out <フォルダ> -PeerIp <合図を送る iPhone の IP>
# 止めるのは capture-stop.ps1。前後の丸写しは snapshot.ps1
param(
  [Parameter(Mandatory=$true)][string]$Out,
  [string]$PeerIp = ''
)
$ErrorActionPreference = 'Continue'
New-Item -ItemType Directory -Force -Path $Out | Out-Null
$log = Join-Path $Out 'capture-start.log'
"start $(Get-Date -Format o)" | Out-File $log -Encoding UTF8

# 1) 電源・USB・LAN・PnP・ACPI ほか（ETW のセッション 1 本に全部）
$providers = @(
  'Microsoft-Windows-Kernel-Power',
  'Microsoft-Windows-Kernel-Pep',
  'Microsoft-Windows-Kernel-Processor-Power',
  'Microsoft-Windows-Kernel-PnP',
  'Microsoft-Windows-Kernel-Acpi',
  'Microsoft-Windows-Kernel-General',
  'Microsoft-Windows-Kernel-Boot',
  'Microsoft-Windows-UserModePowerService',
  'Microsoft-Windows-Power-Troubleshooter',
  'Microsoft-Windows-USB-USBXHCI',
  'Microsoft-Windows-USB-USBHUB3',
  'Microsoft-Windows-USB-UCX',
  'Microsoft-Windows-NDIS',
  'Microsoft-Windows-TCPIP',
  'Microsoft-Windows-NCSI',
  'Microsoft-Windows-WLAN-AutoConfig',
  'Microsoft-Windows-Dhcp-Client',
  'Microsoft-Windows-Winlogon',
  'Microsoft-Windows-Dwm-Core'
)
$pf = Join-Path $Out 'providers.txt'
$providers | ForEach-Object { "$_ 0xFFFFFFFFFFFFFFFF 0xff" } | Out-File $pf -Encoding ASCII
logman stop cr-wake -ets *> $null
logman start cr-wake -pf $pf -o (Join-Path $Out 'wide.etl') -mode Circular -max 2048 -bs 1024 -nb 64 256 -ets *>> $log

# 2) Windows の電源の記録一式（WPR の Power。カーネル側の部品の省電力・割り込み・タイマー）
wpr -cancel *> $null
wpr -start Power -filemode *>> $log

# 3) 届いた通信（合図を送る相手の IP だけ。無ければ UDP 7・9 だけ）
netsh trace stop *> $null
if ($PeerIp) {
  netsh trace start capture=yes IPv4.Address=$PeerIp tracefile=(Join-Path $Out 'packets.etl') maxsize=512 overwrite=yes report=disabled *>> $log
} else {
  netsh trace start capture=yes Protocol=17 tracefile=(Join-Path $Out 'packets.etl') maxsize=512 overwrite=yes report=disabled *>> $log
}

"ready $(Get-Date -Format o)" | Out-File $log -Append -Encoding UTF8
