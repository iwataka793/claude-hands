#!/usr/bin/env python3
"""SideStore（LiveContainer 同梱版）向けの WebDriverAgent IPA を作る。

SideStore（0.6.4、LiveContainer/SideStore の ddf08f58）には、PlugIns について 2 つの困りごとがある：
  - 本番ビルドでも DEBUG が有効で、署名の準備（ResignAppOperation）が
    PlugIns の中の「.xctest」を含む名前のものを削除してしまう
  - 入れるとき（InstallAppOperation）は PlugIns の中の束を全部「拡張」として表に書くが、
    7 日ごとの更新（AppManager._refresh）は「.appex」だけを数えて表と比べる。
    PlugIns に .appex でないものがあると数が合わず、更新が毎回エラー 1408 で断られる
    （同じ Refresh All の中の LiveContainer の更新まで失敗する。LOG 2026-12-02）
そこでテスト本体を PlugIns の外に出す：
  1. PlugIns/WebDriverAgentRunner.xctest → WebDriverAgentRunner（アプリの一番上。名前から .xctest を外す）
  2. テスト本体の CFBundleIdentifier を本体アプリと同じ ID にする（2026-11-24 に動いた形のまま）
  3. 空の PlugIns フォルダは残す（go-ios は「アプリ/PlugIns/<名前>」の形で場所を渡すので、
     名前を ../WebDriverAgentRunner にすると、アプリ/PlugIns/../WebDriverAgentRunner を辿る）
起動は go-ios で --xctestconfig=../WebDriverAgentRunner を指定する。

使い方: make_ss_ipa.py <元の IPA> <出力 IPA>
"""
import plistlib
import sys
import zipfile

OLD = "PlugIns/WebDriverAgentRunner.xctest/"
NEW = "WebDriverAgentRunner/"
PLUGINS = "PlugIns/"


def main(src: str, dst: str) -> None:
    zin = zipfile.ZipFile(src)
    app = None
    for n in zin.namelist():
        if n.startswith("Payload/") and n.count("/") == 2 and n.endswith(".app/"):
            app = n
    if app is None:
        sys.exit("Payload/*.app が見つかりません")
    main_info = plistlib.loads(zin.read(app + "Info.plist"))
    main_id = main_info["CFBundleIdentifier"]

    moved = 0
    names = []
    with zipfile.ZipFile(dst, "w", zipfile.ZIP_DEFLATED) as zout:
        for info in zin.infolist():
            data = zin.read(info.filename)
            name = info.filename
            if name.startswith(app + OLD):
                name = app + NEW + name[len(app + OLD):]
                moved += 1
                if name == app + NEW + "Info.plist":
                    pl = plistlib.loads(data)
                    print(f"テスト本体の ID: {pl.get('CFBundleIdentifier')} → {main_id}")
                    pl["CFBundleIdentifier"] = main_id
                    data = plistlib.dumps(pl, fmt=plistlib.FMT_XML)
            elif name == app + OLD[:-1]:
                name = app + NEW[:-1]
            elif name.startswith(app + PLUGINS) and name != app + PLUGINS:
                sys.exit(f"PlugIns の中に知らないものがあります（SideStore の更新が断られる）: {name}")
            zi = zipfile.ZipInfo(name, date_time=info.date_time)
            zi.external_attr = info.external_attr
            zi.compress_type = zipfile.ZIP_STORED if name.endswith("/") else zipfile.ZIP_DEFLATED
            zout.writestr(zi, data)
            names.append(name)
        if app + PLUGINS not in names:
            zi = zipfile.ZipInfo(app + PLUGINS)
            zi.external_attr = (0o40755 << 16) | 0x10
            zout.writestr(zi, b"")
            names.append(app + PLUGINS)
    print(f"動かした項目: {moved} 個 / 本体 ID: {main_id}")
    out = zipfile.ZipFile(dst).namelist()
    bad = [n for n in out if ".xctest" in n.lower()]
    if bad:
        sys.exit(f".xctest が残っています: {bad}")
    inside = [n for n in out if n.startswith(app + PLUGINS) and n != app + PLUGINS]
    if inside:
        sys.exit(f"PlugIns が空になっていません: {inside}")
    if app + NEW + "Info.plist" not in out:
        sys.exit("テスト本体が見つかりません")


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
