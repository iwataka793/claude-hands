# capture-start.ps1 で始めた記録を全部止めて、表（CSV）にする（管理者で動かす）
param([Parameter(Mandatory=$true)][string]$Out)
$ErrorActionPreference = 'Continue'
$log = Join-Path $Out 'capture-stop.log'
"stop $(Get-Date -Format o)" | Out-File $log -Encoding UTF8
logman stop cr-wake -ets *>> $log
wpr -stop (Join-Path $Out 'power.etl') *>> $log
netsh trace stop *>> $log
# 表にする（時間がかかるので順に。終わると done が書かれる）
foreach ($n in 'wide','packets') {
  $e = Join-Path $Out "$n.etl"
  if (Test-Path $e) { tracerpt $e -o (Join-Path $Out "$n.csv") -of CSV -y *>> $log }
}
"done $(Get-Date -Format o)" | Out-File $log -Append -Encoding UTF8
