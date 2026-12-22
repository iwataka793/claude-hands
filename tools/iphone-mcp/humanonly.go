package main

// カオルだけが押すボタン：HandsKey（スマホの承認アプリ）の ALLOW の［10 MIN］（残っている間に押すと 10 分に戻る。Face ID なし）。
// Claude が iPhone の操作でこれを押せると、許可を自分で延ばせてしまうので、この道具からは押さない（2026-12-22）。
// 押す命令は全部 Phone.WDA を通るので、そこで見る。見るのは前のアプリが LiveContainer（HandsKey の入れ物）のときだけ＝ほかのアプリは遅くならない

import (
	"encoding/json"
	"fmt"
	"strings"
)

const humanOnlyID = "handskey.human" // HandsKey の側（MainView.swift）で付けている名前

type wdaCall func(method, path string, body any) ([]byte, error)

type wdaRect struct{ X, Y, Width, Height float64 }

func (r wdaRect) hit(x, y float64) bool {
	const m = 12 // 指の太さの分
	return x >= r.X-m && x <= r.X+r.Width+m && y >= r.Y-m && y <= r.Y+r.Height+m
}

func wdaElementRect(call wdaCall, id string) (r wdaRect, err error) {
	b, err := call("GET", "/session/{s}/element/"+id+"/rect", nil)
	if err != nil {
		return r, err
	}
	var v struct {
		Value wdaRect `json:"value"`
	}
	err = json.Unmarshal(b, &v)
	return v.Value, err
}

func num(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	}
	return 0
}

// humanOnly：押す命令がカオルだけのボタンに当たるなら、エラーを返す（送らない）
func humanOnly(call wdaCall, method, path string, body any) error {
	if method != "POST" {
		return nil
	}
	clicked := ""
	if rest, ok := strings.CutPrefix(path, "/session/{s}/element/"); ok && strings.HasSuffix(rest, "/click") {
		clicked = strings.TrimSuffix(rest, "/click")
	} else {
		switch path {
		case "/session/{s}/wda/tap", "/session/{s}/wda/doubleTap", "/session/{s}/wda/touchAndHold", "/session/{s}/wda/dragfromtoforduration":
		default:
			return nil
		}
	}
	b, err := call("GET", "/wda/activeAppInfo", nil)
	if err == nil && !strings.Contains(strings.ToLower(string(b)), "livecontainer") {
		return nil
	}
	stop := func(why string) error {
		return fmt.Errorf("HandsKey の ALLOW の［10 MIN］はカオルだけが押すボタンなので、Claude は押しません%s", why)
	}
	b, err = call("POST", "/session/{s}/elements", map[string]any{"using": "accessibility id", "value": humanOnlyID})
	if err != nil {
		return stop("（画面にあるか確かめられなかった：" + err.Error() + "）")
	}
	var v struct {
		Value []map[string]string `json:"value"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return stop("（画面にあるか確かめられなかった）")
	}
	for _, e := range v.Value {
		id := e["ELEMENT"]
		if id == "" {
			id = e["element-6066-11e4-a52e-4f735466cecf"]
		}
		if id == clicked && id != "" {
			return stop("")
		}
		r, err := wdaElementRect(call, id)
		if err != nil {
			return stop("（場所を確かめられなかった）")
		}
		var x, y float64
		if clicked != "" {
			c, err := wdaElementRect(call, clicked)
			if err != nil {
				return stop("（押す場所を確かめられなかった）")
			}
			x, y = c.X+c.Width/2, c.Y+c.Height/2
		} else {
			m, _ := body.(map[string]any)
			x, y = num(m["x"]), num(m["y"])
			if strings.HasSuffix(path, "dragfromtoforduration") {
				x, y = num(m["fromX"]), num(m["fromY"])
			}
		}
		if r.hit(x, y) {
			return stop("")
		}
	}
	return nil
}
