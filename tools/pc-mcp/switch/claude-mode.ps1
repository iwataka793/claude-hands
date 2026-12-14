# Claude モード（スリープ・シャットダウンの代わり。docs/REMOTE-DESIGN.md）：
#   Claude デスクトップと claude-hands だけ残してほかのアプリを閉じ、Claude デスクトップが動いていなければ開き、
#   省電力にしてロックし、画面を消す（PC は動いたまま。スマホの Claude から使える）
#   動かすのはスイッチの窓の CLAUDE MODE と、スマホの HandsKey（Face ID）。pc-setup.bat が devkit\claude-mode に置く
$log = Join-Path $PSScriptRoot 'claude-mode.log'
function L($m) { Add-Content -Path $log -Value ("{0:yyyy-MM-dd HH:mm:ss} {1}" -f (Get-Date), $m) -Encoding UTF8 }
L "start"
$keep = 'claude','claude-hands-switch','claude-hands-live','pc-agent','iphone-mcp','pc-mcp','explorer','TextInputHost','OneDrive','ShellExperienceHost','StartMenuExperienceHost','SearchHost','SystemSettings','LockApp'
$apps = Get-Process | Where-Object { $_.MainWindowHandle -ne 0 -and $keep -notcontains $_.ProcessName -and $_.Path -notlike 'C:\Program Files\S*' }
foreach ($p in $apps) { L ("close " + $p.ProcessName); [void]$p.CloseMainWindow() }
Start-Sleep -Seconds 8
$left = Get-Process | Where-Object { $_.MainWindowHandle -ne 0 -and $keep -notcontains $_.ProcessName -and $_.Path -notlike 'C:\Program Files\S*' }
foreach ($p in $left) { L ("still open (保存の確認などで閉じなかった。止めていない): " + $p.ProcessName) }
# Claude デスクトップ（ふだんの起動では開かない。Claude モードのときだけ開く。2026-12-14 カオルが決めた）
if (-not (Get-Process -Name claude -ErrorAction SilentlyContinue)) {
  L "open Claude desktop"
  Start-Process explorer.exe 'shell:AppsFolder\Claude_pzs8sxrjxfjjc!Claude'
  for ($i = 0; $i -lt 30 -and -not (Get-Process -Name claude -ErrorAction SilentlyContinue); $i++) { Start-Sleep -Seconds 1 }
  if (Get-Process -Name claude -ErrorAction SilentlyContinue) { Start-Sleep -Seconds 5; L "Claude desktop running" } else { L "Claude desktop did not start in 30 s" }
} else { L "Claude desktop already running" }
powercfg /overlaysetactive 961cc777-2547-4f9d-8174-7d86181b8a7a 2>$null
Add-Type -Namespace W -Name U -MemberDefinition '[DllImport("user32.dll")] public static extern bool PostMessage(int h, int m, int w, int l);'
rundll32.exe user32.dll,LockWorkStation
Start-Sleep -Seconds 2
[void][W.U]::PostMessage(0xffff, 0x0112, 0xF170, 2)
L "locked, display off"
