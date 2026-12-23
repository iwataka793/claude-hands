package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRequests(t *testing.T) {
	h := t.TempDir()
	os.Setenv("HANDS_HOME", h)
	os.Setenv("HANDS_ALLOW_DIR", filepath.Join(h, "allow"))
	rd := requestDir()
	os.MkdirAll(rd, 0o755)
	os.WriteFile(filepath.Join(rd, "bogus.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(rd, "pc-view.txt"), []byte("old"), 0o644)
	old := time.Now().Add(-3 * time.Minute)
	os.Chtimes(filepath.Join(rd, "pc-view.txt"), old, old)
	os.WriteFile(filepath.Join(rd, "iphone-operate.txt"), []byte(`{"kind":"iphone-operate","what":"iPhone の画面を押す","why":"作業A"}`), 0o644)
	os.WriteFile(filepath.Join(rd, "pc-allow.txt"), []byte("理由だけ\r\n"), 0o644)
	n := time.Now().Add(time.Second)
	os.Chtimes(filepath.Join(rd, "pc-allow.txt"), n, n)
	p, others := nextRequest()
	if p == nil || p.Kind != "iphone-operate" || p.What != "iPhone の画面を押す" || p.Why != "作業A" || others != 1 || p.Total != 55 {
		t.Fatalf("1: %+v %d", p, others)
	}
	v := askView(p, others)
	t.Logf("%+v", v)
	p, others = nextRequest()
	if p == nil || p.Kind != "pc-allow" || p.Why != "理由だけ" || p.Total != 80 || p.What == "" {
		t.Fatalf("2: %+v", p)
	}
	t.Logf("%+v %s", askView(p, 0), ifAllowed("browser-view"))
	if p, _ := nextRequest(); p != nil {
		t.Fatal("3")
	}
	if es, _ := os.ReadDir(rd); len(es) != 0 {
		t.Fatalf("left %v", es)
	}
	writeAnswer("pc-allow", "deny")
	logAsk(p2(), "deny")
	// allow
	os.MkdirAll(allowDir(), 0o755)
	os.WriteFile(filepath.Join(allowDir(), "allow.txt"), []byte("allow"), 0o644)
	if allowLeft() <= 0 {
		t.Fatal("allow")
	}
	time.Sleep(20 * time.Millisecond)
	cancelAllow()
	if allowLeft() != 0 {
		t.Fatal("cancel")
	}
	writeMode(filepath.Join(devkit(), "iphone-mcp"), "operate")
	dv := devViews()
	t.Logf("%+v tip=%s strong=%s", dv, trayTip(dv, false), strongest(dv, false))
	if dv[0].Mode != "operate" || dv[0].Left != 30 {
		t.Fatal("dev")
	}
}

func p2() *pending { return &pending{askRequest: askRequest{Kind: "pc-allow"}} }

func TestSign(t *testing.T) {
	h := t.TempDir()
	os.Setenv("HANDS_HOME", h)
	kf := filepath.Join(h, "request.key")
	os.Setenv("HANDS_KEY_FILE", kf)
	rd := requestDir()
	os.MkdirAll(rd, 0o755)
	put := func(name string, r askRequest) {
		b, _ := json.Marshal(r)
		os.WriteFile(filepath.Join(rd, name), b, 0o644)
	}
	r := askRequest{Kind: "pc-operate", What: "PC を操作する", Why: "説明", Task: "作業", Tool: "pc_ui_do", From: "t", At: time.Now()}
	// 合言葉なし：受け付けて「署名なし」
	put("pc-operate.txt", r)
	p, _ := nextRequest()
	if p == nil || !p.Unsigned {
		t.Fatalf("nokey: %+v", p)
	}
	os.WriteFile(kf, []byte("abc123\r\n"), 0o644)
	// 正しい署名
	r.Sig = signWith("abc123", r)
	put("pc-operate.txt", r)
	if p, _ := nextRequest(); p == nil || p.Unsigned || p.Why != "説明" {
		t.Fatalf("ok: %+v", p)
	}
	// 書き換えた頼み（署名が合わない）
	r2 := r
	r2.Why = "ちがう説明"
	put("pc-operate.txt", r2)
	if p, _ := nextRequest(); p != nil {
		t.Fatalf("bad: %+v", p)
	}
	if b, _ := os.ReadFile(filepath.Join(rd, "pc-operate.answer.json")); !strings.Contains(string(b), "unsigned") {
		t.Fatalf("answer %s", b)
	}
	// 署名なし（前の形）
	os.WriteFile(filepath.Join(rd, "pc-allow.txt"), []byte("理由だけ"), 0o644)
	if p, _ := nextRequest(); p != nil {
		t.Fatal("plain accepted with key")
	}
	// 名前と中身の種類が違う
	put("pc-allow.txt", r)
	if p, _ := nextRequest(); p != nil {
		t.Fatal("mismatch accepted")
	}
}

// 署名の並びは道具（tools/pc-mcp・iphone-mcp）と同じ。どちらも同じ答えになること
func TestSignSame(t *testing.T) {
	r := askRequest{Kind: "pc-allow", What: "インターネットとやりとりする（落とす・送る）", Why: "説明", Task: "作業", Tool: "pc_powershell", From: "pc-mcp t", At: time.Date(2026, 11, 27, 21, 0, 0, 0, time.FixedZone("JST", 9*3600))}
	if s := signWith("abc123", r); s != "b1eaa42805d6556ec4d703d1eaed5f7f80e0d0b459c0e5f932a59bf02bf6e6e6" {
		t.Fatal(s)
	}
}

func TestAuto(t *testing.T) {
	os.Setenv("HANDS_HOME", t.TempDir())
	if readAuto() {
		t.Fatal("ファイルが無いのに on")
	}
	if err := writeAuto(true); err != nil || !readAuto() {
		t.Fatalf("on にできない：%v", err)
	}
	if err := writeAuto(false); err != nil || readAuto() {
		t.Fatalf("off にできない：%v", err)
	}
}

// まとめた頼み（1 回の許可でスイッチと ALLOW）
func TestCombo(t *testing.T) {
	for _, k := range []string{"", "pc-view+pc-operate", "pc-allow+pc-operate", "pc-operate+bogus", "pc-allow+pc-allow", "pc-operate+", "pc-operate+iphone-view"} {
		if kindParts(k) != nil {
			t.Errorf("受け付けた：%q", k)
		}
	}
	k := "iphone-operate+pc-view+browser-operate+pc-allow"
	if len(kindParts(k)) != 4 || !kindHasAllow(k) || kindHead(k) != "allow" || kindTarget(k) != "iPhone・PC・WEB" {
		t.Fatalf("%v %s %s", kindParts(k), kindHead(k), kindTarget(k))
	}
	if kindHasAllow("pc-operate") || kindHead("iphone-view+pc-operate") != "operate" {
		t.Fatal("head")
	}
	t.Log(ifAllowed(k))
	if s := ifAllowed("pc-operate+pc-allow"); !strings.Contains(s, "①PC を「操作も可」にする") || !strings.Contains(s, "②ALLOW を 10 分") {
		t.Fatal(s)
	}

	h := t.TempDir()
	os.Setenv("HANDS_HOME", h)
	os.Setenv("HANDS_KEY_FILE", filepath.Join(h, "none"))
	rd := requestDir()
	os.MkdirAll(rd, 0o755)
	os.WriteFile(filepath.Join(rd, "pc-operate+pc-allow.txt"), []byte(`{"kind":"pc-operate+pc-allow","what":"落とす","why":"説明"}`), 0o644)
	p, _ := nextRequest()
	if p == nil || p.Total != 80 {
		t.Fatalf("%+v", p)
	}
	if v := askView(p, 0); v.Head != "ALLOW" || v.Target != "PC" {
		t.Fatalf("%+v", v)
	}

	var got []string
	set := func(dev, mode string) error {
		got = append(got, dev+":"+mode)
		d, _ := deviceOf(dev)
		return writeMode(d.Dir, mode)
	}
	is := func(want string) {
		t.Helper()
		if g := strings.Join(got, " "); g != want {
			t.Fatalf("%q（%q のはず）", g, want)
		}
		got = nil
	}
	set("pc", "view")
	set("iphone", "operate")
	got = nil
	undo, err := raiseModes("iphone-view+pc-operate+pc-allow", set) // iPhone は今の方が強い：下げない
	if err != nil {
		t.Fatal(err)
	}
	is("pc:operate")
	undo() // ALLOW が通らなかった：元に戻す
	is("pc:view")
	set("pc", "operate")
	got = nil
	_, _ = raiseModes("pc-operate+pc-allow", set) // 常駐役が止まっている（試験では常に）：同じ強さで起こす
	is("pc:operate")
}

// 残り 0 分のスイッチは、道具が動いていなくても窓がオフに戻す（2026-12-23）
func TestExpireModes(t *testing.T) {
	os.Setenv("HANDS_HOME", t.TempDir())
	ip, pc := filepath.Join(devkit(), "iphone-mcp"), filepath.Join(devkit(), "pc-agent")
	writeMode(ip, "operate")
	writeMode(pc, "view")
	old := time.Now().Add(-idleFor - time.Second)
	os.Chtimes(filepath.Join(ip, "mode.txt"), old, old)
	os.Chtimes(filepath.Join(pc, "mode.txt"), old, old)
	os.WriteFile(filepath.Join(pc, "last-used.txt"), []byte("used"), 0o644) // PC は今使った
	if got := expireModes(); len(got) != 1 || got[0] != "iPhone" {
		t.Fatalf("戻したもの：%v", got)
	}
	if readMode(ip) != "off" || readMode(pc) != "view" {
		t.Fatalf("iphone=%s pc=%s", readMode(ip), readMode(pc))
	}
	if got := expireModes(); len(got) != 0 {
		t.Fatalf("2 回目：%v", got)
	}
}
