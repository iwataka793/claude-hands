package main

import (
	"errors"
	"strings"
	"testing"
)

func TestHumanOnly(t *testing.T) {
	app, found := "com.kdt.livecontainer.X", `[{"ELEMENT":"H"}]`
	var fail bool
	calls := 0
	call := func(method, path string, body any) ([]byte, error) {
		calls++
		switch {
		case path == "/wda/activeAppInfo":
			return []byte(`{"value":{"bundleId":"` + app + `"}}`), nil
		case strings.HasSuffix(path, "/elements"):
			if fail {
				return nil, errors.New("だめ")
			}
			return []byte(`{"value":` + found + `}`), nil
		case strings.HasSuffix(path, "/element/H/rect"), strings.HasSuffix(path, "/element/LABEL/rect"):
			return []byte(`{"value":{"x":280,"y":555,"width":80,"height":36}}`), nil
		case strings.HasSuffix(path, "/element/OTHER/rect"):
			return []byte(`{"value":{"x":20,"y":700,"width":80,"height":36}}`), nil
		}
		return nil, errors.New("知らない " + path)
	}
	at := func(x, y float64) map[string]any { return map[string]any{"x": x, "y": y} }
	const s = "/session/{s}"
	for _, c := range []struct {
		name, path string
		body       any
		stop       bool
	}{
		{"真ん中をタップ", s + "/wda/tap", at(320, 573), true},
		{"整数の座標", s + "/wda/tap", map[string]any{"x": 320, "y": int64(573)}, true},
		{"ダブルタップ", s + "/wda/doubleTap", at(320, 573), true},
		{"長押し", s + "/wda/touchAndHold", at(285, 560), true},
		{"その上で小さくなぞる", s + "/wda/dragfromtoforduration", map[string]any{"fromX": 320.0, "fromY": 573.0, "toX": 321.0, "toY": 573.0}, true},
		{"部品で押す", s + "/element/H/click", map[string]any{}, true},
		{"中の文字で押す", s + "/element/LABEL/click", map[string]any{}, true},
		{"ほかのボタン", s + "/element/OTHER/click", map[string]any{}, false},
		{"離れた所", s + "/wda/tap", at(60, 720), false},
		{"ふつうのスクロール", s + "/wda/dragfromtoforduration", map[string]any{"fromX": 195.0, "fromY": 740.0, "toX": 195.0, "toY": 150.0}, false},
	} {
		if err := humanOnly(call, "POST", c.path, c.body); (err != nil) != c.stop {
			t.Errorf("%s → %v", c.name, err)
		}
	}
	fail = true
	if humanOnly(call, "POST", s+"/wda/tap", at(60, 720)) == nil {
		t.Error("確かめられないのに押した")
	}
	fail, found = false, `[]`
	if err := humanOnly(call, "POST", s+"/wda/tap", at(320, 573)); err != nil {
		t.Error("ボタンが出ていないのに止めた", err)
	}
	app, found, calls = "com.apple.Preferences", `[{"ELEMENT":"H"}]`, 0
	if err := humanOnly(call, "POST", s+"/wda/tap", at(320, 573)); err != nil || calls != 1 {
		t.Error("ほかのアプリで止めた・余分に調べた", err, calls)
	}
	calls = 0
	if err := humanOnly(call, "GET", "/wda/activeAppInfo", nil); err != nil || calls != 0 {
		t.Error("読むだけで調べた")
	}
}
