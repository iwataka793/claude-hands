# claude-hands：決めた時刻から、PC の有線 LAN へ起こす合図（マジックパケット）を間をあけて送る（Pythonista）。
# 使い方：pythonista3://claude-hands/wol_sched.py?action=run&root=icloud&argv=HH:MM:SS&argv=秒数&argv=間の秒数
# 記録は同じフォルダの wol-log.txt（PC が iCloud Drive で読む）。送っている間は画面を消さない（消えると止まる）。
import socket, sys, os, time, datetime
try:
    import console
    console.set_idle_timer_disabled(True)
except Exception:
    console = None

MAC = '6C1FF75A2B27'
TARGETS = [('100.64.3.255', 9), ('100.64.3.255', 7), ('100.64.1.15', 9), ('100.64.1.15', 7)]
LOG = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'wol-log.txt')

def log(m):
    line = datetime.datetime.now().strftime('%H:%M:%S') + ' ' + m
    print(line)
    with open(LOG, 'a') as f:
        f.write(line + '\n')

def main():
    hh, mm, ss = [int(x) for x in sys.argv[1].split(':')]
    dur = int(sys.argv[2]) if len(sys.argv) > 2 else 600
    iv = int(sys.argv[3]) if len(sys.argv) > 3 else 30
    now = datetime.datetime.now()
    start = now.replace(hour=hh, minute=mm, second=ss, microsecond=0)
    pkt = bytes.fromhex('FF' * 6 + MAC * 16)
    log('ready start=%s dur=%d iv=%d' % (start.strftime('%H:%M:%S'), dur, iv))
    while datetime.datetime.now() < start:
        time.sleep(1)
    end = start + datetime.timedelta(seconds=dur)
    n = 0
    while datetime.datetime.now() < end:
        n += 1
        res = []
        for host, port in TARGETS:
            s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
            s.setsockopt(socket.SOL_SOCKET, socket.SO_BROADCAST, 1)
            try:
                s.sendto(pkt, (host, port))
                res.append('%s:%d ok' % (host, port))
            except Exception as e:
                res.append('%s:%d %s' % (host, port, e))
            finally:
                s.close()
        log('send %d %s' % (n, ' / '.join(res)))
        time.sleep(iv)
    log('done %d sends' % n)

try:
    main()
finally:
    if console:
        console.set_idle_timer_disabled(False)
