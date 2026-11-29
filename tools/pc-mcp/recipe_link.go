package main

// 台本（RECIPE）の連動の手（8 番。docs/LINK-DESIGN.md の 2・3。2026-11-29 カオル「1 で行こう」）：
//
//   - iphone：iPhone の道具を 1 つ動かす {"tool":"iphone","args":{"tool":"iphone_app","args":{…}}}。
//     iPhone の拡張機能の連動の口（tools/iphone-mcp/link.go）に頼む。iPhone のスイッチ・TIMELINE はあちらの決まりのまま。
//     最後の一押し（送信・購入・ログインなど）の文字を押す手は止まる（E。押すのはカオル）
//   - icloud：iCloud Drive の Claude 用のフォルダ（Pythonista の iCloud の中の claude-hands）に文字のファイルを置く・読む。
//     {"tool":"icloud","args":{"action":"put","name":"a.py","text":"…"}}／{"action":"get","name":"out.txt","wait":20}。
//     片道 5 秒ほどで iPhone に届く（2026-11-29 に測った）。置いた台本は iPhone で
//     iphone_app url「pythonista3://claude-hands/a.py?action=run&root=icloud」で動かす（CALL）。
//     Pythonista の open() は既定が ascii なので、日本語を書く台本は encoding='utf-8' を付ける（2026-11-29 に空のファイルになった）
//   - 手の "save":"名前"：その手の返事（文字）を覚えて、あとの手の {{名前}} に入れる（前の手の結果を次の手に渡す）
//
// 守り（LINK-DESIGN.md の「守り」の 1）：ブラウザの手（ページ）から覚えた値は、iPhone では
// 「iphone_app で http(s) の URL を開く」ことにしか使えない（打ち込む・押す・ほかのアプリの URL で台本を動かす、には使わない）。
// icloud のファイルにも書かない（iPhone の台本に流れ込むため）。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// 台本から使える iPhone の道具（tools/iphone-mcp/link.go の linkTools と同じ）
// iphone_tap_text などの前の名前は、iPhone の拡張機能が iphone_do に読み替える（2026-11-29 に道具をまとめた。前の台本のため）
var recipeIPhoneTools = map[string]bool{
	"iphone_app": true, "iphone_clipboard": true, "iphone_do": true, "iphone_wait": true, "iphone_elements": true,
	"iphone_info": true, "iphone_logs": true, "iphone_backup": true,
	"iphone_tap_text": true, "iphone_tap": true, "iphone_swipe": true, "iphone_type": true, "iphone_button": true,
	"iphone_scroll_to": true, "iphone_alert": true, "iphone_steps": true,
}

var (
	icloudNameRe = regexp.MustCompile(`^[A-Za-z0-9_\-]{1,60}\.(py|txt|json|csv|md)$`)
	httpURLRe    = regexp.MustCompile(`(?i)^https?://`)
)

const (
	icloudMaxPut = 1 << 20
	icloudMaxGet = 64 << 10
)

func iphoneStateDir() string {
	if d := os.Getenv("IPHONE_MCP_STATE_DIR"); d != "" {
		return d
	}
	return filepath.Join(os.Getenv("USERPROFILE"), "devkit", "iphone-mcp")
}

// icloudDir：Claude 用のフォルダ。ここに置く・上書きするのは道 D（Claude の作業場。カオルのファイルには触らない）
func icloudDir() string {
	if d := os.Getenv("HANDS_ICLOUD_DIR"); d != "" {
		return d
	}
	return filepath.Join(os.Getenv("USERPROFILE"), "iCloudDrive", "iCloud~com~omz-software~Pythonista3", "claude-hands")
}

// checkLinkStep：保存するとき・流すときの、連動の手の決まり（中身の形）
func checkLinkStep(i int, st recipeStep) error {
	switch st.Tool {
	case "iphone":
		t, _ := st.Args["tool"].(string)
		if !recipeIPhoneTools[t] {
			return fmt.Errorf("%d 手目：iphone の tool に %q は使えません（使えるのはアプリ・クリップボード・押す・打つ・待つ・読む・バックアップなど。入れ替え・位置・ページの JavaScript・ファイルを書く・画面の画像は無し）", i+1, t)
		}
		if a, ok := st.Args["args"]; ok {
			if _, ok := a.(map[string]any); !ok {
				return fmt.Errorf("%d 手目：iphone の args は {…} で書く", i+1)
			}
		}
	case "compare":
		if u, _ := st.Args["url"].(string); !httpURLRe.MatchString(u) && !recipeParamRe.MatchString(u) {
			return fmt.Errorf("%d 手目：compare の url は http(s) の URL", i+1)
		}
	case "icloud":
		act, _ := st.Args["action"].(string)
		name, _ := st.Args["name"].(string)
		if act != "put" && act != "get" {
			return fmt.Errorf("%d 手目：icloud の action は put（置く）か get（読む）", i+1)
		}
		if !icloudNameRe.MatchString(name) && !recipeParamRe.MatchString(name) {
			return fmt.Errorf("%d 手目：icloud の name は英数字・_・- と .py .txt .json .csv .md（フォルダは作らない）", i+1)
		}
	}
	return nil
}

// iphoneFinal：iPhone の手が最後の一押し（送信・購入・ログインなど）を押そうとしているか
func iphoneFinal(tool string, args map[string]any) string {
	switch tool {
	case "iphone_tap_text":
		s, _ := args["text"].(string)
		return finalWord(s)
	case "iphone_alert":
		s, _ := args["button"].(string)
		return finalWord(s)
	case "iphone_scroll_to":
		if tap, _ := args["tap"].(bool); tap {
			s, _ := args["text"].(string)
			return finalWord(s)
		}
	case "iphone_steps", "iphone_do":
		steps, _ := args["steps"].([]any)
		for _, x := range steps {
			m, _ := x.(map[string]any)
			do, _ := m["do"].(string)
			switch do {
			case "tap_text":
				if w := iphoneFinal("iphone_tap_text", m); w != "" {
					return w
				}
			case "alert":
				if w := iphoneFinal("iphone_alert", m); w != "" {
					return w
				}
			case "scroll_to":
				if w := iphoneFinal("iphone_scroll_to", m); w != "" {
					return w
				}
			}
		}
	}
	return ""
}

// webTaintOK：ブラウザから覚えた値を使ってよい形か（iPhone は http(s) の URL を開くだけ）
func webTaintOK(st recipeStep, filled map[string]any) error {
	switch st.Tool {
	case "iphone":
		t, _ := filled["tool"].(string)
		in, _ := filled["args"].(map[string]any)
		act, _ := in["action"].(string)
		u, _ := in["url"].(string)
		if t == "iphone_app" && act == "url" && httpURLRe.MatchString(strings.TrimSpace(u)) && !strings.ContainsAny(u, " \n\r\t") {
			return nil
		}
		return fmt.Errorf("ページから覚えた値は、iPhone では http(s) の URL を開くことにしか使えません（打ち込む・押す・アプリの URL で動かすには使わない。LINK-DESIGN.md の守り）")
	case "icloud":
		return fmt.Errorf("ページから覚えた値は iCloud のファイルに書きません（iPhone の台本に流れ込むため）")
	case "compare":
		return nil // http(s) の URL を開くだけ（compareRun が確かめる）
	}
	return nil
}

// usesTainted：手の引数の {{名前}} に、ブラウザから覚えた値が入っているか
func usesTainted(args map[string]any, tainted map[string]bool) bool {
	b, _ := json.Marshal(args)
	for _, m := range recipeParamRe.FindAllStringSubmatch(string(b), -1) {
		if tainted[m[1]] {
			return true
		}
	}
	return false
}

// callLinkStep：連動の手を動かす
func (a *Agent) callLinkStep(ctx context.Context, st recipeStep, args map[string]any, runStart time.Time) Reply {
	// PC のスイッチ：オフなら動かさない（STOP で全部止まる）。iCloud に置くのは「操作も可」のときだけ
	m := a.st.Mode()
	if m == ModeOff {
		return errText("PC のスイッチがオフなので、連動の手は動かしません")
	}
	if act, _ := args["action"].(string); st.Tool == "icloud" && act == "put" && m != ModeOperate {
		return errText("iCloud に置くのは PC が「操作も可」のときだけです（いま：見るだけ）")
	}
	switch st.Tool {
	case "iphone":
		t, _ := args["tool"].(string)
		in, _ := args["args"].(map[string]any)
		if in == nil {
			in = map[string]any{}
		}
		if w := iphoneFinal(t, in); w != "" {
			return Reply{Text: fmt.Sprintf("E（最後の一押し）：iPhone で「%s」を押す手なので、台本はここで止めます。押すのはカオル", w), IsError: true, Lane: "E"}
		}
		return callIPhoneLink(ctx, t, in)
	case "icloud":
		return icloudStep(ctx, args, runStart)
	case "compare":
		u, _ := args["url"].(string)
		return a.compareRun(ctx, u)
	}
	return errText("知らない連動の手：%s", st.Tool)
}

func callIPhoneLink(ctx context.Context, tool string, args map[string]any) Reply {
	b, err := os.ReadFile(filepath.Join(iphoneStateDir(), "link.json"))
	if err != nil {
		return errText("iPhone の拡張機能の連動の口が見つかりません（Claude デスクトップで iPhone の拡張機能が動いていない・古い版。mcp-29〜）")
	}
	var lf struct {
		Port int    `json:"port"`
		Key  string `json:"key"`
	}
	if json.Unmarshal(b, &lf) != nil || lf.Port == 0 {
		return errText("iPhone の連動の口の控え（link.json）が読めません")
	}
	body, _ := json.Marshal(map[string]any{"tool": tool, "args": args})
	req, _ := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("http://127.0.0.1:%d/call", lf.Port), bytes.NewReader(body))
	req.Header.Set("X-Hands-Key", lf.Key)
	req.Header.Set("Content-Type", "application/json")
	cl := &http.Client{Timeout: 115 * time.Second}
	res, err := cl.Do(req)
	if err != nil {
		return errText("iPhone の拡張機能に届きません（Claude デスクトップが閉じている・拡張機能が起き直した直後など）：%v", err)
	}
	defer res.Body.Close()
	rb, _ := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	var r struct {
		OK     bool    `json:"ok"`
		Text   string  `json:"text"`
		Images []Image `json:"images"`
	}
	if res.StatusCode != 200 || json.Unmarshal(rb, &r) != nil {
		return errText("iPhone の連動の口の返事が変です（%d）：%s", res.StatusCode, clip(string(rb), 300))
	}
	return Reply{Text: r.Text, IsError: !r.OK, Lane: "D", Images: r.Images}
}

func icloudStep(ctx context.Context, args map[string]any, runStart time.Time) Reply {
	act, _ := args["action"].(string)
	name, _ := args["name"].(string)
	if !icloudNameRe.MatchString(name) {
		return errText("icloud の name は英数字・_・- と .py .txt .json .csv .md（%q）", name)
	}
	dir := icloudDir()
	p := filepath.Join(dir, name)
	switch act {
	case "put":
		text, _ := args["text"].(string)
		if len(text) > icloudMaxPut {
			return errText("icloud に置く文字は 1 MB まで")
		}
		if _, err := os.Stat(filepath.Dir(dir)); err != nil {
			return errText("iCloud Drive の Pythonista のフォルダがありません（%s。PC の iCloud Drive がオフ？）", filepath.Dir(dir))
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return errText("%v", err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			return errText("置けません：%v", err)
		}
		return Reply{Text: fmt.Sprintf("iCloud に置いた：claude-hands/%s（%d バイト。片道 5 秒ほどで iPhone に届く）", name, len(text)), Lane: "D"}
	case "get":
		wait := 0.0
		if w, ok := args["wait"].(float64); ok {
			wait = w
		}
		if wait > 100 {
			wait = 100
		}
		end := time.Now().Add(time.Duration(wait * float64(time.Second)))
		for {
			// 待つときは、この台本を流し始めてから変わったものだけ（前の回の結果を読まない）
			// 待つときは空のものも待つ（iCloud は先に空のファイルが届くことがある・iPhone の台本が書く途中で失敗すると空のまま。2026-11-29）
			if fi, err := os.Stat(p); err == nil && (wait == 0 || (fi.ModTime().After(runStart.Add(-2*time.Second)) && fi.Size() > 0)) {
				if fi.Size() > icloudMaxGet {
					return errText("%s は大きすぎます（%d バイト。64 KB まで）", name, fi.Size())
				}
				b, err := os.ReadFile(p)
				if err == nil {
					return Reply{Text: string(b), Lane: "A"}
				}
			}
			if time.Now().After(end) {
				if wait > 0 {
					if fi, err := os.Stat(p); err == nil && fi.Size() == 0 {
						return errText("%.0f 秒待っても claude-hands/%s が空のままです（iPhone の台本が書く途中で止まったかもしれない。Pythonista の Console を見る。文字を書くときは open(…, 'w', encoding='utf-8')）", wait, name)
					}
					return errText("%.0f 秒待っても claude-hands/%s が届きません（iPhone の台本が動いていない・iCloud が遅い）", wait, name)
				}
				return errText("claude-hands/%s がありません", name)
			}
			select {
			case <-ctx.Done():
				return errText("止めた：%v", ctx.Err())
			case <-time.After(500 * time.Millisecond):
			}
		}
	}
	return errText("icloud の action は put か get")
}
