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
	"bytes"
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
	"iphone_app": true, "iphone_clipboard": true, "iphone_do": true, "iphone_wait": true, "iphone_elements": true,
	"iphone_info": true, "iphone_logs": true, "iphone_backup": true,
	"iphone_autolock": true, // hands done・start が、作業の間「なし」にした自動ロックを戻す（autolock.go。2026-12-07）
	"iphone_screenshot": true, // COMPARE（PC と iPhone の画面を並べる。常駐役が画像を受け取る）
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
	// Forward：もう 1 つの iPhone の拡張機能（札を持っていない方）が、ふつうの呼び出しをそのまま回してきたもの。
	// 台本の決まり（linkTools・why を外す）は使わず、ふつうの呼び出しと同じに動かす
	Forward bool `json:"forward,omitempty"`
}

type linkImg struct {
	Data []byte `json:"data"`
	MIME string `json:"mime"`
}

type linkRes struct {
	OK     bool      `json:"ok"`
	Text   string    `json:"text"`
	Images []linkImg `json:"images,omitempty"`
}

func linkPath(stateDir string) string { return filepath.Join(stateDir, "link.json") }

// onHold：iPhone の札を取ったときに呼ぶ（連動の口の控えを書き直す）
var onHold func()

// startLink：受け口を開く。失敗しても道具は動く（台本から iPhone を使えないだけ）
func startLink(s *mcp.Server, stateDir string) {
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := s.Connect(ctx, st, nil)
	if err != nil {
		slog.Warn("link server", "error", err)
		return
	}
	linkSession = ss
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
	lf := linkFile{Port: ln.Addr().(*net.TCPAddr).Port, Key: key, PID: selfPID, Version: version}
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
	q.Tool, q.Args = toDo(q.Tool, q.Args) // 前の名前（iphone_tap_text など）で書いた台本も動くように
	if !q.Forward && !linkTools[q.Tool] {
		return linkRes{Text: fmt.Sprintf("%s は台本では使えません（使える iPhone の道具：アプリ・クリップボード・押す・打つ・待つ・読む・画面・バックアップなど）", q.Tool)}
	}
	args := map[string]any{}
	for k, v := range q.Args {
		if k == "why" && !q.Forward {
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
	var imgs []linkImg
	for _, c := range res.Content {
		switch x := c.(type) {
		case *mcp.TextContent:
			ts = append(ts, x.Text)
		case *mcp.ImageContent:
			imgs = append(imgs, linkImg{Data: x.Data, MIME: x.MIMEType})
		}
	}
	return linkRes{OK: !res.IsError, Text: strings.Join(ts, "\n"), Images: imgs}
}

// selfPID：自分（試験では変える）
var selfPID = os.Getpid()

// linkSession：連動の口のつなぎ（回してきた頼みをもう一度回さないため）
var linkSession *mcp.ServerSession

// busyMsg：device.go の Ensure が、もう 1 つの拡張機能が札を持っているときに返す文
const busyMsg = "別の iPhone の道具"

// forwardMiddleware：札を持っていない方に来た呼び出しは、札を持っている方の連動の口へ回す（2026-11-29）。
// Claude デスクトップは iPhone の拡張機能を 2 つ動かすことがあり（同じ Claude.exe の下。起動が 2 回並ぶ件）、
// 片方が iPhone を持つと、もう片方の会話から最大 30 分 iPhone を使えなかった。
func forwardMiddleware(stateDir string) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			res, err := next(ctx, method, req)
			if method != "tools/call" || err != nil {
				return res, err
			}
			r, ok := res.(*mcp.CallToolResult)
			if !ok || r == nil || !r.IsError || len(r.Content) == 0 {
				return res, err
			}
			if t, ok := r.Content[0].(*mcp.TextContent); !ok || !strings.Contains(t.Text, busyMsg) {
				return res, err
			}
			if linkSession != nil && req.GetSession() == linkSession {
				return res, err // 回してきたものは、もう回さない
			}
			p, ok := req.GetParams().(*mcp.CallToolParamsRaw)
			if !ok {
				return res, err
			}
			var args map[string]any
			_ = json.Unmarshal(p.Arguments, &args)
			fr, ferr := forwardCall(ctx, stateDir, p.Name, args)
			if ferr != nil {
				slog.Warn("forward", "error", ferr)
				return res, err
			}
			out := &mcp.CallToolResult{IsError: !fr.OK}
			for _, im := range fr.Images {
				out.Content = append(out.Content, &mcp.ImageContent{Data: im.Data, MIMEType: im.MIME})
			}
			out.Content = append(out.Content, &mcp.TextContent{Text: fr.Text + "\n（iPhone を持っているもう 1 つの iPhone の拡張機能に頼んだ）"})
			return out, nil
		}
	}
}

func forwardCall(ctx context.Context, stateDir, tool string, args map[string]any) (linkRes, error) {
	b, err := os.ReadFile(linkPath(stateDir))
	if err != nil {
		return linkRes{}, err
	}
	var lf linkFile
	if err := json.Unmarshal(b, &lf); err != nil || lf.Port == 0 {
		return linkRes{}, fmt.Errorf("link.json が読めない")
	}
	if lf.PID == selfPID {
		return linkRes{}, fmt.Errorf("link.json は自分（札を持った方がまだ書いていない）")
	}
	body, _ := json.Marshal(linkReq{Tool: tool, Args: args, Forward: true})
	req, _ := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("http://127.0.0.1:%d/call", lf.Port), bytes.NewReader(body))
	req.Header.Set("X-Hands-Key", lf.Key)
	cl := &http.Client{Timeout: 130 * time.Second}
	res, err := cl.Do(req)
	if err != nil {
		return linkRes{}, err
	}
	defer res.Body.Close()
	var r linkRes
	if res.StatusCode != 200 {
		return linkRes{}, fmt.Errorf("連動の口：%d", res.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(&r); err != nil {
		return linkRes{}, err
	}
	return r, nil
}
