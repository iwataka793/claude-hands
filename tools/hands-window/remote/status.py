# claude-hands：スマホから様子を見る（スイッチ・今の作業・最後の動き）。見るだけ。
# Pythonista の iCloud の claude-hands-remote に置いて、ここで動かす。PC の LIVE の窓が status.txt に書く（iCloud で片道 5 秒ほど）。
import os, time, datetime

here = os.path.dirname(os.path.abspath(__file__))
req = os.path.join(here, 'status-request.txt')
ans = os.path.join(here, 'status.txt')
before = os.path.getmtime(ans) if os.path.exists(ans) else 0
with open(req, 'w', encoding='utf-8') as f:
    f.write('status ' + datetime.datetime.now().isoformat())
print('様子を聞いています（30 秒まで）…')
for i in range(60):
    time.sleep(0.5)
    if os.path.exists(ans) and os.path.getmtime(ans) > before:
        with open(ans, encoding='utf-8') as f:
            print(f.read().strip())
        break
else:
    print('30 秒待っても返事がありません（PC が寝ている・LIVE の窓が動いていない・iCloud が遅い）')
