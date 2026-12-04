// probe は、iphone-mcp に入れる前に PC で試すための小さな道具（2026-12-04〜）。
// 道具（MCP）を入れ直さずに、Claude が PC で何度でも動かして確かめる（結果はログで見る）。
//
//		probe.exe -conn auto|usb|network [-shots N] [-wda] [-mjpeg 秒] [-fps 数] [-scale 数] [-pair 場所]
//
//	 1. usbmux の一覧（USB / Network）
//	 2. 選んだ口で、トンネル（CoreDeviceProxy を使う userspace トンネル）を直接張る
//	    go-ios の TunnelManager は Network の端末を飛ばす（「張れない」とある）が、pymobiledevice3 は
//	    同じ CoreDeviceProxy で Wi-Fi でも張れた（2026-12-04）ので、TunnelManager を通さずに張る
//	 3. RSD の握手 → 画面を N 回撮って時間を測る
//	 4. -wda なら WDA を起こし、/status・/screenshot の時間、MJPEG（9100 番）の 1 秒あたりの枚数を測る。
//	    WDA は USE_IP をトンネルの住所にして起こし、家の Wi-Fi からは 8100・9100 番に届かないことも確かめる
//
// 端末の識別番号は出さない（公開 repo に入れないもの）。
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	ios "github.com/danielpaulus/go-ios/ios"
	"github.com/danielpaulus/go-ios/ios/installationproxy"
	"github.com/danielpaulus/go-ios/ios/instruments"
	"github.com/danielpaulus/go-ios/ios/testmanagerd"
	"github.com/danielpaulus/go-ios/ios/tunnel"
)

var t0 = time.Now()

func say(f string, a ...any) {
	fmt.Printf("[%6.1fs] %s\n", time.Since(t0).Seconds(), fmt.Sprintf(f, a...))
}

func mask(s string) string {
	if len(s) < 6 {
		return "…"
	}
	return s[:4] + "…"
}

func main() {
	conn := flag.String("conn", "auto", "auto|usb|network")
	shots := flag.Int("shots", 3, "画面を撮る回数")
	useWDA := flag.Bool("wda", false, "WDA も試す")
	mj := flag.Int("mjpeg", 10, "MJPEG を読む秒数（-wda のとき）")
	fps := flag.Int("fps", 30, "MJPEG の 1 秒あたりの枚数（WDA の設定）")
	scale := flag.Int("scale", 50, "MJPEG の大きさ（%）")
	quality := flag.Int("quality", 50, "MJPEG の画質（%）")
	pairDir := flag.String("pair", "", "（使わない。互換のため）")
	wdaTest := flag.String("wdatest", "../WebDriverAgentRunner", "WDA のテスト本体の名前")
	watch := flag.Int("watch", 0, "トンネルを張ったまま見張る秒数")
	port := flag.Int("port", 60305, "トンネルの PC 側の口（道具の 60205 とぶつからないように）")
	flag.Parse()
	_ = pairDir

	list, err := ios.ListDevices()
	if err != nil {
		say("一覧を取れない：%v", err)
		os.Exit(1)
	}
	var pick *ios.DeviceEntry
	for i, d := range list.DeviceList {
		ct := d.Properties.ConnectionType
		say("端末 %d：%s（%s）", i, ct, mask(d.Properties.SerialNumber))
		want := *conn == "auto" || strings.EqualFold(*conn, ct)
		if want && (pick == nil || (*conn == "auto" && ct == "USB")) {
			dd := list.DeviceList[i]
			pick = &dd
		}
	}
	if pick == nil {
		say("選べる端末がない（-conn %s）", *conn)
		os.Exit(1)
	}
	say("使う口：%s", pick.Properties.ConnectionType)
	// GetDevice は USB を優先して選ぶので、選んだ口の DeviceID をそのまま使う
	dev, err := ios.GetDevice(pick.Properties.SerialNumber)
	if err != nil {
		say("GetDevice：%v", err)
		os.Exit(1)
	}
	say("GetDevice の口：DeviceID %d（選んだのは %d）", dev.DeviceID, pick.DeviceID)
	dev.DeviceID = pick.DeviceID
	dev.Properties.ConnectionType = pick.Properties.ConnectionType

	ts := time.Now()
	tn, err := tunnel.ConnectUserSpaceTunnelLockdown(dev, *port)
	if err != nil {
		say("トンネルを張れない（%.1f 秒）：%v", time.Since(ts).Seconds(), err)
		os.Exit(2)
	}
	defer tn.Close()
	say("トンネル OK（%.1f 秒）住所 %s RSD %d", time.Since(ts).Seconds(), mask(tn.Address), tn.RsdPort)

	d := dev
	d.UserspaceTUN = true
	d.UserspaceTUNPort = *port
	d.UserspaceTUNHost = "127.0.0.1"
	rsdSvc, err := ios.NewWithAddrPortDevice(tn.Address, tn.RsdPort, d)
	if err != nil {
		say("RSD につなげない：%v", err)
		os.Exit(3)
	}
	provider, err := rsdSvc.Handshake()
	rsdSvc.Close()
	if err != nil {
		say("RSD の握手に失敗：%v", err)
		os.Exit(3)
	}
	rd, err := ios.GetDeviceWithAddress(dev.Properties.SerialNumber, tn.Address, provider)
	if err != nil {
		say("トンネル経由の端末を作れない：%v", err)
		os.Exit(3)
	}
	rd.UserspaceTUN, rd.UserspaceTUNPort, rd.UserspaceTUNHost = true, *port, "127.0.0.1"
	rd.DeviceID = pick.DeviceID
	say("RSD OK")

	for i := 0; i < *shots; i++ {
		ts := time.Now()
		svc, err := instruments.NewScreenshotService(rd)
		if err != nil {
			say("画面 %d：サービスを開けない：%v", i+1, err)
			continue
		}
		png, err := svc.TakeScreenshot()
		svc.Close()
		if err != nil {
			say("画面 %d：撮れない：%v", i+1, err)
			continue
		}
		say("画面 %d：%d KB・%.2f 秒", i+1, len(png)/1024, time.Since(ts).Seconds())
		if i == 0 {
			_ = os.WriteFile("probe-shot.png", png, 0o644)
		}
	}

	// -watch：トンネルを張ったまま、一覧に見えるか・画面が撮れるかを 5 秒ごとに記録する
	// （Wi-Fi だけのとき、画面が消えると一覧から消えたり戻ったりした。そのときトンネルも切れるのかを見る）
	if *watch > 0 {
		end := time.Now().Add(time.Duration(*watch) * time.Second)
		for time.Now().Before(end) {
			seen := "なし"
			if l, err := ios.ListDevices(); err == nil {
				for _, d := range l.DeviceList {
					if d.DeviceID == pick.DeviceID {
						seen = "見える"
					}
				}
			}
			ts := time.Now()
			res := ""
			if svc, err := instruments.NewScreenshotService(rd); err != nil {
				res = "開けない：" + err.Error()
			} else {
				png, err := svc.TakeScreenshot()
				svc.Close()
				if err != nil {
					res = "撮れない：" + err.Error()
				} else {
					res = fmt.Sprintf("%d KB", len(png)/1024)
				}
			}
			if len(res) > 120 {
				res = res[:120]
			}
			say("見張り：一覧 %s・画面 %s（%.1f 秒）", seen, res, time.Since(ts).Seconds())
			time.Sleep(5 * time.Second)
		}
	}

	if !*useWDA {
		say("おわり")
		return
	}
	probeWDA(dev, rd, *wdaTest, *mj, *fps, *scale, *quality)
	say("おわり")
}

func probeWDA(dev, rd ios.DeviceEntry, test string, mjSec, fps, scale, quality int) {
	ic, err := installationproxy.New(dev)
	if err != nil {
		say("アプリの一覧：%v", err)
		return
	}
	apps, err := ic.BrowseUserApps()
	ic.Close()
	if err != nil {
		say("アプリの一覧：%v", err)
		return
	}
	bundle := ""
	for _, a := range apps {
		if strings.Contains(a.CFBundleIdentifier(), "WebDriverAgentRunner") {
			bundle = a.CFBundleIdentifier()
		}
	}
	if bundle == "" {
		say("WDA が入っていない")
		return
	}
	say("WDA あり")

	dial := func(port int) (net.Conn, error) {
		c, err := ios.ConnectTUNDevice(rd.Address, port, rd)
		if err != nil {
			return nil, err
		}
		return c, nil
	}
	hc := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{
		DialContext:       func(ctx context.Context, n, a string) (net.Conn, error) { return dial(8100) },
		DisableKeepAlives: true,
	}}
	call := func(method, path string, body any) ([]byte, error) {
		var rdr io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rdr = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, "http://wda"+path, rdr)
		req.Header.Set("Content-Type", "application/json")
		res, err := hc.Do(req)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.StatusCode >= 300 {
			return b, fmt.Errorf("%d %.200s", res.StatusCode, b)
		}
		return b, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ended := make(chan error, 1)
	ts := time.Now()
	go func() {
		_, err := testmanagerd.RunTestWithConfig(ctx, testmanagerd.TestConfig{
			BundleId:           bundle,
			TestRunnerBundleId: bundle,
			XctestConfigName:   test,
			Env:                map[string]any{"USE_IP": rd.Address},
			Device:             rd,
			Listener:           testmanagerd.NewTestListener(io.Discard, io.Discard, os.TempDir()),
		})
		ended <- err
	}()
	var st []byte
	for {
		st, err = call("GET", "/status", nil)
		if err == nil {
			break
		}
		select {
		case e := <-ended:
			say("WDA が止まった：%v", e)
			return
		case <-time.After(time.Second):
		}
		if time.Since(ts) > 60*time.Second {
			say("WDA が返事をしない（60 秒）：%v", err)
			return
		}
	}
	say("WDA OK（%.1f 秒）", time.Since(ts).Seconds())
	defer func() {
		_, err := call("GET", "/wda/shutdown", nil)
		say("WDA を止めた（%v）", err)
	}()

	var s struct {
		Value struct {
			IOS struct {
				IP string `json:"ip"`
			} `json:"ios"`
		} `json:"value"`
	}
	_ = json.Unmarshal(st, &s)
	wifiIP := s.Value.IOS.IP

	for i := 0; i < 3; i++ {
		ts := time.Now()
		b, err := call("GET", "/screenshot", nil)
		say("WDA の画面 %d：%d KB・%.2f 秒 %v", i+1, len(b)/1024, time.Since(ts).Seconds(), errText(err))
	}

	sb, err := call("POST", "/session", map[string]any{"capabilities": map[string]any{"alwaysMatch": map[string]any{}}})
	if err != nil {
		say("セッション：%v", err)
		return
	}
	var ss struct {
		SessionID string `json:"sessionId"`
		Value     struct {
			SessionID string `json:"sessionId"`
		} `json:"value"`
	}
	_ = json.Unmarshal(sb, &ss)
	sid := ss.SessionID
	if sid == "" {
		sid = ss.Value.SessionID
	}
	_, err = call("POST", "/session/"+sid+"/appium/settings", map[string]any{"settings": map[string]any{
		"mjpegServerFramerate":         fps,
		"mjpegScalingFactor":           scale,
		"mjpegServerScreenshotQuality": quality,
	}})
	say("MJPEG の設定（%d 枚/秒・%d%%・画質 %d）：%v", fps, scale, quality, errText(err))

	c, err := dial(9100)
	if err != nil {
		say("MJPEG（9100）につなげない：%v", err)
	} else {
		_, _ = c.Write([]byte("GET / HTTP/1.1\r\nHost: wda\r\n\r\n"))
		_ = c.SetReadDeadline(time.Now().Add(time.Duration(mjSec+5) * time.Second))
		r := bufio.NewReaderSize(c, 1<<20)
		frames, bytesN := 0, 0
		var first time.Time
		end := time.Now().Add(time.Duration(mjSec) * time.Second)
		buf := make([]byte, 64*1024)
		var acc []byte
		for time.Now().Before(end) {
			n, err := r.Read(buf)
			if n > 0 {
				bytesN += n
				acc = append(acc, buf[:n]...)
				for {
					i := bytes.Index(acc, []byte("\xff\xd8"))
					if i < 0 {
						if len(acc) > 2 {
							acc = acc[len(acc)-2:]
						}
						break
					}
					if first.IsZero() {
						first = time.Now()
					}
					frames++
					acc = acc[i+2:]
				}
			}
			if err != nil {
				say("MJPEG を読む途中で：%v", err)
				break
			}
		}
		c.Close()
		sec := time.Since(first).Seconds()
		if frames > 1 && sec > 0 {
			say("MJPEG：%d 枚・%.1f 秒・%.1f 枚/秒・%d KB/秒", frames, sec, float64(frames-1)/sec, int(float64(bytesN)/sec/1024))
		} else {
			say("MJPEG：%d 枚（%d バイト）", frames, bytesN)
		}
	}

	// 家の Wi-Fi から届かないか（届いたら困る）
	if wifiIP != "" {
		for _, p := range []int{8100, 9100} {
			c, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", wifiIP, p), 3*time.Second)
			if err == nil {
				c.Close()
				say("注意：家の Wi-Fi から %d 番に届いた", p)
			} else {
				say("家の Wi-Fi から %d 番：届かない（よい）", p)
			}
		}
	} else {
		say("WDA が Wi-Fi の住所を返さなかった（届くかは試せない）")
	}
	_, _ = call("DELETE", "/session/"+sid, nil)
}

func errText(err error) string {
	if err == nil {
		return "OK"
	}
	return err.Error()
}
