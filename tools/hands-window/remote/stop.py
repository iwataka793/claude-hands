# claude-hands：スマホから止める（iPhone・PC・WEB のスイッチと AUTO を全部オフ）。
# Pythonista の iCloud の claude-hands-remote に置いて、ここで動かす。PC の LIVE の窓が受けて止める（iCloud で片道 5 秒ほど）。
import os, time, datetime

here = os.path.dirname(os.path.abspath(__file__))
req = os.path.join(here, 'stop.txt')
done = os.path.join(here, 'stop-done.txt')
before = os.path.getmtime(done) if os.path.exists(done) else 0
with open(req, 'w', encoding='utf-8') as f:
    f.write('stop ' + datetime.datetime.now().isoformat())
print('止める頼みを出しました。PC の返事を待っています（30 秒まで）…')
for i in range(60):
    time.sleep(0.5)
    if os.path.exists(done) and os.path.getmtime(done) > before:
        with open(done, encoding='utf-8') as f:
            print('PC の返事：' + f.read().strip())
        break
else:
    print('30 秒待っても返事がありません（PC が寝ている・LIVE の窓が動いていない・iCloud が遅い）。PC が起きたら 30 分以内なら止まります')
