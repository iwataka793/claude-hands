#!/usr/bin/env python3
"""iloader（2.4.7 以降）向けの WebDriverAgent IPA を、SideStore 向けの IPA（ss.ipa）から作る。

iloader の署名部品 apple-codesign-quick 0.2.0 が署名するのは次だけ（LOG 2026-12-30）：
  - 名前が .app / .appex / .framework のフォルダ
  - 名前が .dylib のファイル
ss.ipa のテスト本体（アプリ/WebDriverAgentRunner/WebDriverAgentRunner）はどちらでもないので署名されず、
iPhone で「missing code signature」（XCTestErrorDomain 103）になる。PlugIns の .xctest の形は iloader が入れるのを断る。
そこで、テスト本体の実行ファイルの名前だけを WebDriverAgentRunner.dylib に変え、Info.plist の CFBundleExecutable を合わせる。
フォルダの場所と名前は変えないので、道具（iphone-mcp）の既定 ../WebDriverAgentRunner のまま動く。

使い方: make_iloader_ipa.py <ss.ipa> <出力 IPA>
"""
import plistlib
import sys
import zipfile

BODY = "WebDriverAgentRunner"


def main(src: str, dst: str) -> None:
    zin = zipfile.ZipFile(src)
    app = next((n for n in zin.namelist() if n.startswith("Payload/") and n.count("/") == 2 and n.endswith(".app/")), None)
    if app is None:
        sys.exit("Payload/*.app が見つかりません")
    old_exe = f"{app}{BODY}/{BODY}"
    info = f"{app}{BODY}/Info.plist"
    if old_exe not in zin.namelist() or info not in zin.namelist():
        sys.exit("テスト本体が見つかりません（ss.ipa を渡す）")
    with zipfile.ZipFile(dst, "w", zipfile.ZIP_DEFLATED) as zout:
        for i in zin.infolist():
            data, name = zin.read(i.filename), i.filename
            if name == old_exe:
                name += ".dylib"
            elif name == info:
                pl = plistlib.loads(data)
                if pl.get("CFBundleExecutable") != BODY:
                    sys.exit(f"CFBundleExecutable が思ったものと違います：{pl.get('CFBundleExecutable')}")
                pl["CFBundleExecutable"] = BODY + ".dylib"
                data = plistlib.dumps(pl, fmt=plistlib.FMT_XML)
            zi = zipfile.ZipInfo(name, date_time=i.date_time)
            zi.external_attr = i.external_attr
            zi.compress_type = i.compress_type
            zout.writestr(zi, data)
    out = zipfile.ZipFile(dst)
    assert old_exe + ".dylib" in out.namelist() and old_exe not in out.namelist()
    print("作った:", dst, plistlib.loads(out.read(info))["CFBundleExecutable"])


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
