// Package apple は、PC の Apple のサービス（AppleMobileDeviceProcess）が Wi-Fi の iPhone を見失ったときに
// 起動し直す（2026-12-24。カオル「なおしておきましょうか」）。
//
// 起きること（2026-12-07・12-24 に実機で確かめた）：iPhone は同じ Wi-Fi にいて同期の口（62078）も開いているのに、
// サービスの一覧が空のまま戻らない。サービスが動きっぱなしの間に、PC のスリープや iPhone の Wi-Fi の入り切りがあると起きる。
// 「Appleデバイス」を開くだけでは直らず、サービスを止めてから開くと 6 秒で一覧に出た（12-24 18:10）。
//
// 守り：一覧が空で、**家の LAN で iPhone の返事を確かめたときだけ**起動し直す。返事が無い（画面が消えている・家にいない）なら何もしない。
package apple

import (
	"bytes"
	"context"
	"encoding/binary"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	service  = "_apple-mobdev2._tcp.local"
	syncPort = "62078" // iPhone の同期の口（usbmux の Wi-Fi が使う）
)

// query：mDNS の「だれかいますか」（PTR）。返事は聞いた口へ直接もらう（QU）
func query() []byte {
	b := []byte{0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, l := range strings.Split(service, ".") {
		b = append(b, byte(len(l)))
		b = append(b, l...)
	}
	b = append(b, 0)
	b = binary.BigEndian.AppendUint16(b, 12)     // PTR
	b = binary.BigEndian.AppendUint16(b, 0x8001) // IN・直接の返事
	return b
}

// isReply：iPhone の同期の口の名前が入った、mDNS の返事か（自分やほかの PC の質問は数えない）
func isReply(b []byte) bool {
	return len(b) > 12 && b[2]&0x80 != 0 && binary.BigEndian.Uint16(b[6:8]) > 0 && bytes.Contains(b, []byte("_apple-mobdev2"))
}

// localIPs：動いているネットの口の IPv4
func localIPs() []net.IP {
	var out []net.IP
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || i.Flags&net.FlagMulticast == 0 {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLinkLocalUnicast() {
				out = append(out, n.IP.To4())
			}
		}
	}
	return out
}

// OnLAN は、家の LAN で iPhone が返事をするか（mDNS で名乗り、同期の口も開いている）。長くても wait＋1 秒
func OnLAN(ctx context.Context, wait time.Duration) bool {
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	found := make(chan struct{}, 1)
	var wg sync.WaitGroup
	for _, ip := range localIPs() {
		c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ip})
		if err != nil {
			continue
		}
		wg.Add(2)
		go func() { // 答え損ねがあるので 0.6 秒おきに聞き直す
			defer wg.Done()
			for ctx.Err() == nil {
				_, _ = c.WriteToUDP(query(), &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353})
				select {
				case <-ctx.Done():
				case <-time.After(600 * time.Millisecond):
				}
			}
			_ = c.Close()
		}()
		go func() {
			defer wg.Done()
			buf := make([]byte, 9000)
			tried := map[string]bool{}
			for {
				n, from, err := c.ReadFromUDP(buf)
				if err != nil {
					return
				}
				if !isReply(buf[:n]) || tried[from.IP.String()] {
					continue
				}
				tried[from.IP.String()] = true
				t, err := net.DialTimeout("tcp", net.JoinHostPort(from.IP.String(), syncPort), time.Second)
				if err != nil {
					delete(tried, from.IP.String())
					continue
				}
				_ = t.Close()
				select {
				case found <- struct{}{}:
				default:
				}
				cancel()
				return
			}
		}()
	}
	wg.Wait()
	select {
	case <-found:
		return true
	default:
		return false
	}
}

// Relister は「一覧が空」のときの手当て。試験のために、外に触る所は差し替えられる
type Relister struct {
	OnLAN   func(context.Context) bool  // LAN に iPhone がいるか
	Restart func(context.Context) error // サービスを起動し直す
	Listed  func() bool                 // 一覧に出たか
	Every   time.Duration               // 続けて起動し直さない間（直らないときに繰り返さない）
	Wait    time.Duration               // 一覧に出るのを待つ長さ
	Poll    time.Duration

	last time.Time
}

// Result は手当ての結果
type Result int

const (
	NotOnLAN  Result = iota // LAN に iPhone の返事が無い（起動し直していない）
	TooSoon                 // 少し前に起動し直したばかり（起動し直していない）
	Fixed                   // 起動し直して、一覧に出た
	NotFixed                // 起動し直したが、一覧に出ない
	CantStart               // 起動し直せなかった
)

// Try は、必要なときだけサービスを起動し直す
func (r *Relister) Try(ctx context.Context) (Result, error) {
	if !r.last.IsZero() && time.Since(r.last) < r.Every {
		return TooSoon, nil
	}
	if !r.OnLAN(ctx) {
		return NotOnLAN, nil
	}
	if r.Listed() { // 聞いている間に出てきた
		return Fixed, nil
	}
	r.last = time.Now()
	if err := r.Restart(ctx); err != nil {
		return CantStart, err
	}
	end := time.Now().Add(r.Wait)
	for time.Now().Before(end) {
		select {
		case <-ctx.Done():
			return NotFixed, ctx.Err()
		case <-time.After(r.Poll):
		}
		if r.Listed() {
			return Fixed, nil
		}
	}
	return NotFixed, nil
}
