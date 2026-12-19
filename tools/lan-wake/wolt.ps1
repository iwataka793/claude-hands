param([string]$Out,[string]$PwrTest,[datetime]$At,[int]$SleepSec=600)
# 決めた時刻（-At）に PwrTest で眠らせ（SleepSec 秒で自動で起きる）、その間にスマホから送る合図で起きるかを見る。
# スタンバイ中のネット接続を切る（AC=0）。マウス・キーボードで勝手に起きないよう、試しの間だけ起こす働きを外す（12-18 にマウスで起きた）。
# 終わったら全部戻す。管理者で動かす（ALLOW のあと -Verb RunAs）。
New-Item -ItemType Directory -Force -Path $Out | Out-Null
$res="$Out\results.txt"
function Log($m){ "$(Get-Date -Format 'HH:mm:ss') $m" | Out-File $res -Append -Encoding UTF8 }
$hid=@()
powercfg /setacvalueindex SCHEME_CURRENT SUB_NONE CONNECTIVITYINSTANDBY 0; powercfg /setactive SCHEME_CURRENT
Log ("driver " + (Get-NetAdapter | Where-Object { $_.InterfaceDescription -like 'ASIX*' }).DriverVersion)
Log ("wake_armed before: " + ((powercfg /devicequery wake_armed) -join ' / '))
Log ("wake_programmable: " + ((powercfg /devicequery wake_programmable) -join ' / '))
$nicName=(Get-NetAdapter | Where-Object { $_.InterfaceDescription -like 'ASIX*' }).InterfaceDescription
$nicArmed=$false
try {
 # 有線 LAN を「起こせる機器」にする（入らなければ、その答えを記録する）
 $o = powercfg /deviceenablewake "$nicName" 2>&1
 Log ("enable wake on NIC '" + $nicName + "': " + (($o | Out-String).Trim()) + " exit=" + $LASTEXITCODE)
 if($LASTEXITCODE -eq 0){ $nicArmed=$true }
 foreach($d in (powercfg /devicequery wake_armed)){ if($d -match 'マウス|キーボード|Mouse|Keyboard'){ powercfg /devicedisablewake "$d" | Out-Null; $hid+=$d } }
 Log ("wake disabled for: " + ($hid -join ' / '))
 Log ("wake_armed during: " + ((powercfg /devicequery wake_armed) -join ' / '))
 logman stop cr-wolt -ets *> $null
 logman start cr-wolt -p Microsoft-Windows-NDIS 0xFFFFFFFFFFFFFFFF 5 -o "$Out\t.etl" -max 4096 -bs 1024 -nb 128 512 -ets *> $null
 while((Get-Date) -lt $At.AddSeconds(-5)){ Start-Sleep 1 }
 $t0=Get-Date; Log 'sleep start'
 & $PwrTest /cs /c:1 /d:5 /p:$SleepSec /lf:"$Out\pwr" *> "$Out\pwr.txt"
 $t1=Get-Date; Log ('pwrtest returned (slept {0:N0} s)' -f ($t1-$t0).TotalSeconds)
 Log ("lastwake: " + ((powercfg /lastwake) -join ' / '))
 Start-Sleep 5
 logman stop cr-wolt -ets *> $null
 Get-WinEvent -FilterHashtable @{LogName='System';ProviderName='Microsoft-Windows-Kernel-Power';Id=506,507,566,172;StartTime=$t0} -ErrorAction SilentlyContinue | Sort-Object TimeCreated | ForEach-Object { Log ('EV {0:HH:mm:ss} {1} {2}' -f $_.TimeCreated,$_.Id,(($_.Message -split "`r?`n" | Where-Object { $_.Trim() }) -join ' | ')) }
 tracerpt "$Out\t.etl" -o "$Out\t.csv" -of CSV -y *> $null
 foreach($l in [IO.File]::ReadLines("$Out\t.csv")){ if($l -match 'ASIX' -and $l -match 'Dx_|D0_|Wake|wake|PM_'){ $c=$l.Split(',',20); $ft=0L; if([long]::TryParse($c[16].Trim(),[ref]$ft)){ Log ('NIC ' + [DateTime]::FromFileTime($ft).ToString('HH:mm:ss.fff') + ' ' + (($c[19] -split '"')[3])) } } }
 Remove-Item "$Out\t.etl","$Out\t.csv" -Force -ErrorAction SilentlyContinue
} finally {
 if($nicArmed){ powercfg /devicedisablewake "$nicName" | Out-Null }
 foreach($d in $hid){ powercfg /deviceenablewake "$d" | Out-Null }
 powercfg /setacvalueindex SCHEME_CURRENT SUB_NONE CONNECTIVITYINSTANDBY 1; powercfg /setactive SCHEME_CURRENT
 Log ("wake_armed after: " + ((powercfg /devicequery wake_armed) -join ' / '))
 Log 'DONE (connectivity restored to 1, wake restored)'
}
