# -*- coding: utf-8 -*-
"""iPhone の PC バックアップ（暗号化なし）の中を読む。iphone_backup の local_* から呼ぶ。

バックアップを取るのは pymobiledevice3（devkit\\pymd3）。ここは取れたものを読むだけ（iPhone には触らない）。
中身は個人の情報なので、必要な所だけを返す。パスワード・鍵（Keychain）は読まない。

  python bkread.py <バックアップの置き場> domains
  python bkread.py <置き場> files <domain の正規表現> [<パスの正規表現>]
  python bkread.py <置き場> cat <domain> <パス> [最大文字数]
  python bkread.py <置き場> shortcuts [名前の正規表現] [detail（手と動いた記録も）]
  python bkread.py <置き場> tables <domain> <パス>       （sqlite の表と列。調べ用）
"""
import json, os, plistlib, re, shutil, sqlite3, sys, tempfile

DENY = re.compile(r"(?i)keychain|password|TrustStore|Accounts3\.sqlite|\.keyb|apsd|com\.apple\.identityservices")


def udid_dir(root):
    if os.path.exists(os.path.join(root, "Manifest.db")):
        return root
    subs = [os.path.join(root, d) for d in os.listdir(root) if os.path.exists(os.path.join(root, d, "Manifest.db"))]
    if not subs:
        sys.exit("バックアップが見つかりません（Manifest.db が無い）：" + root)
    return max(subs, key=lambda d: os.path.getmtime(os.path.join(d, "Manifest.db")))


def manifest(base):
    tmp = os.path.join(tempfile.gettempdir(), "bkread-manifest.db")
    shutil.copyfile(os.path.join(base, "Manifest.db"), tmp)
    return sqlite3.connect(tmp)


def blob_path(base, fid):
    return os.path.join(base, fid[:2], fid)


def find(db, domain_re, path_re=None):
    out = []
    for fid, dom, rel, flags in db.execute("select fileID, domain, relativePath, flags from Files"):
        if flags != 1 or not re.search(domain_re, dom):
            continue
        if path_re and not re.search(path_re, rel):
            continue
        if DENY.search(dom + "/" + rel):
            continue
        out.append((fid, dom, rel))
    return out


def copy_sqlite(base, db, domain, rel):
    """sqlite とその -wal・-shm をまとめて一時の場所に写して開く（WAL の中の新しい行も読めるように）。"""
    d = tempfile.mkdtemp(prefix="bkread-")
    main = None
    for fid, dom, r in find(db, "^" + re.escape(domain) + "$", "^" + re.escape(rel) + "(-wal|-shm)?$"):
        dst = os.path.join(d, os.path.basename(r))
        shutil.copyfile(blob_path(base, fid), dst)
        if r == rel:
            main = dst
    if not main:
        sys.exit("見つかりません：" + domain + " " + rel)
    return sqlite3.connect(main)


def cmd_domains(base, db):
    cnt = {}
    for (dom,) in db.execute("select domain from Files where flags=1"):
        cnt[dom] = cnt.get(dom, 0) + 1
    for dom, n in sorted(cnt.items()):
        print(f"{n:6d}  {dom}")


def cmd_files(base, db, domain_re, path_re=None):
    rows = find(db, domain_re, path_re)
    for fid, dom, rel in rows[:500]:
        try:
            size = os.path.getsize(blob_path(base, fid))
        except OSError:
            size = -1
        print(f"{size:10d}  {dom}  {rel}")
    if len(rows) > 500:
        print(f"…ほか {len(rows) - 500} 件")


def cmd_cat(base, db, domain, rel, limit=20000):
    rows = find(db, "^" + re.escape(domain) + "$", "^" + re.escape(rel) + "$")
    if not rows:
        sys.exit("見つかりません")
    b = open(blob_path(base, rows[0][0]), "rb").read()
    if b[:6] == b"bplist" or b[:5] == b"<?xml":
        try:
            print(json.dumps(plistlib.loads(b), ensure_ascii=False, indent=1, default=str)[: int(limit)])
            return
        except Exception:
            pass
    print(b.decode("utf-8", "replace")[: int(limit)])


def cmd_tables(base, db, domain, rel):
    c = copy_sqlite(base, db, domain, rel)
    for (name,) in c.execute("select name from sqlite_master where type='table' order by name"):
        cols = [r[1] for r in c.execute(f'pragma table_info("{name}")')]
        n = c.execute(f'select count(*) from "{name}"').fetchone()[0]
        print(f"{name} ({n})：" + ", ".join(cols))


# ---- ショートカット ----

def _tok(v):
    """ショートカットの値（文字・変数・入れ子）を短い文字にする。"""
    if isinstance(v, dict):
        ser = v.get("WFSerializationType")
        val = v.get("Value", v)
        if ser == "WFTextTokenString" and isinstance(val, dict):
            st = val.get("string", "")
            att = val.get("attachmentsByRange", {}) or {}
            # {pos, len} の順に後ろから差し込む
            items = []
            for k, a in att.items():
                m = re.match(r"\{(\d+), *(\d+)\}", k)
                if m:
                    items.append((int(m.group(1)), int(m.group(2)), a))
            for pos, ln, a in sorted(items, key=lambda x: -x[0]):
                st = st[:pos] + "{" + _var(a) + "}" + st[pos + ln:]
            return st
        if ser == "WFTextTokenAttachment" and isinstance(val, dict):
            return "{" + _var(val) + "}"
        if ser == "WFDictionaryFieldValue" and isinstance(val, dict):
            return {_tok(i.get("WFKey")): _tok(i.get("WFValue")) for i in val.get("WFDictionaryFieldValueItems", [])}
        if ser == "WFQuantityFieldValue" and isinstance(val, dict):
            return f"{_tok(val.get('Magnitude'))} {val.get('Unit', '')}".strip()
        if ser == "WFContentPredicateTableTemplate" and isinstance(val, dict):
            return [_tok(t) for t in val.get("WFActionParameterFilterTemplates", [])]
        if "Value" in v and len(v) <= 3:
            return _tok(v["Value"])
        return {k: _tok(x) for k, x in v.items() if k not in ("UUID", "GroupingIdentifier")}
    if isinstance(v, list):
        return [_tok(x) for x in v]
    if isinstance(v, bytes):
        return f"<{len(v)} バイト>"
    return v


def _var(a):
    t = a.get("Type")
    if t == "ActionOutput":
        return a.get("OutputName", "出力")
    if t == "Variable":
        return a.get("VariableName", "変数")
    return {"CurrentDate": "現在の日付", "Clipboard": "クリップボード", "ExtensionInput": "ショートカットの入力", "Ask": "毎回尋ねる"}.get(t, str(t))


def actions_text(data, limit_param=300):
    acts = plistlib.loads(data) if isinstance(data, (bytes, bytearray)) else data
    if isinstance(acts, dict):
        acts = acts.get("WFWorkflowActions", acts.get("actions", []))
    out, depth = [], 0
    for a in acts:
        ident = a.get("WFWorkflowActionIdentifier", "?").replace("is.workflow.actions.", "")
        prm = dict(a.get("WFWorkflowActionParameters", {}) or {})
        mode = prm.pop("WFControlFlowMode", None)
        for k in ("UUID", "GroupingIdentifier", "CustomOutputName"):
            prm.pop(k, None)
        if mode in (1, 2):
            depth = max(0, depth - 1)
        body = json.dumps(_tok(prm), ensure_ascii=False, default=str)
        if len(body) > limit_param:
            body = body[:limit_param] + "…"
        label = {1: "（その他の場合）", 2: "（終わり）"}.get(mode, "")
        out.append("  " * depth + f"- {ident}{label} {body if body != '{}' else ''}".rstrip())
        if mode in (0, 1):
            depth += 1
    return out


def _date(t):
    import datetime
    if t is None:
        return "-"
    return (datetime.datetime(2001, 1, 1) + datetime.timedelta(seconds=float(t), hours=9)).strftime("%m/%d %H:%M")


def _cols(c, table):
    return [r[1] for r in c.execute(f'pragma table_info("{table}")')]


def _plain(b):
    """plist（NSKeyedArchiver を含む）を、読める形にほどく。だめなら文字の部分だけ。"""
    if not isinstance(b, (bytes, bytearray)):
        return b
    try:
        v = plistlib.loads(b)
    except Exception:
        try:
            return json.loads(b)
        except Exception:
            return " ".join(re.findall(rb"[\x20-\x7e]{4,}", b)[:20]).decode("ascii", "replace")
    if isinstance(v, dict) and "$objects" in v:
        objs = v["$objects"]
        def res(x, depth=0):
            if depth > 12:
                return "…"
            if isinstance(x, plistlib.UID):
                return res(objs[x.data], depth + 1)
            if isinstance(x, dict):
                if "NS.keys" in x and "NS.objects" in x:
                    return {str(res(k, depth + 1)): res(o, depth + 1) for k, o in zip(x["NS.keys"], x["NS.objects"])}
                if "NS.objects" in x:
                    return [res(o, depth + 1) for o in x["NS.objects"]]
                if "NS.string" in x:
                    return x["NS.string"]
                if "NS.time" in x:
                    return _date(x["NS.time"])
                return {k: res(o, depth + 1) for k, o in x.items() if k not in ("$class",)}
            if isinstance(x, list):
                return [res(o, depth + 1) for o in x]
            if x == "$null":
                return None
            return x
        return res(v["$top"].get("root", next(iter(v["$top"].values()))))
    return v


def cmd_shortcuts(base, db, name_re=None, detail=None):
    c = copy_sqlite(base, db, "HomeDomain", "Library/Shortcuts/Shortcuts.sqlite")
    cols = _cols(c, "ZSHORTCUT")
    want = [x for x in ("ZNAME", "ZTOMBSTONED", "ZHIDDENFROMLIBRARYANDSYNC", "ZACTIONCOUNT", "ZTRIGGERCOUNT", "ZMODIFICATIONDATE", "ZLASTRUNEVENTDATE") if x in cols]
    rows = c.execute("select Z_PK, " + ", ".join(want) + " from ZSHORTCUT").fetchall()
    trig = {}
    if "ZUNIFIEDTRIGGER" in [r[0] for r in c.execute("select name from sqlite_master")]:
        tc = _cols(c, "ZUNIFIEDTRIGGER")
        for r in c.execute("select ZSHORTCUT, ZENABLEMENT, ZDATA" + (", ZNOTIFICATIONLEVEL" if "ZNOTIFICATIONLEVEL" in tc else "") + " from ZUNIFIEDTRIGGER"):
            trig.setdefault(r[0], []).append(r[1:])
    runs = {}
    for sid, outcome, date, src in c.execute("select ZSHORTCUT, ZOUTCOME, ZDATE, ZSOURCE from ZSHORTCUTRUNEVENT order by ZDATE desc"):
        runs.setdefault(sid, []).append((outcome, date, src))
    for r in rows:
        d = dict(zip(["pk"] + want, r))
        name = d.get("ZNAME") or "(名前なし)"
        if name_re and not re.search(name_re, name):
            continue
        flags = []
        if d.get("ZTOMBSTONED"):
            flags.append("消した印")
        if d.get("ZHIDDENFROMLIBRARYANDSYNC"):
            flags.append("隠し")
        rr = runs.get(d["pk"], [])
        print(f"■ {name}  手 {d.get('ZACTIONCOUNT')}・きっかけ {d.get('ZTRIGGERCOUNT')}・変更 {_date(d.get('ZMODIFICATIONDATE'))}・動いた {len(rr)} 回（最後 {_date(rr[0][1]) if rr else '-'}）{'・' + '・'.join(flags) if flags else ''}")
        for t in trig.get(d["pk"], []):
            print("   きっかけ：", json.dumps(_plain(t[1]), ensure_ascii=False, default=str)[:400], "・有効" if t[0] else "・無効")
        if detail:
            for (data,) in c.execute("select ZDATA from ZSHORTCUTACTIONS where ZSHORTCUT=?", (d["pk"],)):
                for line in actions_text(data):
                    print("   " + line)
            for outcome, date, src in rr[:int(detail) if str(detail).isdigit() else 5]:
                print(f"   動いた：{_date(date)} 結果 {outcome} 元 {src}")


if __name__ == "__main__":
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    base = udid_dir(sys.argv[1])
    db = manifest(base)
    cmd, args = sys.argv[2], sys.argv[3:]
    sys.stdout.reconfigure(encoding="utf-8")
    {"domains": cmd_domains, "files": cmd_files, "cat": cmd_cat, "tables": cmd_tables, "shortcuts": cmd_shortcuts}[cmd](base, db, *args)
