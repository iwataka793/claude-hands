package main

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeChrome：Chrome の自動接続のまね。release が閉じられるまで返事（handshake）をしない（＝確認が出ている間）。
// close(deny) なら返事をせずに切る（［キャンセル］）
func fakeChrome(t *testing.T, release, deny chan struct{}) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		req, err := http.ReadRequest(bufio.NewReader(c))
		if err != nil {
			c.Close()
			return
		}
		select {
		case <-release:
		case <-deny:
			c.Close()
			return
		}
		h := sha1.Sum([]byte(req.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		_, _ = c.Write([]byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " +
			base64.StdEncoding.EncodeToString(h[:]) + "\r\n\r\n"))
	}()
	return "ws://" + ln.Addr().String() + "/devtools/browser/x"
}

func answerSoon(t *testing.T, ans string, after func()) {
	go func() {
		f := filepath.Join(requestDir(), consentKind+".txt")
		for i := 0; i < 100; i++ { // 頼みが置かれるのを待つ（窓のまね）
			if b, err := os.ReadFile(f); err == nil {
				var r askRequest
				if json.Unmarshal(b, &r) != nil || r.Kind != consentKind || !strings.Contains(r.Why, "テストの説明") {
					t.Errorf("頼みの中身：%s", b)
				}
				os.Remove(f)
				b, _ = json.Marshal(askAnswer{Answer: ans, At: time.Now()})
				_ = os.WriteFile(filepath.Join(requestDir(), consentKind+".answer.json"), b, 0o644)
				if after != nil {
					after()
				}
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Errorf("頼みが置かれなかった")
	}()
}

func TestDialKaoruChromeAsksWindow(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("DEVKIT_NO_ASK", "")
	ctx := context.WithValue(context.Background(), whyKey{}, "テストの説明：カオルの Chrome で動画を探す")

	// 許可：窓が［許可する］を押す → Chrome が返事をする → つながる
	rel := make(chan struct{})
	u := fakeChrome(t, rel, make(chan struct{}))
	answerSoon(t, "allow", func() { close(rel) })
	ws, err := dialKaoruChrome(ctx, u)
	if err != nil || ws == nil {
		t.Fatalf("許可でつながらない：%v", err)
	}
	ws.Close()

	// 断る：窓が返事を書いてから［キャンセル］→ カオルが断ったと返す
	dn := make(chan struct{})
	u = fakeChrome(t, make(chan struct{}), dn)
	answerSoon(t, "deny", func() { close(dn) })
	_, err = dialKaoruChrome(ctx, u)
	var ce consentErr
	if !errors.As(err, &ce) || !strings.Contains(err.Error(), "断りました") {
		t.Fatalf("断ったのに：%v", err)
	}

	// すでに許可されている Chrome：すぐつながり、頼みは置かない
	ok := make(chan struct{})
	close(ok)
	u = fakeChrome(t, ok, make(chan struct{}))
	ws, err = dialKaoruChrome(ctx, u)
	if err != nil {
		t.Fatalf("すぐつながるはず：%v", err)
	}
	ws.Close()
	if fileExists(filepath.Join(requestDir(), consentKind+".txt")) {
		t.Fatalf("すぐつながったのに頼みを置いた")
	}
}
