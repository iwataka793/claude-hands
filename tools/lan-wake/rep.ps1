param([string]$Out,[string]$PwrTest,[int]$N=3,[int]$SleepSec=180)
New-Item -ItemType Directory -Force -Path $Out | Out-Null
$res="$Out\results.txt"
function Log($m){ "$(Get-Date -Format 'HH:mm:ss') $m" | Out-File $res -Append -Encoding UTF8 }
$drv=(Get-NetAdapter | Where-Object { $_.InterfaceDescription -like 'ASIX*' }).DriverVersion
Log "driver $drv"
powercfg /setacvalueindex SCHEME_CURRENT SUB_NONE CONNECTIVITYINSTANDBY 0; powercfg /setactive SCHEME_CURRENT
try {
 for($i=1;$i -le $N;$i++){
  $etl="$Out\r$i.etl"; $csv="$Out\r$i.csv"
  logman stop cr-rep -ets *> $null
  logman start cr-rep -p Microsoft-Windows-NDIS 0xFFFFFFFFFFFFFFFF 5 -o $etl -max 4096 -bs 1024 -nb 128 512 -ets *> $null
  Start-Sleep 10
  $t0=Get-Date
  & $PwrTest /cs /c:1 /d:5 /p:$SleepSec /lf:"$Out\r$i-pwr" *> "$Out\r$i-pwr.txt"
  $t1=Get-Date
  Start-Sleep 5
  $q = (logman query cr-rep -ets) -join ' '
  logman stop cr-rep -ets *> $null
  tracerpt $etl -o $csv -of CSV -summary "$Out\r$i-sum.txt" -y *> $null
  $cyc=0; $dxAt=$null; $dw=New-Object System.Collections.Generic.List[double]; $sec=@{}; $first=$null; $last=$null
  foreach($l in [IO.File]::ReadLines($csv)){
   $c=$l.Split(',',20); if($c.Count -lt 20){continue}
   $ft=0L; if(-not [long]::TryParse($c[16].Trim(),[ref]$ft)){continue}
   if($ft -lt 130000000000000000){continue}
   $ts=[DateTime]::FromFileTime($ft); if(-not $first){$first=$ts}; $last=$ts
   $k=$ts.ToString('HH:mm:ss').Substring(0,7); $sec[$k]=[int]$sec[$k]+1
   if($l -notmatch 'ASIX'){continue}
   if($l -match 'Dx_Complete'){ $dxAt=$ts; $cyc++ } elseif($l -match 'D0_NicActive' -and $dxAt){ $dw.Add(($ts-$dxAt).TotalSeconds); $dxAt=$null }
  }
  if($dxAt){ $dw.Add(($t1-$dxAt).TotalSeconds) }
  $max= if($dw.Count){($dw|Measure-Object -Maximum).Maximum}else{0}
  $gaps = ($sec.Keys | Measure-Object).Count
  $lost = ''
  $sumtxt = Get-Content "$Out\r$i-sum.txt" -ErrorAction SilentlyContinue | Select-String -Pattern 'Lost|失われ' | ForEach-Object { $_.Line.Trim() }
  $ev = Get-WinEvent -FilterHashtable @{LogName='System';ProviderName='Microsoft-Windows-Kernel-Power';Id=506,507,172;StartTime=$t0} -ErrorAction SilentlyContinue | Sort-Object TimeCreated | ForEach-Object { '{0:HH:mm:ss}/{1}' -f $_.TimeCreated,$_.Id }
  Log ("RESULT r{0}: 眠った{1:N0}秒 / Dx {2}回 / 最長の休み {3:N1}秒 / 記録 {4:HH:mm:ss}-{5:HH:mm:ss}・記録のある10秒区切り {6} / lost: {7} / 電源 {8}" -f $i,($t1-$t0).TotalSeconds,$cyc,$max,$first,$last,$gaps,($sumtxt -join ' '),($ev -join ' '))
  Remove-Item $etl,$csv -Force -ErrorAction SilentlyContinue
  Start-Sleep 20
 }
} finally {
 powercfg /setacvalueindex SCHEME_CURRENT SUB_NONE CONNECTIVITYINSTANDBY 1; powercfg /setactive SCHEME_CURRENT
 Log 'DONE (connectivity restored to 1)'
}
