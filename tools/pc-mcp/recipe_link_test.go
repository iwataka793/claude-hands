package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 連動の手：保存の決まり（使えない iPhone の道具・iCloud の名前・save の受け渡し）
func TestRecipeLinkSaveRules(t *testing.T) {
	a, _ := newRecipeAgent(t)
	bad := []struct {
		steps []map[string]any
		want  string
	}{
		{[]map[string]any{{"tool": "iphone", "args": map[string]any{"tool": "iphone_lc_install"}}}, "使えません"},
		{[]map[string]any{{"tool": "iphone", "args": map[string]any{"tool": "iphone_location"}}}, "使えません"},
		{[]map[string]any{{"tool": "icloud", "args": map[string]any{"action": "put", "name": "../x.py"}}}, "name"},
		{[]map[string]any{{"tool": "icloud", "args": map[string]any{"action": "del", "name": "x.py"}}}, "put（置く）か get"},
		{[]map[string]any{{"tool": "pc_status", "save": "a/b"}}, "save の名前"},
		// save より前の手で使う
		{[]map[string]any{{"tool": "pc_files", "args": map[string]any{"path": "{{p}}"}}, {"tool": "pc_status", "save": "p"}}, "params にも"},
	}
	for _, c := range bad {
		r := handsCall(a, map[string]any{"action": "save", "name": "x", "about": "試し", "steps": c.steps})
		if !r.IsError || !strings.Contains(r.Text, c.want) {
			t.Errorf("%v：%s", c.steps, r.Text)
		}
	}
}

// 連動の手：iCloud に置く → 読んで save → iPhone の手に渡す（連動の口は試しの受け口）
func TestRecipeLinkRun(t *testing.T) {
	a, _ := newRecipeAgent(t)
	ic := filepath.Join(t.TempDir(), "Pythonista3", "claude-hands")
	_ = os.MkdirAll(filepath.Dir(ic), 0o755)
	t.Setenv("HANDS_ICLOUD_DIR", ic)
	sd := t.TempDir()
	t.Setenv("IPHONE_MCP_STATE_DIR", sd)
	var got []map[string]any
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Hands-Key") != "k" {
			w.WriteHeader(403)
			return
		}
		var q map[string]any
		_ = json.NewDecoder(r.Body).Decode(&q)
		got = append(got, q)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "text": "iPhone で動いた"})
	})}
	go srv.Serve(ln)
	defer srv.Close()
	lf, _ := json.Marshal(map[string]any{"port": ln.Addr().(*net.TCPAddr).Port, "key": "k"})
	_ = os.WriteFile(filepath.Join(sd, "link.json"), lf, 0o600)

	steps := []map[string]any{
		{"tool": "icloud", "args": map[string]any{"action": "put", "name": "a.txt", "text": "こんにちは {{who}}"}},
		{"tool": "icloud", "args": map[string]any{"action": "get", "name": "a.txt"}, "save": "msg"},
		{"tool": "iphone", "args": map[string]any{"tool": "iphone_clipboard", "args": map[string]any{"action": "set", "text": "{{msg}}"}}, "show": true},
	}
	if r := handsCall(a, map[string]any{"action": "save", "name": "連動", "about": "試し", "params": map[string]string{"who": "相手"}, "steps": steps}); r.IsError {
		t.Fatal(r.Text)
	}
	r := handsCall(a, map[string]any{"action": "run", "name": "連動", "values": map[string]string{"who": "iPhone"}})
	if r.IsError || !strings.Contains(r.Text, "iPhone で動いた") {
		t.Fatalf("流せない：%s", r.Text)
	}
	if len(got) != 1 || got[0]["tool"] != "iphone_clipboard" || got[0]["args"].(map[string]any)["text"] != "こんにちは iPhone" {
		t.Errorf("iPhone の手に渡った中身：%v", got)
	}
	// 最後の一押しは止まる
	steps2 := []map[string]any{{"tool": "iphone", "args": map[string]any{"tool": "iphone_tap_text", "args": map[string]any{"text": "送信"}}}}
	_ = handsCall(a, map[string]any{"action": "save", "name": "送る", "about": "試し", "steps": steps2})
	if r := handsCall(a, map[string]any{"action": "run", "name": "送る"}); !r.IsError || r.Lane != "E" || len(got) != 1 {
		t.Errorf("最後の一押しで止まらない：%s（%d）", r.Text, len(got))
	}
	// 連動の口が無いとき
	_ = os.Remove(filepath.Join(sd, "link.json"))
	if r := handsCall(a, map[string]any{"action": "run", "name": "連動", "values": map[string]string{"who": "x"}}); !r.IsError || !strings.Contains(r.Text, "連動の口が見つかりません") {
		t.Errorf("口が無いとき：%s", r.Text)
	}
}

// ページから覚えた値の守り：iPhone では http(s) の URL を開くだけ
func TestRecipeWebTaint(t *testing.T) {
	tainted := map[string]bool{"page": true}
	open := recipeStep{Tool: "iphone", Args: map[string]any{"tool": "iphone_app", "args": map[string]any{"action": "url", "url": "{{page}}"}}}
	if !usesTainted(open.Args, tainted) {
		t.Fatal("ページの値を見つけられない")
	}
	ok := map[string]any{"tool": "iphone_app", "args": map[string]any{"action": "url", "url": "https://example.com/a"}}
	if err := webTaintOK(open, ok); err != nil {
		t.Errorf("https を開けない：%v", err)
	}
	for _, f := range []map[string]any{
		{"tool": "iphone_app", "args": map[string]any{"action": "url", "url": "pythonista3://x.py?action=run"}},
		{"tool": "iphone_app", "args": map[string]any{"action": "url", "url": "https://a b"}},
		{"tool": "iphone_type", "args": map[string]any{"text": "https://example.com"}},
	} {
		if webTaintOK(open, f) == nil {
			t.Errorf("通してはいけない：%v", f)
		}
	}
	if webTaintOK(recipeStep{Tool: "icloud"}, map[string]any{}) == nil {
		t.Error("ページの値を iCloud に書けた")
	}
	if iphoneFinal("iphone_steps", map[string]any{"steps": []any{map[string]any{"do": "tap_text", "text": "購入する"}}}) == "" {
		t.Error("steps の中の最後の一押しを見つけられない")
	}
}

// iCloud の get：待つときは空のファイルを読まない（空のままなら、そう言う）
func TestICloudGetEmpty(t *testing.T) {
	ic := t.TempDir()
	t.Setenv("HANDS_ICLOUD_DIR", ic)
	start := time.Now()
	_ = os.WriteFile(filepath.Join(ic, "o.txt"), nil, 0o644)
	r := icloudStep(context.Background(), map[string]any{"action": "get", "name": "o.txt", "wait": 1.0}, start)
	if !r.IsError || !strings.Contains(r.Text, "空のまま") {
		t.Errorf("空のファイル：%s", r.Text)
	}
	go func() {
		time.Sleep(300 * time.Millisecond)
		_ = os.WriteFile(filepath.Join(ic, "o.txt"), []byte("できた"), 0o644)
	}()
	if r := icloudStep(context.Background(), map[string]any{"action": "get", "name": "o.txt", "wait": 5.0}, start); r.IsError || r.Text != "できた" {
		t.Errorf("書かれるのを待てない：%s", r.Text)
	}
}

// COMPARE：2 枚を同じ高さで左右に並べる
func TestSideBySide(t *testing.T) {
	mk := func(w, h int, c color.RGBA) []byte {
		im := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(im, im.Bounds(), &image.Uniform{c}, image.Point{}, draw.Src)
		var b bytes.Buffer
		_ = png.Encode(&b, im)
		return b.Bytes()
	}
	out, err := sideBySide(mk(1400, 800, color.RGBA{255, 0, 0, 255}), mk(390, 844, color.RGBA{0, 0, 255, 255}))
	if err != nil {
		t.Fatal(err)
	}
	im, err := jpeg.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	b := im.Bounds()
	wantW := 1400*compareH/800 + compareGap + 390*compareH/844
	if b.Dy() != compareH || b.Dx() != wantW {
		t.Errorf("大きさ %v（ほしい %dx%d）", b, wantW, compareH)
	}
	if r, _, bl, _ := im.At(10, 10).RGBA(); r < 0xc000 || bl > 0x4000 {
		t.Errorf("左が PC（赤）でない")
	}
	if r, _, bl, _ := im.At(b.Dx()-10, 10).RGBA(); bl < 0xc000 || r > 0x4000 {
		t.Errorf("右が iPhone（青）でない")
	}
	if r := (&Agent{}).compareRun(context.Background(), "pythonista3://x"); !r.IsError {
		t.Error("http(s) でない URL を開いた")
	}
}

// AUTO（見張り）のスイッチのファイルは、Claude の台本・道具から触れない
func TestAutoIsSwitch(t *testing.T) {
	if !isSwitchPlace(`C:\Users\x\devkit\hands\auto.txt`) {
		t.Error("auto.txt がスイッチの置き場所になっていない")
	}
	if isSwitchPlace(`C:\Users\x\devkit\hands-notes\auto.txt.bak`) {
		t.Error("関係ない場所まで止めた")
	}
}
