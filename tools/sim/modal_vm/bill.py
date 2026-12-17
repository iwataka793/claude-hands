# Modal の今月の使用料と、月の無料分（30 ドル）の残りを出す（PC から。Modal の鍵を使う）
#  python bill.py   → 今月の合計・残り・日ごと・中身ごと（その日の分は翌日まで出ないことがある）
import modal.billing as b, datetime as dt
from collections import defaultdict
now = dt.datetime.now(dt.timezone.utc)
r = b.workspace_billing_report(start=dt.datetime(now.year, now.month, 1, tzinfo=dt.timezone.utc), resolution='d')
g = lambda it, k: it[k] if isinstance(it, dict) else getattr(it, k)
day = defaultdict(float); app = defaultdict(float); tot = 0.0
for it in r:
    c = float(g(it, 'cost')); tot += c; day[str(g(it, 'interval_start'))[:10]] += c; app[g(it, 'description')] += c
print("今月の合計 $%.2f・無料分の残り $%.2f" % (tot, 30 - tot))
for k in sorted(day): print(" ", k, "$%.2f" % day[k])
print("--- 中身ごと")
for k, v in sorted(app.items(), key=lambda x: -x[1])[:8]: print(" ", k, "$%.2f" % v)
