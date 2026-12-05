# x86sim が Modal の中で動くかを見るだけ(GPU なし)。
# 使い方(PC): python -m modal run x86sim_check.py
import modal

app = modal.App("x86sim-check")
vol = modal.Volume.from_name("x86sim", create_if_missing=True)
image = (
    modal.Image.from_registry("ubuntu:24.04", add_python="3.12")
    .apt_install("curl", "ca-certificates", "file", "util-linux", "squashfs-tools", "libfuse2t64", "fuse3")
)


def sh(cmd, timeout=600):
    import subprocess
    p = subprocess.run(cmd, shell=True, capture_output=True, text=True, timeout=timeout)
    out = (p.stdout + p.stderr).strip()
    return f"$ {cmd}\n(exit {p.returncode})\n{out[-4000:]}\n"


@app.function(image=image, volumes={"/data": vol}, timeout=1800, cpu=4, memory=8192)
def check():
    import json, os, urllib.request
    log = []
    log.append(sh("uname -a; cat /etc/os-release | head -2; ldd --version | head -1; nproc; free -g; df -h / /data /tmp"))
    log.append(sh("dmesg 2>&1 | head -3; cat /proc/version"))
    log.append(sh("grep -E 'NoNewPrivs|CapEff|Seccomp' /proc/self/status"))
    log.append(sh("unshare -Ur id 2>&1; unshare -Urm sh -c 'mkdir -p /tmp/o/l /tmp/o/u /tmp/o/w /tmp/o/m && mount -t overlay overlay -o lowerdir=/tmp/o/l,upperdir=/tmp/o/u,workdir=/tmp/o/w /tmp/o/m && echo overlay-userns-ok' 2>&1"))
    log.append(sh("mkdir -p /tmp/p/l /tmp/p/u /tmp/p/w /tmp/p/m && mount -t overlay overlay -o lowerdir=/tmp/p/l,upperdir=/tmp/p/u,workdir=/tmp/p/w /tmp/p/m && echo overlay-root-ok"))
    rel = json.load(urllib.request.urlopen("https://api.github.com/repos/x86sim/x86sim/releases/latest"))
    log.append("release " + rel["tag_name"] + " " + rel.get("published_at", ""))
    assets = [a for a in rel["assets"] if a["name"].endswith("x86_64.AppImage")]
    log.append("assets " + ", ".join(a["name"] + " " + str(a["size"]) for a in rel["assets"]))
    if not assets:
        return "\n".join(log)
    a = assets[0]
    dst = "/data/" + a["name"]
    if not os.path.exists(dst):
        log.append(sh(f"curl -sSL -o {dst}.part '{a['browser_download_url']}' && mv {dst}.part {dst}", 1200))
        vol.commit()
    log.append(sh(f"ls -la /data; file {dst}"))
    log.append(sh(f"cd /tmp && cp {dst} x.AppImage && chmod +x x.AppImage && ./x.AppImage --appimage-extract >/dev/null 2>&1; ls squashfs-root | head -30"))
    log.append(sh("cd /tmp/squashfs-root && (./AppRun aot status 2>&1 | head -60)", 300))
    log.append(sh("cd /tmp/squashfs-root && (./AppRun aot sim status 2>&1 | head -40)", 300))
    log.append(sh("cd /tmp/squashfs-root && (timeout 120 ./AppRun aot config 2>&1 | head -40)", 300))
    log.append(sh("cd /tmp/squashfs-root && ls usr; ls usr/lib | head -40; ls usr/libexec 2>/dev/null | head -40"))
    log.append(sh("cd /tmp/squashfs-root && grep -rIl -m1 -i 'overlay' usr 2>/dev/null | head -10"))
    log.append(sh("cd /tmp/squashfs-root && (./AppRun aot --help 2>&1 | head -40)", 120))
    log.append(sh("cd /tmp/squashfs-root && ls usr/bin 2>/dev/null | head -40; find . -maxdepth 3 -iname '*doctor*' -o -maxdepth 3 -iname '*check*' | head"))
    return "\n".join(log)


@app.local_entrypoint()
def main():
    text = check.remote()
    open("x86sim_check.log", "w", encoding="utf-8").write(text)
    print(text)
