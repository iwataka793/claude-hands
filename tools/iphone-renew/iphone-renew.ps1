# iphone-renew.ps1：iPhone の LiveContainer・WebDriverAgent の期限を見て、残りが少なければ延ばし、結果を iPhone に通知する。
# 決まり：成功は「iPhone の中の期限を読み直して、本当に延びていた」ときだけ（判定は iphone-renew.exe）。黙って止まらない。
#   ふつう（タスク スケジューラから 3 時間ごと）：残り 4 日を切っていたら延ばす
#   -Force       残りに関係なく今すぐ延ばす
#   -LeftDays 8  何日を切ったら延ばすか（既定 4。8 にすると、いつもの判断の道をそのまま通って必ず延ばすので、自動の試しに使う）
#   -TestFail    わざと失敗させて、失敗の通知を確かめる（Apple のログインまで行かない）
# 通知の話題の名前は topic.txt だけに置く（repo・記録・画面に出さない）。
param([switch]$Force, [switch]$TestFail, [double]$LeftDays = 4)
$ErrorActionPreference = 'Stop'
$dir = $PSScriptRoot
$exe = Join-Path $dir 'iphone-renew.exe'
$log = Join-Path $dir 'renew.log'
$stateFile = Join-Path $dir 'state.json'
$retryHours = 12     # 失敗したあと、次に Apple へログインするまでの間（くり返してロックされないように）
[Net.ServicePointManager]::SecurityProtocol = 'Tls12'

function Log($s) { Add-Content -LiteralPath $log -Value ("{0:yyyy-MM-dd HH:mm:ss} {1}" -f (Get-Date), $s) -Encoding UTF8 }
function Jst([double]$u) { ([DateTimeOffset]::FromUnixTimeSeconds([long]$u)).ToOffset([TimeSpan]::FromHours(9)) }
function When([double]$u) { (Jst $u).ToString('M/d H:mm') }
function Left([double]$u) {
  $h = ($u - [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()) / 3600
  if ($h -le 0) { return '期限切れ' }
  if ($h -lt 24) { return "残り $([Math]::Floor($h)) 時間" }
  "残り $([Math]::Floor($h / 24)) 日"
}
function Notify($title, $msg, $prio) {
  $topic = ([IO.File]::ReadAllText((Join-Path $dir 'topic.txt'))).Trim()
  $b = [Text.Encoding]::UTF8.GetBytes((@{ topic = $topic; title = $title; message = $msg; priority = $prio } | ConvertTo-Json -Compress))
  for ($i = 1; $i -le 3; $i++) {
    try { Invoke-RestMethod 'https://ntfy.sh/' -Method Post -Body $b -ContentType 'application/json; charset=utf-8' -TimeoutSec 20 | Out-Null; Log "通知した：$title / $msg"; return }
    catch { Log "通知を送れない（$i 回目）"; Start-Sleep 10 }
  }
}
function RunExe([string[]]$a) {
  $old = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
  [Console]::OutputEncoding = [Text.Encoding]::UTF8
  $o = @(& $exe @a 2>$null | ForEach-Object { "$_" }); $c = $LASTEXITCODE
  $ErrorActionPreference = $old
  $r = @{ code = $c; before = @{}; after = @{}; why = '' }
  foreach ($l in $o) {
    if ($l -match '^(BEFORE|AFTER) (\S+) (\d+)$') { $r[$Matches[1].ToLower()][$Matches[2]] = [double]$Matches[3] }
    if ($l -match '^RESULT=FAIL code=\d+ (.*)$') { $r.why = $Matches[1] }
  }
  if ($c -ne 0 -and -not $r.why) { $r.why = "プログラムが途中で止まった（コード $c）" }
  Log ("{0} → コード {1} {2}" -f ($a -join ' '), $c, (($o | Where-Object { $_ -match '^(BEFORE|AFTER|APPID|STEP|RESULT)' }) -join ' | '))
  $r
}
# 通知に出す理由（ふつうの言葉）。くわしい文は renew.log に残す
function Plain($r) {
  $no = if ($r.why -match '-\d{5}') { "（番号 $($Matches[0])）" } else { '' }
  switch ($r.code) {
    3  { 'iloader に保存したログインを読めませんでした' }
    4  { 'Apple が確認コードを求めています。PC の iloader で Sign in をやり直してください' }
    { $_ -in 5, 6, 7 } { if ($r.why -match 'anisette') { '認証サーバーにつながりませんでした' } else { "Apple にログインできませんでした$no" } }
    8  { "Apple から新しい期限の証明書を取れませんでした$no" }
    9  { 'iPhone が見つかりませんでした' }
    10 { 'iPhone に新しい期限の証明書を入れられませんでした' }
    11 { 'アプリの登録が無くなっています。iloader で入れ直しが要ります' }
    12 { '新しい証明書が今のアプリと合わないので、入れずに止めました' }
    13 { '入れましたが、期限が延びていませんでした' }
    14 { 'Apple 側のアプリの登録の期限を延ばせませんでした' }
    default { "プログラムが途中で止まりました（コード $($r.code)）" }
  }
}
function MinOf($h) { if ($h.Count) { ($h.Values | Measure-Object -Minimum).Minimum } else { 0 } }

$mutex = New-Object Threading.Mutex($false, 'Local\iphone-renew')
if (-not $mutex.WaitOne(0)) { Log '前の回がまだ動いているので、何もしない'; exit 0 }
try {
  $st = @{ expires = 0; lastFail = 0; lastMiss = 0 }
  if (Test-Path -LiteralPath $stateFile) { (Get-Content -LiteralPath $stateFile -Raw -Encoding UTF8 | ConvertFrom-Json).PSObject.Properties | ForEach-Object { $st[$_.Name] = [double]$_.Value } }
  function Save { [IO.File]::WriteAllText($stateFile, ($st | ConvertTo-Json -Compress), (New-Object Text.UTF8Encoding $false)) }
  $now = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()

  $s = RunExe @('status')
  if ($s.code -ne 0) {
    # iPhone が見えない。最後に読んだ期限が近いときだけ知らせる（12 時間に 1 回まで）
    if ($Force -or $TestFail -or (($st.expires - $now) -lt $leftDays * 86400 -and ($now - $st.lastMiss) -gt 12 * 3600)) {
      Notify 'iPhone の更新：まだできていません' "$(Plain $s)。$(if($st.expires){"期限は $(When $st.expires)（$(Left $st.expires)）。"})iPhone が家の Wi-Fi にあれば、次の回でやり直します" 4
      $st.lastMiss = $now; Save
    }
    exit 1
  }
  $lost = $s.before.Count -lt 2
  $st.expires = MinOf $s.before; Save
  if (-not ($Force -or $TestFail) -and -not $lost -and ($st.expires - $now) -ge $leftDays * 86400) { exit 0 }
  if (-not ($Force -or $TestFail) -and ($now - $st.lastFail) -lt $retryHours * 3600) { exit 1 }

  $a = @('renew'); if ($TestFail) { $a += '--wrong-anisette' }
  $r = RunExe $a
  if ($r.code -eq 0) {
    $st.expires = MinOf $r.after; $st.lastFail = 0; Save
    Notify 'iPhone の更新：できました' "次の期限は $(When $st.expires)（$(Left $st.expires)）。iPhone の中を読み直して確かめました" 3
    exit 0
  }
  if (-not $TestFail) { $st.lastFail = $now; Save }
  Notify "iPhone の更新：失敗$(if($TestFail){'（試し）'})" "$(Plain $r)。今の期限は $(When $st.expires)（$(Left $st.expires)）" 4
  exit 1
} catch {
  Log "台本のエラー：$($_.Exception.Message)"
  Notify 'iPhone の更新：失敗' "台本が途中で止まりました：$($_.Exception.Message)" 4
  exit 1
} finally { $mutex.ReleaseMutex() }
