# Modal の VM の箱で x86sim（iPhone シミュレーター）を動かす（2026-12-16）。PC から使う
#  python vmsim.py start [台本]   材料を Volume「x86sim」へ送り、箱を作って台本（既定 run.sh。save.sh・restore.sh）を動かしっぱなしにする（PC が眠っても箱は続く）
#  python vmsim.py log     箱の run.log の最後を見る
#  python vmsim.py get     箱の /root/out の写真を、この場所の out\ へ受け取る
#  python vmsim.py stop    箱を止める（止めるまで CPU とメモリの料金がかかる）
#  費用の見込み：CPU 8（物理コア）・メモリ 16 GB で 1 時間 1 ドルほど（Modal の月の無料分 30 ドルの中）
import modal, sys, os, base64, time
here = os.path.dirname(os.path.abspath(__file__))
vol = modal.Volume.from_name("x86sim", create_if_missing=True)
image = modal.Image.from_registry("ubuntu:24.04").apt_install(
    "curl", "ca-certificates", "file", "util-linux", "squashfs-tools", "libfuse2t64", "fuse3", "python3", "xz-utils", "zstd",
    "unzip", "cpio", "procps", "psmisc", "iproute2", "mesa-vulkan-drivers", "libvulkan1", "vulkan-tools", "systemd", "dbus-user-session")

def sb_get():
    return modal.Sandbox.from_id(open(os.path.join(here, "sbid.txt")).read().strip())

def sh(sb, cmd, t=120):
    p = sb.exec("bash", "-c", cmd, timeout=t); p.wait()
    return (p.stdout.read() + p.stderr.read())

a = sys.argv[1] if len(sys.argv) > 1 else "log"
if a == "start":
    with vol.batch_upload(force=True) as b:
        for f in ("parts.tgz", "fixture-f1.tgz", "CityRank-sim.app.zip"):
            b.put_file(os.path.join(here, f), "/parts/" + f)
    print("送った", time.strftime("%X"), flush=True)
    app = modal.App.lookup("x86sim-vm", create_if_missing=True)
    sb = modal.Sandbox.create(app=app, image=image, volumes={"/data": vol}, cpu=8, memory=24576, timeout=3 * 3600, runtime="vm")
    open(os.path.join(here, "sbid.txt"), "w").write(sb.object_id)
    scr = sys.argv[2] if len(sys.argv) > 2 else "run.sh"
    for f in ("common.sh", scr):
        if os.path.exists(os.path.join(here, f)):
            b64 = base64.b64encode(open(os.path.join(here, f), "rb").read().replace(b"\r\n", b"\n")).decode()
            sh(sb, f"echo {b64} | base64 -d > /root/{f}")
    print(sh(sb, f"(setsid nohup bash /root/{scr} >/dev/null 2>&1 &) ; sleep 2; head -3 /root/run.log"))
    print("箱", sb.object_id, "動かした", time.strftime("%X"))
elif a == "log":
    print(sh(sb_get(), "tail -n 40 /root/run.log; echo; uptime; free -m | head -2; df -h / | tail -1"))
elif a == "get":
    sb = sb_get(); os.makedirs(os.path.join(here, "out"), exist_ok=True)
    for n in sh(sb, "ls /root/out").split():
        data = base64.b64decode(sh(sb, f"base64 -w0 /root/out/{n}", 300))
        open(os.path.join(here, "out", n), "wb").write(data); print("受け取った", n, len(data))
elif a == "stop":
    sb_get().terminate(); print("止めた")
