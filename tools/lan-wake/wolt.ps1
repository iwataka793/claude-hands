param([string]$Out,[string]$PwrTest,[datetime]$At,[int]$SleepSec=600)
New-Item -ItemType Directory -Force -Path $Out | Out-Null
$res="$Out\results.txt"
function Log($m){ "$(Get-Date -Format 'HH:mm:ss') $m" | Out-File $res -Append -Encoding UTF8 }
powercfg /setacvalueindex SCHEME_CURRENT SUB_NONE CONNECTIVITYINSTANDBY 0; powercfg /setactive SCHEME_CURRENT
Log ("driver " + (Get-NetAdapter | Where-Object { $_.InterfaceDescription -like 'ASIX*' }).DriverVersion)
try {
 logman stop cr-wolt -ets *> $null
 logman start cr-wolt -p Microsoft-Windows-NDIS 0xFFFFFFFFFFFFFFFF 5 -o "$Out\t.etl" -max 4096 -bs 1024 -nb 128 512 -ets *> $null
 while((Get-Date) -lt $At.AddSeconds(-5)){ Start-Sleep 1 }
 $t0=Get-Date; Log 'sleep start'
 & $PwrTest /cs /c:1 /d:5 /p:$SleepSec /lf:"$Out\pwr" *> "$Out\pwr.txt"
 $t1=Get-Date; Log 'pwrtest returned'
 Start-Sleep 5
 logman stop cr-wolt -ets *> $null
 Get-WinEvent -FilterHashtable @{LogName='System';ProviderName='Microsoft-Windows-Kernel-Power';Id=506,507,566,172;StartTime=$t0} -ErrorAction SilentlyContinue | Sort-Object TimeCreated | ForEach-Object { Log ('EV {0:HH:mm:ss} {1} {2}' -f $_.TimeCreated,$_.Id,(($_.Message -split "`r?`n" | Where-Object { $_.Trim() } | Select-Object -First 2) -join ' | ')) }
 tracerpt "$Out\t.etl" -o "$Out\t.csv" -of CSV -y *> $null
 foreach($l in [IO.File]::ReadLines("$Out\t.csv")){ if($l -match 'ASIX' -and $l -match 'Dx_|D0_|Wake|wake'){ $c=$l.Split(',',20); $ft=0L; if([long]::TryParse($c[16].Trim(),[ref]$ft)){ Log ('NIC ' + [DateTime]::FromFileTime($ft).ToString('HH:mm:ss.fff') + ' ' + (($c[19] -split '"')[3])) } } }
 Remove-Item "$Out\t.etl","$Out\t.csv" -Force -ErrorAction SilentlyContinue
} finally {
 powercfg /setacvalueindex SCHEME_CURRENT SUB_NONE CONNECTIVITYINSTANDBY 1; powercfg /setactive SCHEME_CURRENT
 Log 'DONE (connectivity restored to 1)'
}
