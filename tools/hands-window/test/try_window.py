"""TRY の窓（frontend/index.html）を本物のブラウザで開いて確かめる（2026-11-29）。
窓は 1 秒ごとに描き直すので、17 件出して一覧を巻いたあと、描き直しが何度来ても巻いた位置が戻らないか・ボタンが窓の中に見えるかを見る。
使い方：python3 test/try_window.py（playwright と Chrome/Chromium が要る）"""
import json, pathlib, sys
from playwright.sync_api import sync_playwright

html = (pathlib.Path(__file__).resolve().parent.parent / "frontend" / "index.html").read_text(encoding="utf-8")
rows = [{"text": f"増えた：~\\devkit\\t\\file-{i}.txt", "index": i, "sub": ["+ 1 行目", "+ 2 行目", "+ 3 行目", "+ 4 行目", "…"]} for i in range(17)]
state = {"mode": "try", "try": {"file": "run-1.ps1", "defender": "Defender：無し", "counts": "増えた 17・変わった 0・消えた 0",
                                "rows": rows, "notes": ["ネットは許可したサイトだけ"], "openable": False}}
stub = """
window.__fits = []; window.__cb = null;
window.runtime = { EventsOn: (n, f) => { window.__cb = f; } };
window.go = { main: { App: { State: async () => window.__st, FitTry: h => window.__fits.push(h), Hover: () => {}, TryView: async () => '' } } };
"""
ng = []
with sync_playwright() as p:
    exe = "/usr/bin/google-chrome" if pathlib.Path("/usr/bin/google-chrome").exists() else None
    b = p.chromium.launch(executable_path=exe) if exe else p.chromium.launch()
    pg = b.new_page(viewport={"width": 420, "height": 400})  # 中身より低い窓（上限で切られたとき）
    pg.add_init_script(stub + "window.__st = " + json.dumps(state) + ";")
    pg.route("http://try.test/", lambda r: r.fulfill(body=html, content_type="text/html; charset=utf-8"))
    pg.goto("http://try.test/")
    pg.wait_for_function("window.__cb !== null")
    pg.wait_for_timeout(500)
    fit = pg.evaluate("window.__fits[window.__fits.length-1]")
    if not fit or fit <= 400:
        ng.append(f"測った高さが中身の全部になっていない：{fit}")
    pg.evaluate("document.getElementById('tlist').scrollTop = 300")
    for _ in range(5):  # 1 秒ごとの描き直しのまね
        pg.evaluate("window.__cb(window.__st)")
        pg.wait_for_timeout(50)
    top = pg.evaluate("document.getElementById('tlist').scrollTop")
    if top < 290:
        ng.append(f"描き直しで巻いた位置が戻った：{top}")
    for bid in ("tapply", "tdiscard"):
        r = pg.evaluate(f"(() => {{ const r = document.getElementById('{bid}').getBoundingClientRect(); return [r.top, r.bottom, r.height]; }})()")
        if r[2] == 0 or r[1] > 400 or r[0] < 0:
            ng.append(f"{bid} が窓の中に見えない：{r}")
    drag = pg.evaluate("getComputedStyle(document.querySelector('#try .dhead')).getPropertyValue('--wails-draggable').trim()")
    if drag != "drag":
        ng.append(f"上の帯がつかめない：{drag!r}")
    # 中身が変わったら作り直す（17 → 3 件）
    pg.evaluate("window.__st.try.rows = window.__st.try.rows.slice(0, 3); window.__cb(window.__st)")
    n = pg.evaluate("document.querySelectorAll('#tlist > li').length")
    if n != 3:
        ng.append(f"中身が変わったのに作り直さなかった：{n}")
    b.close()
print("NG\n" + "\n".join(ng) if ng else "OK TRY の窓：巻いた位置が描き直しで戻らない・ボタンが見える・帯で動かせる・中身が変われば作り直す")
sys.exit(1 if ng else 0)
