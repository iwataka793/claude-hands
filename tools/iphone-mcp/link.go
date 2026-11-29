package main

// 連動の口（8 番。docs/LINK-DESIGN.md の 3「RECIPE」）：PC の常駐役の台本（RECIPE）から iPhone の手を動かすための、
// PC の中だけの受け口。iPhone との接続はこの拡張機能が持ったまま（常駐役に移さない。2026-11-29 に起き直しの記録を見て決めた）。
//
//   - 127.0.0.1 の空いている番号で待ち、番号と合言葉を %USERPROFILE%\devkit\iphone-mcp\link.json に書く
//     （この場所は箱から見えない。合言葉が無いと受け付けない）
//   - 受けた呼び出しは、この拡張機能の中で、ふつうの道具の呼び出しと同じ道（スイッチ・TIMELINE）を通す（同じ MCP サーバーにつなぐ）
//   - why は外す（台本ではカオルの許可の窓を出さない。スイッチが足りなければ止まる）
//   - 使える道具は linkTools だけ（入れ替え・位置・ページの JavaScript・ファイルを書く・画面の画像は無し）
//   - 拡張機能が 2 つ動いていたら、あとから起きた方が link.json を書く（どちらも同じ iPhone を同じ決まりで動かす）

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// 台本から使える iPhone の道具
var linkTools = map[string]bool{
	"iphone_app": true, "iphone_clipboard": true, "iphone_tap_text": true, "iphone_tap": true, "iphone_swipe": true,
	"iphone_type": true, "iphone_button": true, "iphone_wait": true, "iphone_scroll_to": true, "iphone_elements": true,
	"iphone_info": true, "iphone_alert": true, "iphone_steps": true, "iphone_logs": true, "iphone_backup": true,
}

type linkFile struct {
	Port    int    `json:"port"`
	Key     string `json:"key"`
	PID     int    `json:"pid"`
	Version string `json:"version"`
}

type linkReq struct {
	Tool string         `json:"tool"`
	Args map[string]any `json:"args"`
}

type linkRes struct {
	OK   bool   `json:"ok"`
	Text string `json:"text"`
}

func linkPath(stateDir string) string { return filepath.Join(stateDir, "link.json") }

// onHold：iPhone の札を取ったときに呼ぶ（連動の口の控えを書き直す）
var onHold func()

// startLink：受け口を開く。失敗しても道具は動く（台本から iPhone を使えないだけ）
func startLink(s *mcp.Server, stateDir string) {
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := s.Connect(ctx, st, nil); err != nil {
		slog.Warn("link server", "error", err)
		return
	}
	cl := mcp.NewClient(&mcp.Implementation{Name: "hands-recipe", Version: version}, nil)
	cs, err := cl.Connect(ctx, ct, nil)
	if err != nil {
		slog.Warn("link client", "error", err)
		return
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		slog.Warn("link listen", "error", err)
		return
	}
	kb := make([]byte, 32)
	_, _ = rand.Read(kb)
	key := hex.EncodeToString(kb)
	lf := linkFile{Port: ln.Addr().(*net.TCPAddr).Port, Key: key, PID: os.Getpid(), Version: version}
	b, _ := json.Marshal(lf)
	// link.json を書くのは、起きたときと、iPhone の札（device.go の holdPort）を取ったとき。
	// 拡張機能が 2 つ動いていると、札を持っていない方に台本が届き、札を取れずに止まった（2026-11-29）→ 札を持った方が書き直す
	writeLink := func() {
		if err := os.WriteFile(linkPath(stateDir), b, 0o600); err != nil {
			slog.Warn("link file", "error", err)
		}
	}
	writeLink()
	onHold = writeLink
	slog.Info("link", "port", lf.Port)
	mux := http.NewServeMux()
	mux.HandleFunc("/call", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if r.Method != http.MethodPost || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Hands-Key")), []byte(key)) != 1 {
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(linkRes{Text: "合言葉が合いません"})
			return
		}
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		var q linkReq
		if err := json.Unmarshal(body, &q); err != nil {
			_ = json.NewEncoder(w).Encode(linkRes{Text: "頼みの形が違います：" + err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(linkCall(r.Context(), cs, q))
	})
	go func() { _ = http.Serve(ln, mux) }()
}

// linkCall：台本の 1 手を、ふつうの呼び出しと同じ道で動かす
func linkCall(ctx context.Context, cs *mcp.ClientSession, q linkReq) linkRes {
	if !linkTools[q.Tool] {
		return linkRes{Text: fmt.Sprintf("%s は台本では使えません（使える iPhone の道具：アプリ・クリップボード・押す・打つ・待つ・読む・バックアップなど）", q.Tool)}
	}
	args := map[string]any{}
	for k, v := range q.Args {
		if k == "why" {
			continue // 台本ではカオルの許可の窓を出さない
		}
		args[k] = v
	}
	ctx, cancel := context.WithTimeout(ctx, 110*time.Second)
	defer cancel()
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: q.Tool, Arguments: args})
	if err != nil {
		return linkRes{Text: err.Error()}
	}
	var ts []string
	imgs := 0
	for _, c := range res.Content {
		switch x := c.(type) {
		case *mcp.TextContent:
			ts = append(ts, x.Text)
		case *mcp.ImageContent:
			imgs++
		}
	}
	if imgs > 0 {
		ts = append(ts, fmt.Sprintf("（画面 %d 枚は台本では返さない。前後の画面は devkit\\hands\\iphone-shots に残る）", imgs))
	}
	return linkRes{OK: !res.IsError, Text: strings.Join(ts, "\n")}
}
