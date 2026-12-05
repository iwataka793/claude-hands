package main

// iphone_do の script（2026-12-05。docs/IPHONE-API-DESIGN.md）：Claude が書いた JavaScript の台本を、道具の中で 1 回の呼び出しで最後まで動かす。
// 中身は script パッケージ（試しの道具 probe と同じもの）。返事は文字（log と return の値・1 手ごとの秒数）。画像は失敗したときだけ。
//
// 実機で測った（2026-12-05・USB）：設定を開いて 一般 → 情報 → iOS の行を読むまで 2.8 秒（探す 0.24〜0.28 秒・押す 0.55〜0.62 秒）。
// 種類だけで「見える」ものを全部探す（StaticText 24 個）は 8 秒かかった（WDA が 1 個ずつ見えるかを調べるため）→ 種類だけのときは見えるかを調べない。
//
// 覚えた関数（lib）：%USERPROFILE%\devkit\iphone-mcp\lib\<名前>.js（PC の中だけ。repo に入れない）。台本の前に全部読み込む。
// save で台本を関数のファイルとして置き（書き方の誤りは置く前に止める）、lib:"list" で一覧、lib:"<名前>" で中身を見る。

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/dop251/goja"
	"github.com/iwataka793/claude-hands/tools/iphone-mcp/script"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func libDir() string { return filepath.Join(devkitDir(), "iphone-mcp", "lib") }

var libNameRe = regexp.MustCompile(`^[\p{L}\p{N}_\-]{1,40}$`)

func loadLibs() ([]string, []string, error) {
	ents, err := os.ReadDir(libDir())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	var names, codes []string
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".js") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(libDir(), e.Name()))
		if err != nil {
			return nil, nil, err
		}
		names = append(names, strings.TrimSuffix(e.Name(), ".js"))
		codes = append(codes, string(b))
	}
	return names, codes, nil
}

// libAction：lib:"list"・lib:"<名前>"（見るだけ）、save:"<名前>"（script を関数のファイルとして置く）
func (a *app) libAction(in stepsIn) *mcp.CallToolResult {
	if in.Save != "" {
		if !libNameRe.MatchString(in.Save) {
			return fail("save の名前は文字・数字・_・- で 40 文字まで")
		}
		if strings.TrimSpace(in.Script) == "" {
			return fail("save には script（関数を書いた JavaScript）が要る")
		}
		if _, err := goja.Compile(in.Save+".js", in.Script, false); err != nil {
			return fail("書き方に誤りがあるので置かない：%v", err)
		}
		if err := os.MkdirAll(libDir(), 0o755); err != nil {
			return fail("%v", err)
		}
		p := filepath.Join(libDir(), in.Save+".js")
		old, _ := os.ReadFile(p)
		if err := os.WriteFile(p, []byte(in.Script), 0o644); err != nil {
			return fail("%v", err)
		}
		verb := "置いた"
		if len(old) > 0 {
			verb = "置き換えた（前の中身は " + p + ".prev）"
			_ = os.WriteFile(p+".prev", old, 0o644)
		}
		appendTimeline(tlEntry{T: time.Now(), Hand: "iphone", Tool: "覚えた関数を" + verb + "：" + in.Save, OK: true})
		return text(fmt.Sprintf("覚えた関数「%s」を%s（%s）。次の台本から使える", in.Save, verb, p))
	}
	names, codes, err := loadLibs()
	if err != nil {
		return fail("%v", err)
	}
	if in.Lib == "list" {
		if len(names) == 0 {
			return text("覚えた関数はまだ無い（" + libDir() + "）")
		}
		var lines []string
		// 一番外（行の頭が空白でない）の関数と変数だけ（関数の中の const などは出さない）
		fnRe := regexp.MustCompile(`(?m)^(?:async\s+)?function\s+([\p{L}\p{N}_$]+)\s*\(([^)]*)\)|^(?:const|let|var)\s+([\p{L}\p{N}_$]+)\s*=`)
		for i, n := range names {
			first := strings.TrimSpace(strings.SplitN(codes[i], "\n", 2)[0])
			var fns []string
			for _, m := range fnRe.FindAllStringSubmatch(codes[i], -1) {
				if m[1] != "" {
					fns = append(fns, m[1]+"("+strings.TrimSpace(m[2])+")")
				} else {
					fns = append(fns, m[3])
				}
			}
			sort.Strings(fns)
			lines = append(lines, fmt.Sprintf("■ %s：%s\n   %s", n, oneLine(first, 120), strings.Join(fns, "・")))
		}
		return text(strings.Join(lines, "\n"))
	}
	for i, n := range names {
		if n == in.Lib {
			return text(codes[i])
		}
	}
	return fail("覚えた関数「%s」は無い（lib:\"list\" で一覧）", in.Lib)
}

// runScript：台本を動かす
func (a *app) runScript(ctx context.Context, in stepsIn) *mcp.CallToolResult {
	_, libs, err := loadLibs()
	if err != nil {
		return fail("覚えた関数を読めない：%v", err)
	}
	start := time.Now()
	res := script.Run(ctx, a.phone, in.Script, script.Options{
		Timeout: 100 * time.Second,
		Libs:    libs,
		Final:   finalWord,
		Check: func() error {
			if a.sw.Current() != ModeOperate {
				return fmt.Errorf("スイッチが「操作も可」でなくなったので止めた")
			}
			a.sw.Touch()
			return nil
		},
		OnStep: func(st script.Step) {
			slog.Info("script step", "name", st.Name, "ms", st.Ms, "err", st.Err)
		},
		ResolveApp: a.resolveAppName,
		OnRoute:    saveRoute,
		Routes:     loadRoutes,
	})
	var lines []string
	lines = append(lines, res.Out...)
	if res.Value != "" {
		lines = append(lines, "値："+res.Value)
	}
	var slow []string
	for _, st := range res.Steps {
		if st.Ms >= 1500 {
			slow = append(slow, fmt.Sprintf("%s %.1f 秒", st.Name, float64(st.Ms)/1000))
		}
	}
	sum := fmt.Sprintf("台本：%d 手・%.1f 秒", len(res.Steps), time.Since(start).Seconds())
	if len(slow) > 0 {
		sum += "（遅かった手：" + strings.Join(slow, "・") + "）"
	}
	if res.Err == nil {
		lines = append(lines, sum)
		appendTimeline(tlEntry{T: start, Hand: "iphone", Tool: fmt.Sprintf("台本 %d 手", len(res.Steps)), OK: true, Ms: time.Since(start).Milliseconds()})
		return text(strings.Join(lines, "\n"))
	}
	// 失敗：最後の数手・エラー・短い画面の要約・小さい画面
	lines = append(lines, sum+"・止まった", "エラー："+oneLine(res.Err.Error(), 400))
	n := len(res.Steps)
	for i := max(0, n-5); i < n; i++ {
		st := res.Steps[i]
		e := ""
		if st.Err != "" {
			e = " ✗ " + oneLine(st.Err, 120)
		}
		lines = append(lines, fmt.Sprintf("  %d. %s（%d ミリ秒）%s", i+1, st.Name, st.Ms, e))
	}
	if s := a.screenDigest(ctx, 40); s != "" {
		lines = append(lines, "いまの画面（見えている部品）：", s)
	}
	appendTimeline(tlEntry{T: start, Hand: "iphone", Tool: fmt.Sprintf("台本 %d 手で止まった", n), OK: false, Ms: time.Since(start).Milliseconds()})
	r := &mcp.CallToolResult{IsError: true}
	if png, err := a.shotPNG(ctx); err == nil {
		if jpg, _, _, err := shrink(png, 3, 70); err == nil {
			r.Content = append(r.Content, &mcp.ImageContent{Data: jpg, MIMEType: "image/jpeg"})
		}
	}
	r.Content = append(r.Content, &mcp.TextContent{Text: strings.Join(lines, "\n")})
	return r
}

// screenDigest：見えている部品の短い要約（種類「文字」）。同じ文字の StaticText は親と重なるので省く
func (a *app) screenDigest(ctx context.Context, maxLines int) string {
	r := script.Run(ctx, a.phone, `return screen()`, script.Options{Timeout: 15 * time.Second})
	if r.Err != nil || r.Value == "" {
		return ""
	}
	items, err := script.ParseScreen(r.Value)
	if err != nil {
		return ""
	}
	seen := map[string]bool{}
	var out []string
	for _, it := range items {
		t := it.Label
		if t == "" {
			t = it.Value
		}
		if it.Type == "StaticText" && seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, fmt.Sprintf("  %s 「%s」 (%.0f,%.0f)", it.Type, oneLine(t, 60), it.X+it.W/2, it.Y+it.H/2))
		if len(out) >= maxLines {
			out = append(out, "  …")
			break
		}
	}
	return strings.Join(out, "\n")
}

// ---- 地図（goto で行けた道）----
// %USERPROFILE%\devkit\iphone-mcp\map\routes.json：{"bundle 文字/文字": {"ms": 最後にかかった秒, "n": 行けた回数, "last": 日時}}
// 残るのは Claude が goto に書いた道の文字だけ（画面の中身は残さない）。PC の中だけ。

func routesPath() string { return filepath.Join(devkitDir(), "iphone-mcp", "map", "routes.json") }

type route struct {
	Ms   int64  `json:"ms"`
	N    int    `json:"n"`
	Last string `json:"last"`
}

func readRoutes() map[string]route {
	m := map[string]route{}
	if b, err := os.ReadFile(routesPath()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func saveRoute(bundle string, path []string, ms int64) {
	m := readRoutes()
	k := bundle + " " + strings.Join(path, "/")
	r := m[k]
	r.Ms, r.N, r.Last = ms, r.N+1, time.Now().Format("2006-01-02 15:04")
	m[k] = r
	if len(m) > 2000 {
		return // 増えすぎたら足さない（際限なくふくらませない）
	}
	_ = os.MkdirAll(filepath.Dir(routesPath()), 0o755)
	if b, err := json.MarshalIndent(m, "", " "); err == nil {
		_ = os.WriteFile(routesPath(), b, 0o644)
	}
}

func loadRoutes() []string {
	m := readRoutes()
	var out []string
	for k, r := range m {
		out = append(out, fmt.Sprintf("%s（%d 回・%.1f 秒・%s）", k, r.N, float64(r.Ms)/1000, r.Last))
	}
	sort.Strings(out)
	return out
}

// 標準のアプリの日本語の名前（入っているアプリの名前は英語のことがあるため）
var jpApps = map[string]string{"設定": "com.apple.Preferences", "ショートカット": "com.apple.shortcuts", "写真": "com.apple.mobileslideshow",
	"カメラ": "com.apple.camera", "メモ": "com.apple.mobilenotes", "カレンダー": "com.apple.mobilecal", "リマインダー": "com.apple.reminders",
	"マップ": "com.apple.Maps", "メール": "com.apple.mobilemail", "メッセージ": "com.apple.MobileSMS", "電話": "com.apple.mobilephone",
	"ファイル": "com.apple.DocumentsApp", "時計": "com.apple.mobiletimer", "天気": "com.apple.weather", "App Store": "com.apple.AppStore",
	"ヘルスケア": "com.apple.Health", "計算機": "com.apple.calculator"}

func (a *app) resolveAppName(name string) string {
	if b, ok := jpApps[name]; ok {
		return b
	}
	return a.phone.FindApp(name)
}
