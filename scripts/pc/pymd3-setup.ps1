# pymobiledevice3 を PC に入れる（2026-12-04）。iPhone の道具の iphone_backup の local_*（PC へのバックアップと、その中を読む）で使う。
#   置き場所：%USERPROFILE%\devkit\pymd3（Python の venv。ほかの Python とは混ぜない）
#   pymobiledevice3 は GPL-3.0。道具（Go）には組み込まず、別のプログラムとして呼ぶだけ
#   要るもの：Python 3（python.org の 3.12 以上）。無ければ先に入れる（カオルが入れる）
#   ネットから pip で落とすので、カオルの許可（ALLOW）のあとで real で動かす
#
#   powershell -ExecutionPolicy Bypass -File pymd3-setup.ps1 [-Version 11.69.1]
param([string]$Version = "11.69.1")
$ErrorActionPreference = "Stop"

$dir = Join-Path $env:USERPROFILE "devkit\pymd3"
$py = Get-ChildItem "$env:LOCALAPPDATA\Programs\Python" -Filter python.exe -Recurse -ErrorAction SilentlyContinue |
    Where-Object { $_.DirectoryName -notmatch '\\Scripts$|\\venv|\\Lib\\' } | Sort-Object FullName -Descending | Select-Object -First 1
if (-not $py) { throw "Python 3 が見つかりません（%LOCALAPPDATA%\Programs\Python）。python.org から入れてください" }
"Python：" + $py.FullName

if (-not (Test-Path "$dir\Scripts\python.exe")) {
    & $py.FullName -m venv $dir
}
& "$dir\Scripts\python.exe" -m pip install --upgrade pip --quiet
& "$dir\Scripts\python.exe" -m pip install "pymobiledevice3==$Version" --quiet
& "$dir\Scripts\pymobiledevice3.exe" version
"入れた：$dir（pymobiledevice3 $Version）"
