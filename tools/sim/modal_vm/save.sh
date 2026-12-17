#!/bin/bash
# 箱 A：新しい iPhone を作って、ホーム画面に届くまで起動し直す → 止めて、起動済みの状態を Volume の state/ に保存する
exec > /root/run.log 2>&1
. /root/common.sh
t "端末を作る"; $N device create --model "iPhone 16e" cr16e 2>&1 | tail -1
ok=0
for k in 1 2 3 4 5; do
  t "起動 $k 回目"; X86SIM_DEVICE=device-a64-cr16e timeout 600 $N start cr16e --wait 580 2>&1 | tail -1
  if home 240; then ok=1; t "ホームに届いた（$k 回目）$(stat -c %s /tmp/h.png) バイト"; cp /tmp/h.png /root/out/home.png; break; fi
  t "$k 回目は真っ黒のまま → 止めて起動し直す"; ps -eo etime,pcpu,args --sort=-pcpu | awk 'NR>1 && $2>40' | head -2 | sed 's#/.*/##' | cut -c1-80
  timeout 180 $N stop cr16e 2>&1 | tail -1
done
[ $ok = 1 ] || { t "5 回とも届かなかった"; exit 1; }
sleep 30   # 起動直後のしまい（訳しの控えの書き出し）を待つ
t "止める"; timeout 180 $N stop cr16e 2>&1 | tail -1
du -sh /root/.local/share/x86sim/var /root/.cache/x86sim 2>/dev/null; du -sh --apparent-size /root/.local/share/x86sim/var /root/.cache/x86sim 2>/dev/null
t "保存"; mkdir -p /data/state && rm -f /data/state/ok
tar --sparse --zstd -cf /data/state/cr16e.tar.zst -C / root/.local/share/x86sim/var root/.cache/x86sim && sync && date > /data/state/ok
ls -la /data/state; t "おわり"
