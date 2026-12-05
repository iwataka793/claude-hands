package script

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
)

// 偽の WDA：部品は label だけを持つ。predicate の label == '…' だけを見る
type fake struct {
	labels  map[string]string // id → label
	clicked []string
	calls   []string
}

var labelRe = regexp.MustCompile(`label == '([^']*)'`)

func (f *fake) WDA(ctx context.Context, method, path string, body any) ([]byte, error) {
	f.calls = append(f.calls, method+" "+path)
	switch {
	case strings.HasSuffix(path, "/elements"):
		b, _ := json.Marshal(body)
		var q map[string]string
		_ = json.Unmarshal(b, &q)
		var out []map[string]string
		if m := labelRe.FindStringSubmatch(q["value"]); m != nil {
			for id, l := range f.labels {
				if l == m[1] {
					out = append(out, map[string]string{"ELEMENT": id})
				}
			}
		}
		return json.Marshal(map[string]any{"value": out})
	case strings.Contains(path, "/attribute/label"):
		id := strings.Split(strings.Split(path, "/element/")[1], "/")[0]
		return json.Marshal(map[string]any{"value": f.labels[id]})
	case strings.HasSuffix(path, "/click"):
		id := strings.Split(strings.Split(path, "/element/")[1], "/")[0]
		f.clicked = append(f.clicked, f.labels[id])
		return []byte(`{"value":null}`), nil
	}
	return []byte(`{"value":null}`), nil
}

func finalWord(s string) string {
	if strings.Contains(s, "送信") {
		return "送信"
	}
	return ""
}

func TestRunTapAndReturn(t *testing.T) {
	f := &fake{labels: map[string]string{"1": "一般", "2": "情報"}}
	r := Run(context.Background(), f, `tap("一般"); const e = first("情報"); e.tap(); log("押した", 2); return {ok: true, n: find("一般").length}`, Options{Final: finalWord})
	if r.Err != nil {
		t.Fatal(r.Err)
	}
	if strings.Join(f.clicked, ",") != "一般,情報" {
		t.Fatalf("押したもの %v", f.clicked)
	}
	if r.Value != `{"n":1,"ok":true}` || len(r.Out) != 1 || r.Out[0] != "押した 2" {
		t.Fatalf("値 %q・log %q", r.Value, r.Out)
	}
	if len(r.Steps) < 4 {
		t.Fatalf("手の記録 %d", len(r.Steps))
	}
}

func TestFinalIsNotTapped(t *testing.T) {
	f := &fake{labels: map[string]string{"1": "送信"}}
	r := Run(context.Background(), f, `tap("送信")`, Options{Final: finalWord})
	if r.Err == nil || !strings.Contains(r.Err.Error(), "最後の一押し") || len(f.clicked) != 0 {
		t.Fatalf("送信を押してしまう：err=%v clicked=%v", r.Err, f.clicked)
	}
}

func TestNotFoundAndCheckAndTimeout(t *testing.T) {
	f := &fake{labels: map[string]string{}}
	r := Run(context.Background(), f, `tap("無い")`, Options{})
	if r.Err == nil || !strings.Contains(r.Err.Error(), "見つからない") {
		t.Fatalf("err=%v", r.Err)
	}
	r = Run(context.Background(), f, `exists("x")`, Options{Check: func() error { return fmt.Errorf("スイッチが切れた") }})
	if r.Err == nil || !strings.Contains(r.Err.Error(), "スイッチ") {
		t.Fatalf("err=%v", r.Err)
	}
	start := time.Now()
	r = Run(context.Background(), f, `while (true) {}`, Options{Timeout: 300 * time.Millisecond})
	if r.Err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("止まらない err=%v", r.Err)
	}
}

func TestLibsAndPred(t *testing.T) {
	f := &fake{labels: map[string]string{"1": "一般"}}
	r := Run(context.Background(), f, `return 開く一般()`, Options{Libs: []string{`function 開く一般(){ tap("一般"); return "済" }`}})
	if r.Err != nil || r.Value != "済" {
		t.Fatalf("err=%v value=%q", r.Err, r.Value)
	}
	if p := (query{Type: "Button"}).pred(); strings.Contains(p, "visible") {
		t.Fatalf("種類だけで見えるかを調べている：%s", p)
	}
	if p := (query{Text: "a'b"}).pred(); !strings.Contains(p, `a\'b`) || !strings.Contains(p, "visible == 1") {
		t.Fatalf("pred %s", p)
	}
}
