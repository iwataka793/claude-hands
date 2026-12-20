# claude-hands：守りの場所を作る（pc-setup.bat から管理者で 1 回。UAC はカオル）
#   %ProgramData%\claude-hands\holding  取り置き。カオルの普通の権限（＝常駐役・Claude）は「入れる」だけ。消す・書き換える・取り出すはできない
#   %ProgramData%\claude-hands\status   毎日の点検の結果（読むだけ）
#   %ProgramData%\claude-hands\bin      毎日の点検の台本（読むだけ）
#   %ProgramData%\claude-hands\git      作業の前後の Git の記録（常駐役が書く）
#   %ProgramData%\claude-hands\keys     頼みの署名の合言葉（request.key）・スマホの鍵（phone.pub。登録はスイッチの窓から UAC）。管理者だけが作れる・カオルの権限では読むだけ
#   予定のタスク \claude-hands\RestorePoint（SYSTEM・毎日 12:00）：復元ポイント・30 日たった取り置きを消す・結果を status に書く
#   予定のタスク \claude-hands\NetWifi・NetLan（SYSTEM）：Claude モードの回線の切り替え（hands-net-setup.ps1）
param([Parameter(Mandatory)][string]$User)
$ErrorActionPreference = 'Stop'
$log = Join-Path $env:TEMP 'claude-hands-protect.txt'
Start-Transcript -Path $log -Force | Out-Null
try {
  $H = Join-Path $env:ProgramData 'claude-hands'
  foreach ($d in $H, "$H\holding", "$H\status", "$H\bin", "$H\git", "$H\keys") { New-Item -ItemType Directory -Force -Path $d | Out-Null }
  $sys = New-Object System.Security.Principal.SecurityIdentifier('S-1-5-18')
  $adm = New-Object System.Security.Principal.SecurityIdentifier('S-1-5-32-544')
  $own = New-Object System.Security.Principal.SecurityIdentifier('S-1-3-4')   # OWNER RIGHTS：作った人（持ち主）に自動で付く権限（権限の書き換え）を消す
  $usr = (New-Object System.Security.Principal.NTAccount($User)).Translate([System.Security.Principal.SecurityIdentifier])
  function Rule($id, $rights, $inh, $prop) { New-Object System.Security.AccessControl.FileSystemAccessRule($id, $rights, $inh, $prop, 'Allow') }
  function Protect($path, $userRules) {
    $acl = New-Object System.Security.AccessControl.DirectorySecurity
    $acl.SetAccessRuleProtection($true, $false)
    $acl.SetOwner($adm)
    $acl.AddAccessRule((Rule $sys 'FullControl' 'ContainerInherit,ObjectInherit' 'None'))
    $acl.AddAccessRule((Rule $adm 'FullControl' 'ContainerInherit,ObjectInherit' 'None'))
    foreach ($r in $userRules) { $acl.AddAccessRule($r) }
    Set-Acl -LiteralPath $path -AclObject $acl
  }
  $read = @((Rule $usr 'ReadAndExecute' 'ContainerInherit,ObjectInherit' 'None'))
  Protect $H $read
  Protect "$H\status" $read
  Protect "$H\bin" $read
  # 頼みの署名の合言葉：道具（PC・iPhone）が頼みに署名し、スイッチの窓が確かめる。無いときだけ作る（作り直すと古い頼みは通らない）
  Protect "$H\keys" $read
  $key = "$H\keys\request.key"
  if (-not (Test-Path -LiteralPath $key)) {
    $b = New-Object byte[] 32; [System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($b)
    [IO.File]::WriteAllText($key, (($b | ForEach-Object { $_.ToString('x2') }) -join ''))
  }
  # Git の記録（作業の前後）：常駐役が書くので、カオルの権限で書き換えられる。文字の守りで Claude の台本からは触らせない
  Protect "$H\git" @((Rule $usr 'Modify' 'ContainerInherit,ObjectInherit' 'None'))
  Protect "$H\holding" @(
    (Rule $usr 'ReadAndExecute, CreateFiles, CreateDirectories' 'ContainerInherit' 'None'),   # フォルダ：中に作れる
    (Rule $usr 'Read, WriteAttributes' 'ObjectInherit' 'InheritOnly'),                         # ファイル：読むだけ
    (Rule $own 'ReadAndExecute' 'ContainerInherit,ObjectInherit' 'None'))
  Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'hands-daily.ps1') -Destination "$H\bin\hands-daily.ps1" -Force
  # 毎日の復元ポイントが「24 時間以内」で飛ばされないように
  New-ItemProperty -Path 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\SystemRestore' -Name SystemRestorePointCreationFrequency -PropertyType DWord -Value 0 -Force | Out-Null
  $act = New-ScheduledTaskAction -Execute 'powershell.exe' -Argument "-NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File `"$H\bin\hands-daily.ps1`""
  $trg = New-ScheduledTaskTrigger -Daily -At 12:00
  $set = New-ScheduledTaskSettingsSet -StartWhenAvailable -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Minutes 30)
  $pri = New-ScheduledTaskPrincipal -UserId 'SYSTEM' -LogonType ServiceAccount -RunLevel Highest
  Register-ScheduledTask -TaskPath '\claude-hands\' -TaskName 'RestorePoint' -Action $act -Trigger $trg -Settings $set -Principal $pri -Description 'claude-hands：毎日 1 回、復元ポイント・30 日たった取り置きを消す・結果を status\daily.txt に' -Force | Out-Null
  Start-ScheduledTask -TaskPath '\claude-hands\' -TaskName 'RestorePoint'
  "OK 守りの場所：$H"

  # スマホ（HandsKey）の ALLOW（2026-12-13。docs/REMOTE-DESIGN.md の 4）：予定のタスク \claude-hands\PhoneAllow（SYSTEM）。
  #   スイッチの窓（カオルの権限）が起こすと、bin の hands-phone-allow.exe が devkit\requests\phone-allow.json を読み、
  #   keys\phone.pub（登録したスマホの鍵）で署名を自分で確かめてから allow.txt を書く。窓の側からは中身を変えられない（bin・keys は読むだけ）
  $sw = Join-Path $PSScriptRoot 'claude-hands-switch.exe'
  if (Test-Path -LiteralPath $sw) {
    Copy-Item -LiteralPath $sw -Destination "$H\bin\hands-phone-allow.exe" -Force
    $uhome = (Get-ItemProperty "HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList\$($usr.Value)").ProfileImagePath
    $req = Join-Path $uhome 'devkit\requests\phone-allow.json'
    $pa = New-ScheduledTaskAction -Execute "$H\bin\hands-phone-allow.exe" -Argument "/phone-allow `"$req`""
    $ps = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Minutes 1) -MultipleInstances IgnoreNew
    $pp = New-ScheduledTaskPrincipal -UserId 'SYSTEM' -LogonType ServiceAccount -RunLevel Highest
    Register-ScheduledTask -TaskPath '\claude-hands\' -TaskName 'PhoneAllow' -Action $pa -Settings $ps -Principal $pp -Description 'claude-hands：スマホの署名を確かめて ALLOW を書く（スイッチの窓が起こす）' -Force | Out-Null
    # カオルの権限でも「起こす」だけはできるようにする（読む・動かす。中身は変えられない）
    $svc = New-Object -ComObject Schedule.Service; $svc.Connect()
    $t = $svc.GetFolder('\claude-hands').GetTask('PhoneAllow')
    $t.SetSecurityDescriptor("D:(A;;FA;;;SY)(A;;FA;;;BA)(A;;GRGX;;;$($usr.Value))", 0)
    "OK スマホの ALLOW の仕事（\claude-hands\PhoneAllow）"
  } else {
    "注意 claude-hands-switch.exe が無いので、スマホの ALLOW の仕事は入れなかった"
  }

  # Claude モードの回線（2026-12-20）：\claude-hands\NetWifi・NetLan（SYSTEM）。claude-mode.ps1 が起こす
  & (Join-Path $PSScriptRoot 'hands-net-setup.ps1') -User $User

  # 箱（Sandboxie-Plus。2026-11-28）：Claude 用の箱 ClaudeBox を決まりどおりにする。
  #   設定を書くのは Sandboxie のサービスだけで、「設定のパスワード」（EditPassword。カオルが SandMan で入れる・iCloud パスワードの「Sandboxie 設定（PC）」）が
  #   あると、管理者でもパスワードなしでは書けない（EditAdminOnly は、カオルのような管理者のアカウントだと UAC の前でも管理者扱いで効かなかった）。
  #   SbieIni は断られても何も言わずに 0 を返すので、書いたら読み直して確かめる。決まりどおりなら書かない（パスワードも聞かない）
  $ini = Join-Path $env:ProgramFiles 'Sandboxie-Plus\SbieIni.exe'
  $start = Join-Path $env:ProgramFiles 'Sandboxie-Plus\Start.exe'
  if (Test-Path -LiteralPath $ini) {
    $uh = (Get-ItemProperty "HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList\$($usr.Value)").ProfileImagePath
    $la = Join-Path $uh 'AppData\Local'
    $box = 'ClaudeBox'
    $set = [ordered]@{
      Enabled = 'y'; ConfigLevel = '10'; BorderColor = '#00FFFF,ttl'
      BlockNetworkFiles = 'y'   # 箱の外のファイル共有（ネットワーク）を使わせない
      DropAdminRights = 'y'     # 箱の中は管理者の権限なし
    }
    $tpl = @('AutoRecoverIgnore', 'LingerPrograms', 'BlockPorts', 'qWave', 'FileCopy', 'SkipHook', 'OpenBluetooth')
    # 見せない場所：守りの場所・道具の置き場所・鍵・資格情報・開発のトークン・ブラウザのデータ・OneDrive（box-closed.ps1）
    # ネット（次の段 1）：直接は全部止め、127.0.0.1 の中継（常駐役・許可したサイトだけ）にだけつなげる。Windows の中核（WFP）で強制する
    $net = @('*,Block', '*,Allow;Address=127.0.0.1;Port=60230')
    . (Join-Path $PSScriptRoot 'box-closed.ps1')   # 見せない場所の一覧（box-check.ps1 と同じ）
    $closed = @(ClaudeBoxClosed $uh $H | ForEach-Object { $_[1] })
    function Q($sec, $key) { @(& $ini query $sec $key) }
    function BoxDiff {
      $d = @()
      if (((Q GlobalSettings EditAdminOnly) -join '') -ne 'y') { $d += 'EditAdminOnly' }
      foreach ($k in $set.Keys) { if (((Q $box $k) -join '') -ne $set[$k]) { $d += $k } }
      # Template は並びを見ない。決まりのものが全部あること。ほかに足されたもの（Sandboxie が足したなど）は名前を出し、
      # 中身を開く（Open… で始まるもの）か読む・止めるを外すもの（Disable…・…Access）だけ違いに数える（2026-11-29：一覧が 1 文字でも違うと NG になり、
      # 正しいパスワードでも「パスワードが違うかもしれない」と出ていた）
      $now = @(Q $box Template)
      $miss = @($tpl | Where-Object { $now -notcontains $_ })
      $extra = @($now | Where-Object { $_ -and ($tpl -notcontains $_) })
      $risky = @($extra | Where-Object { $_ -match '^(Open|Disable)|Access' })
      if ($miss.Count -or $risky.Count) { $d += "Template（足りない：$($miss -join '・')／開く種類の足し：$($risky -join '・')）" }
      $script:tplExtra = @($extra | Where-Object { $risky -notcontains $_ })
      if (((Q $box ClosedFilePath) -join '|') -ne ($closed -join '|')) { $d += 'ClosedFilePath' }
      if (((Q $box NetworkAccess) -join '|') -ne ($net -join '|')) { $d += 'NetworkAccess' }
      if (((Q GlobalSettings NetworkEnableWFP) -join '') -ne 'y') { $d += 'NetworkEnableWFP' }
      if ((Q ClaudeTry Enabled).Count) { $d += 'ClaudeTry が残っている' }
      $d
    }
    function W([string[]]$a) { if ($script:pw) { & $ini $a[0] "/passwd:$script:pw" @($a[1..($a.Count - 1)]) | Out-Null } else { & $ini @a | Out-Null } }
    function ApplyBox {
      if ((Q ClaudeTry Enabled).Count) {
        Start-Process $start -ArgumentList '/box:ClaudeTry', 'delete_sandbox_silent' -Wait
        W set, ClaudeTry, '*'
      }
      W set, $box, '*'   # 作り直す（中身のファイルは残る）
      foreach ($k in $set.Keys) { W set, $box, $k, $set[$k] }
      foreach ($t in $tpl) { W append, $box, Template, $t }
      foreach ($c in $closed) { W append, $box, ClosedFilePath, $c }
      foreach ($r in $net) { W append, $box, NetworkAccess, $r }
      W set, GlobalSettings, NetworkEnableWFP, y
      W set, GlobalSettings, EditAdminOnly, y
    }
    $script:pw = $null; $script:asked = $false; $script:tplExtra = @()
    $diff = @(BoxDiff)
    if (-not $diff.Count) {
      "OK 箱：$box は決まりどおり（書かなかった）"
    } else {
      ApplyBox
      $diff2 = @(BoxDiff)
      if ($diff2.Count) {
        # 断られた：設定のパスワードがある。カオルに 1 回だけ聞く（画面に出さない）
        Write-Host "箱の設定を直します（違うところ：$($diff -join '、')）。"
        $script:asked = $true
        $sec = Read-Host -AsSecureString 'Sandboxie の設定のパスワードを貼って Enter（iCloud パスワードの「Sandboxie 設定（PC）」）'
        $script:pw = [Runtime.InteropServices.Marshal]::PtrToStringUni([Runtime.InteropServices.Marshal]::SecureStringToGlobalAllocUnicode($sec))
        ApplyBox
        $script:pw = $null
        $diff2 = @(BoxDiff)
      }
      if ($diff2.Count) {
        # パスワードを入れて書いても、何も変わらなかったか（パスワード違い）・一部だけ戻ったか（Sandboxie が変えている）を分けて言う
        if ($script:asked -and (($diff2 -join '|') -eq ($diff -join '|'))) { "NG 箱の設定：$($diff2 -join '、')（書けなかった。パスワードが違うかもしれない）" }
        else { "NG 箱の設定：$($diff2 -join '、')（書いても戻った。Sandboxie の側で変わっている。Claude に見せる）" }
      } else { "OK 箱：$box（ネットは中継だけ・見せない場所 $($closed.Count) か所・管理者なし）を書いた" }
    }
    if ($script:tplExtra.Count) { "注意 箱の Template に決まり以外のもの：$($script:tplExtra -join '・')（Sandboxie が足したもの。開く種類ではないので、そのまま）" }
    # Claude があとで読めるように、箱の設定の確かめを残す（Sandboxie の設定ファイルは Claude からは読めない決まりのため。パスワードは書かない）
    # （2026-11-29 直し：前は claude-hands-protect.txt に書いて、この台本の記録（Start-Transcript）と同じ名前でぶつかり、後ろの確かめが飛んだ）
    try {
      @("時刻 $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')", "決まりと違ったところ：$($diff -join '、')", "Template（いま）：$(@(Q $box Template) -join '・')",
        "Template（決まり）：$($tpl -join '・')") | Set-Content -Encoding UTF8 (Join-Path $env:TEMP 'claude-hands-boxtpl.txt')
    } catch { "注意 箱の設定の記録を書けなかった：$($_.Exception.Message)" }
    # 箱から通してよいサイトの一覧（無いときだけ作る。変えるのはカオル：管理者でメモ帳を開いて直す。Claude は読むだけ）
    $allow = "$H\net-allow.txt"
    if (-not (Test-Path -LiteralPath $allow)) {
      @(
        '# claude-hands：箱（ClaudeBox）から中継を通して行けるサイト（HTTPS だけ）。1 行 1 つ。github.com と書けばその下の名前も通る',
        '# 変えるのはカオルだけ（管理者で開いて直す）。Claude は読むだけ',
        'github.com', 'githubusercontent.com',
        'pypi.org', 'pythonhosted.org',
        'npmjs.org',
        'proxy.golang.org', 'sum.golang.org',
        'powershellgallery.com'
      ) | Set-Content -LiteralPath $allow -Encoding UTF8
      "OK 箱から通すサイトの一覧を作った：$allow"
    } else {
      "OK 箱から通すサイトの一覧：$allow（そのまま）"
    }
  } else {
    "OK 箱：Sandboxie-Plus が入っていないので飛ばした"
  }
} catch {
  "NG：$($_.Exception.Message)"
} finally {
  Stop-Transcript | Out-Null
}
