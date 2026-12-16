# x86sim が Modal の「VM の箱」（runtime="vm"・ふつうの Linux の中身・GPU なし）で動くかを見るだけ（2026-12-16）
#  わけ：12-05 に GPU なしの普通の箱（gVisor）で試したら overlayfs がつなげず、x86sim（中で Darling を使う）は動かなかった。
#        Modal に新しく VM の箱ができた（Docker・FUSE・ふつうでない Linux の働きが使える）ので、そこで overlayfs と x86sim の起動を見る
#  費用：CPU 4 本（物理 2 コア）・メモリ 8 GB・10 分ほどで数円。iOS 本体（数 GB）はまだ取らない
#  使い方（PC）：python x86sim_vm_check.py   → 同じ場所に x86sim_vm_check.log
import modal, sys, time

app = modal.App.lookup("x86sim-vm-check", create_if_missing=True)
vol = modal.Volume.from_name("x86sim", create_if_missing=True)
image = modal.Image.from_registry("ubuntu:24.04").apt_install(
    "curl", "ca-certificates", "file", "util-linux", "squashfs-tools", "libfuse2t64", "fuse3", "python3", "mesa-vulkan-drivers", "vulkan-tools")

STEPS = [
    "uname -a; head -2 /etc/os-release; nproc; free -g; df -h / /data /tmp | tail -3",
    "grep -E 'CapEff|Seccomp|NoNewPrivs' /proc/self/status; ls -l /dev/fuse /dev/kvm 2>&1",
    "mkdir -p /tmp/p/l /tmp/p/u /tmp/p/w /tmp/p/m && mount -t overlay overlay -o lowerdir=/tmp/p/l,upperdir=/tmp/p/u,workdir=/tmp/p/w /tmp/p/m && echo overlay-root-ok",
    "unshare -Urm sh -c 'mkdir -p /tmp/o/l /tmp/o/u /tmp/o/w /tmp/o/m && mount -t overlay overlay -o lowerdir=/tmp/o/l,upperdir=/tmp/o/u,workdir=/tmp/o/w /tmp/o/m && echo overlay-userns-ok'",
    "vulkaninfo --summary 2>&1 | grep -E 'deviceName|driverName' | head -4",
    "ls -la /data | head",
    # 本体：0.13.3 を GitHub の公開の置き場から（無ければ取る）
    "cd /data && [ -f x86sim-0.13.3-x86_64.AppImage ] || curl -fsSL -o x86sim-0.13.3-x86_64.AppImage https://github.com/x86sim/x86sim/releases/download/v0.13.3/x86sim-0.13.3-x86_64.AppImage; ls -la /data/*.AppImage; file /data/x86sim-0.13.3-x86_64.AppImage",
    "cd /tmp && cp /data/x86sim-0.13.3-x86_64.AppImage x.AppImage && chmod +x x.AppImage && ./x.AppImage --appimage-extract >/dev/null 2>&1; ls squashfs-root | head -20",
    "cd /tmp/squashfs-root && timeout 120 ./AppRun x86sim --help 2>&1 | head -40",
    "cd /tmp/squashfs-root && timeout 180 ./AppRun x86sim doctor 2>&1 | tail -40",
    "cd /tmp/squashfs-root && timeout 120 ./AppRun x86sim gpu list 2>&1 | head -10",
]

def main():
    t0 = time.time(); out = []
    sb = modal.Sandbox.create(app=app, image=image, volumes={"/data": vol}, cpu=4, memory=8192, timeout=1500,
                              runtime="vm")
    out.append(f"sandbox {sb.object_id} 起動 {time.time()-t0:.0f}s")
    try:
        for s in STEPS:
            p = sb.exec("bash", "-c", s, timeout=600)
            p.wait()
            text = (p.stdout.read() + p.stderr.read()).strip()
            out.append(f"$ {s}\n(exit {p.returncode}) {time.time()-t0:.0f}s\n{text[-3000:]}\n")
            print(out[-1], flush=True)
    finally:
        sb.terminate()
    out.append(f"合計 {time.time()-t0:.0f}s")
    open("x86sim_vm_check.log", "w", encoding="utf-8").write("\n".join(out))

if __name__ == "__main__":
    main()
