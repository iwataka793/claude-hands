"""スイッチと許可の窓（frontend/index.html）を本物のブラウザで開いて確かめる（2026-12-23）。
いろいろな状態で、高さが中身に合うか・文字がはみ出さないか・押しまちがいを防ぐ所が効くかを見る。
使い方：python3 test/switch_window.py [絵を置くフォルダ]（playwright と Chrome/Chromium が要る）"""
import json, pathlib, sys
from playwright.sync_api import sync_playwright

html = (pathlib.Path(__file__).resolve().parent.parent / "frontend" / "index.html").read_text(encoding="utf-8")
out = pathlib.Path(sys.argv[1]) if len(sys.argv) > 1 else None
NAMES = {"iphone": "iPhone", "pc": "PC", "web": "WEB"}


def st(modes, **k):
    v = dict(devs=[dict(key=a, name=n, jp="", mode=m, left=30 if m != "off" else 0) for (a, n), m in zip(NAMES.items(), modes)],
             allowSecs=0, ask=None, auto=False, msg="", version="0.1.0+test", docked=True,
             phone=dict(code="ABCD-EFGH-JKLM-NPQR", paired=True, fp="00-00-00-00", offerFp="", offerWho="", conn="つながっている"),
             live=dict(live=False, title="（作業の区切りなし）", last="PC：窓の一覧を見た · 17:33"))
    v.update(k)
    return v


def ask(head, what, why, iff, **k):
    a = dict(kind="pc-allow", head=head, target="PC", what=what, why=why, task="", secs=74, total=80, others=0, noSig=False)
    a["if"] = iff
    a.update(k)
    return a


OFF = ["off"] * 3
live = dict(live=True, title="スイッチの窓のデザインを直す", last="PC：窓「claude-hands SWITCH」を撮った · いま")
S = {
    "work": st(["off", "operate", "off"], live=dict(live=True, title="（作業の区切りなし）", last="PC：窓の一覧を見た · いま")),
    "idle": st(OFF),
    "allow": st(["view", "operate", "operate"], allowSecs=522, live=live, docked=False),
    "msg": st(OFF, msg="iPhone・PC：30 分使わなかったのでオフにしました"),
    "arm": st(OFF),
    "option": st(OFF, auto=True),
    "code": st(OFF),
    "offer": st(OFF, phone=dict(code="ABCD-EFGH-JKLM-NPQR", paired=False, fp="", offerFp="00-00-00-00", offerWho="iPhone", conn="")),
    "ask-short": st(OFF, ask=ask("OPERATE", "PC を操作できるようにする", "スイッチの窓の見た目を確かめます。", "PC の操作を任せる（30 分使わなければオフ）")),
    "ask-long": st(OFF, ask=ask("ALLOW", "スイッチ（PC を操作・ブラウザを操作）と、パスワード・セキュリティ・お金にかかわる操作を 10 分だけ許可する",
                                "新しい版の claude-hands を GitHub から落として、devkit の downloads フォルダに広げます。中身の確かめの番号が合っているかを見て、合わなければ使いません。入れ替えるのはカオルです。ほかのファイルは変えません。" * 2,
                                "10 分だけ、外への通信と設定の変更ができます。スイッチを切り替えると取り消しになります（UAC が出ます）", task="スイッチの窓を作り直す", others=2)),
}
stub = """
window.__calls = [];
const h = { State: async () => window.__st };
window.go = { main: { App: new Proxy(h, { get: (t, k) => t[k] || (async (...a) => { window.__calls.push([k, ...a]); return ''; }) }) } };
"""
OVER = """[...document.querySelectorAll('button, .row .txt b, .what, .iftext')].filter(e => e.offsetParent && e.scrollWidth > e.clientWidth + 1).map(e => e.textContent.trim())"""
CUT = """[...document.querySelectorAll('.row .txt span')].filter(e => e.offsetParent && e.id !== 'slast' && e.scrollWidth > e.clientWidth + 1).map(e => e.textContent.trim())"""
ng = []


def calls(pg, name):
    return [c for c in pg.evaluate("window.__calls") if c[0] == name]


with sync_playwright() as p:
    exe = "/usr/bin/google-chrome" if pathlib.Path("/usr/bin/google-chrome").exists() else None
    b = p.chromium.launch(executable_path=exe) if exe else p.chromium.launch()
    heights = {}
    for n, s in S.items():
        a = n.startswith("ask")
        pg = b.new_page(viewport={"width": 400 if a else 360, "height": 700}, device_scale_factor=1.75)
        pg.on("pageerror", lambda e: ng.append(f"{n}：台本の誤り {e}"))
        pg.add_init_script(stub + "window.__st = " + json.dumps(s) + ";")
        pg.route("http://sw.test/", lambda r: r.fulfill(body=html, content_type="text/html; charset=utf-8"))
        pg.goto("http://sw.test/")
        pg.wait_for_timeout(250)
        if n in ("option", "code"):
            pg.click("#opt")
        if n == "code":
            pg.click("#phonebtn")
        if n == "arm":
            pg.click("#cmbtn")
        pg.wait_for_timeout(700)
        el = pg.query_selector("#ask" if a else "#panel")
        h = heights[n] = el.bounding_box()["height"]
        f = calls(pg, "FitAsk" if a else "Fit")
        if not f or abs(f[-1][1] - h) > 1:
            ng.append(f"{n}：知らせた高さ {f[-1:] } と中身 {h} が違う")
        for w, js in (("はみ出し", OVER), ("切れた文字", CUT)):
            if r := pg.evaluate(js):
                ng.append(f"{n}：{w} {r}")
        if out:
            el.screenshot(path=str(out / f"{n}.png"))
        # 動き
        if n == "arm":
            if calls(pg, "ClaudeMode"):
                ng.append("Claude モードが 1 回押しただけで始まった")
            pg.click("#cmbtn")
            if len(calls(pg, "ClaudeMode")) != 1:
                ng.append("Claude モードが 2 回目で始まらない")
            pg.click("#cmbtn"); pg.wait_for_timeout(4300); pg.click("#cmbtn")
            if len(calls(pg, "ClaudeMode")) != 1:
                ng.append("時間がたっても 2 回目のままだった")
        if n == "idle":
            if not pg.is_disabled("#sbtn"):
                ng.append("止めるものが無いのに ALL OFF が押せる")
            pg.click(".seg button[data-k=pc][data-m=view]")
            if calls(pg, "SetMode") != [["SetMode", "pc", "view"]]:
                ng.append("スイッチが切り替えを呼ばない")
            pg.click("#opt"); pg.keyboard.press("Escape"); pg.wait_for_timeout(100)
            if not pg.is_visible("#main") or calls(pg, "HidePanel"):
                ng.append("OPTION で Esc を押しても戻らない")
            pg.keyboard.press("Escape"); pg.wait_for_timeout(100)
            if not calls(pg, "HidePanel"):
                ng.append("Esc で隠れない")
        if n == "allow":
            pg.click("#allowbtn")
            if not calls(pg, "AllowCancel") or calls(pg, "AllowNow"):
                ng.append("許可中の CANCEL が取り消しにならない")
        if n == "offer" and not pg.is_visible("#offeryes"):
            ng.append("登録の頼みが来ても見えない")
        if a:
            pg.keyboard.press("Enter"); pg.keyboard.press("Escape")
            if calls(pg, "Answer") or calls(pg, "HidePanel"):
                ng.append("許可の窓がキーで答えた・隠れた")
            pg.wait_for_timeout(600); pg.click("#deny")
            if calls(pg, "Answer") != [["Answer", "pc-allow", False]]:
                ng.append(f"断るが伝わらない {calls(pg, 'Answer')}")
        pg.close()
    b.close()
main = {n: heights[n] for n in ("work", "idle", "allow", "msg", "arm", "option")}
if len(set(main.values())) != 1:
    ng.append(f"状態で窓の高さが変わる（動かした窓が跳ねる）：{main}")
print({k: round(v) for k, v in heights.items()})
print("NG\n" + "\n".join(ng) if ng else "OK スイッチと許可の窓：高さ・はみ出し・押しまちがい防止・Esc")
sys.exit(1 if ng else 0)
