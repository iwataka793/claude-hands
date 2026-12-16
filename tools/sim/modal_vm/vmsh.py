# 箱の中で 1 つの命令を動かして結果を出す（調べもの用）。python vmsh.py <base64 の命令>
import modal, sys, os, base64
here = os.path.dirname(os.path.abspath(__file__))
sb = modal.Sandbox.from_id(open(os.path.join(here, "sbid.txt")).read().strip())
p = sb.exec("bash", "-c", base64.b64decode(sys.argv[1]).decode(), timeout=900); p.wait()
print((p.stdout.read() + p.stderr.read())[-12000:])
