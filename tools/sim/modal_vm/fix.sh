#!/bin/bash
# 1 回目の起動だけ Apple の部品を外して起動 → ホームまで行ったら止めて部品を戻し、起動し直す（12-16 昼の成功と同じ順）
exec > /root/fix.log 2>&1
T0=$(date +%s); t(){ echo "[$(( $(date +%s)-T0 ))s] $*"; }
export HOME=/root; X=$HOME/.local/share/x86sim; N="$X/x86sim.AppImage x86sim"; P="$N --phone cr16e"
t 止める; timeout 180 $N stop cr16e 2>&1 | tail -1
mv $X/applesim $X/applesim.off; t "Apple の部品を外した"; $N check --no-aot 2>&1 | grep -i "simulator parts"
t 起動1; X86SIM_DEVICE=device-a64-cr16e timeout 900 $N start cr16e --wait 880 2>&1 | tail -1
timeout 900 $P wait home 880 2>&1 | tail -1; timeout 20 $P screenshot /root/out/fix1.png >/dev/null 2>&1; t "ホーム1 $(stat -c %s /root/out/fix1.png)"
t 止める2; timeout 180 $N stop cr16e 2>&1 | tail -1
mv $X/applesim.off $X/applesim; chown -R root:root $X/applesim; t "部品を戻した"; $N check --no-aot 2>&1 | grep -i "simulator parts"
t 起動2; X86SIM_DEVICE=device-a64-cr16e timeout 900 $N start cr16e --wait 880 2>&1 | tail -1
timeout 900 $P wait home 880 2>&1 | tail -1; timeout 20 $P screenshot /root/out/fix2.png >/dev/null 2>&1; t "ホーム2 $(stat -c %s /root/out/fix2.png)"
ls $X/var/device-a64-cr16e/data/var/log | grep -i indigo; t おわり
