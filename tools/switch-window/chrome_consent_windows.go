//go:build windows

package main

import (
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"
)

// chromeConsentPS：Chrome の確認に答える台本（UI オートメーションの Invoke。画面が消えていても・ロック中でも押せる。12-21 に確かめた）。
// 環境変数 HANDS_CHROME_ANSWER＝allow／cancel、HANDS_AGENT＝常駐役の exe のフルパス、HANDS_CHROME_PORTFILE＝DevToolsActivePort。
// 出力：1 行目が「ok <押した数>」か「ng <理由>」
const chromeConsentPS = `[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$ErrorActionPreference = 'Stop'
try {
  $answer = $env:HANDS_CHROME_ANSWER
  $agent = $env:HANDS_AGENT
  $pf = $env:HANDS_CHROME_PORTFILE
  if (-not (Test-Path -LiteralPath $pf)) { 'ng Chrome のリモートデバッグがオフ（DevToolsActivePort が無い）'; exit }
  $port = [int]((Get-Content -LiteralPath $pf)[0])
  $listen = @(Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue | ?{ $_.LocalAddress -in '127.0.0.1','::1' })
  if ($listen.Count -eq 0) { 'ng Chrome がデバッグの口で待っていない'; exit }
  $chromePid = $listen[0].OwningProcess
  $cp = Get-Process -Id $chromePid -ErrorAction SilentlyContinue
  if (-not $cp -or $cp.ProcessName -ne 'chrome') { 'ng デバッグの口で待っているのが Chrome ではない'; exit }
  if ($answer -eq 'allow') {
    # 口へつないでいるのが claude-hands の常駐役だけか（Chrome の確認には、どのプログラムの頼みかが出ないため）
    $clients = @(Get-NetTCPConnection -RemotePort $port -ErrorAction SilentlyContinue | ?{ $_.RemoteAddress -in '127.0.0.1','::1' -and $_.State -ne 'TimeWait' })
    $ours = 0
    foreach ($c in $clients) {
      $exe = (Get-CimInstance Win32_Process -Filter ("ProcessId=" + $c.OwningProcess) -ErrorAction SilentlyContinue).ExecutablePath
      if ($exe -and ($exe -ieq $agent)) { $ours++ } else { 'ng ほかのプログラム（' + $(if ($exe) { Split-Path $exe -Leaf } else { 'pid ' + $c.OwningProcess }) + '）も Chrome につなごうとしているので押さない'; exit }
    }
    if ($ours -eq 0) { 'ng claude-hands の道具からのつなぎが見つからない（道具があきらめた後かもしれない）'; exit }
  }
  Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes
  $A = [System.Windows.Automation.AutomationElement]
  $root = $A::RootElement
  $byPid = New-Object System.Windows.Automation.PropertyCondition($A::ProcessIdProperty, [int]$chromePid)
  $title = 'リモート デバッグを許可しますか？'
  $btnName = $(if ($answer -eq 'allow') { '許可する' } else { 'キャンセル' })
  $byWin = New-Object System.Windows.Automation.AndCondition(
    (New-Object System.Windows.Automation.PropertyCondition($A::ControlTypeProperty, [System.Windows.Automation.ControlType]::Window)),
    (New-Object System.Windows.Automation.PropertyCondition($A::NameProperty, $title)))
  $byBtn = New-Object System.Windows.Automation.AndCondition(
    (New-Object System.Windows.Automation.PropertyCondition($A::ControlTypeProperty, [System.Windows.Automation.ControlType]::Button)),
    (New-Object System.Windows.Automation.PropertyCondition($A::NameProperty, $btnName)))
  $n = 0
  for ($i = 0; $i -lt 10 -and $n -eq 0; $i++) {
    foreach ($w in $root.FindAll([System.Windows.Automation.TreeScope]::Children, $byPid)) {
      foreach ($d in $w.FindAll([System.Windows.Automation.TreeScope]::Descendants, $byWin)) {
        foreach ($b in $d.FindAll([System.Windows.Automation.TreeScope]::Descendants, $byBtn)) {
          $b.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke(); $n++
        }
      }
    }
    if ($n -eq 0) { Start-Sleep -Milliseconds 500 }
  }
  if ($n -eq 0) { 'ng Chrome の確認（' + $title + '）が見つからない'; exit }
  'ok ' + $n
} catch { 'ng ' + $_.Exception.Message }
`

// chromeConsent：Chrome の確認に答える（allow＝［許可する］・false＝［キャンセル］）。押した数を返す
var chromeConsent = func(allow bool) (int, error) {
	ans := "cancel"
	if allow {
		ans = "allow"
	}
	ud := filepath.Join(os.Getenv("LOCALAPPDATA"), "Google", "Chrome", "User Data")
	c := hidden(exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", encodePS(chromeConsentPS)))
	c.Env = append(os.Environ(),
		"HANDS_CHROME_ANSWER="+ans,
		"HANDS_AGENT="+filepath.Join(devkit(), "pc-agent", "pc-agent.exe"),
		"HANDS_CHROME_PORTFILE="+filepath.Join(ud, "DevToolsActivePort"))
	out, err := c.Output()
	line := strings.TrimSpace(strings.SplitN(strings.TrimPrefix(string(out), "\ufeff"), "\n", 2)[0])
	if err != nil && line == "" {
		return 0, err
	}
	if rest, ok := strings.CutPrefix(line, "ok "); ok {
		n, _ := strconv.Atoi(strings.TrimSpace(rest))
		return n, nil
	}
	return 0, errors.New(strings.TrimSpace(strings.TrimPrefix(line, "ng ")))
}

// encodePS：-EncodedCommand の形（UTF-16LE の base64。何行もの台本をそのまま渡せる）
func encodePS(s string) string {
	u := utf16.Encode([]rune(s))
	b := make([]byte, len(u)*2)
	for i, v := range u {
		b[2*i], b[2*i+1] = byte(v), byte(v>>8)
	}
	return base64.StdEncoding.EncodeToString(b)
}
