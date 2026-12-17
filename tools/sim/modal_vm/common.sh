# 箱の中の共通の用意（save.sh・restore.sh から読む）
export HOME=/root; T0=$(date +%s); t(){ echo "[$(( $(date +%s)-T0 ))s] == $*"; }
mkdir -p /root/x86sim /root/.local/share/x86sim /root/out
cp /data/x86sim-0.13.3-x86_64.AppImage /root/x86sim/ && chmod +x /root/x86sim/x86sim-0.13.3-x86_64.AppImage
tar xzf /data/parts/parts.tgz -C /root/.local/share/x86sim
# Apple の部品（applesim）は入れない（12-16：要らない・入れると最初の起動が止まりやすい）
rm -rf /root/.local/share/x86sim/applesim; chown -R root:root /root/.local/share/x86sim
X=/root/x86sim/x86sim-0.13.3-x86_64.AppImage; N="$X x86sim"; P="$N --phone cr16e"; B=io.github.iwataka793.cityrank
t "版"; $N --version; grep -m1 "model name" /proc/cpuinfo; nproc
t "iOS の本体を Apple から取る"; $N runtime fetch 24B8117 2>&1 | tail -2
home(){ # ホームの絵が出るまで最大 $1 秒（画面の写真の大きさで見る）
  local e=$(( $(date +%s)+$1 )); while [ $(date +%s) -lt $e ]; do sleep 5; timeout 20 $P screenshot /tmp/h.png >/dev/null 2>&1; [ "$(stat -c %s /tmp/h.png 2>/dev/null || echo 0)" -gt 300000 ] && return 0; done; return 1; }
