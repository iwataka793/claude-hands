// Package script は、iPhone の画面を JavaScript の台本で動かす（2026-12-05。docs/IPHONE-API-DESIGN.md）。
//
// Claude が書いた台本を、道具の中で 1 回の呼び出しで最後まで動かす。返事は文字（log と return の値）だけ。
// 画面の部品は丸ごと取らずに、WDA にねらって聞く（predicate）。道具（iphone_do の script）と試しの道具（probe）の両方で使う。
//
// 台本で使える関数（引数の q は、文字なら「その文字の部品」、{text, partial, type, id, visible} なら条件）：
//
//	find(q) → 部品の配列        first(q) → 部品か null     exists(q) → true/false
//	（文字で探すときは見えている部品だけ。種類だけのときは見えるかを調べない＝速い。{visible:true} で調べる）
//	tap(q | 部品 | {x,y})        type(文字) / type(q, 文字, {clear})
//	read(q) → 文字（value か label）
//	wait(q, 秒=5) → 部品        gone(q, 秒=5)             sleep(秒)
//	swipe(x1,y1,x2,y2,秒=0.2)    scroll("up"|"down")        button("home"|"volumeup"|"volumedown"|"hide_keyboard")
//	launch(bundle) / activate(bundle) / terminate(bundle)   app() → 前のアプリの bundle
//	alert() → 確認の窓の文字か null    accept(ボタン?) / dismiss(ボタン?)
//	goto("アプリ/文字/文字…", {fresh}) → アプリを開き（fresh なら閉じてから＝最初の画面から）、文字の部品を順に押して行く。行けた道は地図に残る
//	routes() → 地図に残っている道の一覧
//	scrollTo(q) → 画面の外の部品を見えるところまでスクロールして返す（goto は 0.6 秒見えなければ自分でする）
//	screen() → 見えている部品の一覧（[{type,label,value,x,y,w,h}]。丸ごと取るので遅い。探すのは find を使う）
//	log(…)   return 値
//
// 部品：{id, tap(), label(), value(), rect() → {x,y,w,h}, type()}
package script

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dop251/goja"
)

// Driver は WDA への頼み（道具と probe で中身が違う）。path の "{s}" はセッションに置き換える。
type Driver interface {
	WDA(ctx context.Context, method, path string, body any) ([]byte, error)
}

// Step は台本が動かした 1 手の記録（TIMELINE・ログに出す）。
type Step struct {
	Name string
	Ms   int64
	Err  string
}

type Options struct {
	Timeout time.Duration
	Libs    []string            // 先に読み込む台本（覚えた関数）
	Final   func(string) string // 押す部品の文字が「最後の一押し」ならその語（E。押さない）
	Check   func() error        // 1 手ごとに呼ぶ（スイッチが切れた・STOP など。エラーなら止める）
	OnStep  func(Step)
	// goto 用：アプリの名前（「設定」など）→ bundle。無ければ bundle をそのまま使う
	ResolveApp func(string) string
	// goto で行けた道（アプリ・押した文字の並び）を地図に残す
	OnRoute func(app string, path []string, ms int64)
	// routes() で返す、地図に残っている道
	Routes func() []string
}

type Result struct {
	Value string
	Out   []string
	Steps []Step
	Ms    int64
	Err   error
}

type runner struct {
	ctx  context.Context
	d    Driver
	vm   *goja.Runtime
	opt  Options
	res  *Result
	stop error
}

// Run は台本を動かす。台本の最後の return の値を Value に入れる。
func Run(ctx context.Context, d Driver, code string, opt Options) Result {
	if opt.Timeout <= 0 {
		opt.Timeout = 100 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, opt.Timeout)
	defer cancel()
	res := Result{}
	start := time.Now()
	vm := goja.New()
	r := &runner{ctx: ctx, d: d, vm: vm, opt: opt, res: &res}
	r.install()
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			vm.Interrupt("時間切れ（" + opt.Timeout.String() + "）")
		case <-done:
		}
	}()
	defer close(done)
	for i, lib := range opt.Libs {
		if _, err := vm.RunString(lib); err != nil {
			res.Err = fmt.Errorf("覚えた関数 %d 番目を読めない：%v", i+1, jsErr(err))
			res.Ms = time.Since(start).Milliseconds()
			return res
		}
	}
	v, err := vm.RunString("(function(){\n" + code + "\n})()")
	res.Ms = time.Since(start).Milliseconds()
	if err != nil {
		res.Err = jsErr(err)
		return res
	}
	if v != nil && !goja.IsUndefined(v) && !goja.IsNull(v) {
		res.Value = show(v.Export())
	}
	return res
}

func jsErr(err error) error {
	var ex *goja.Exception
	if errors.As(err, &ex) {
		return errors.New(ex.Error())
	}
	var ie *goja.InterruptedError
	if errors.As(err, &ie) {
		return fmt.Errorf("止めた：%v", ie.Value())
	}
	return err
}

func show(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return "null"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

// step：1 手を記録して動かす。失敗したら JS の例外にする
func (r *runner) step(name string, f func() (any, error)) goja.Value {
	if r.opt.Check != nil {
		if err := r.opt.Check(); err != nil {
			panic(r.vm.NewGoError(err))
		}
	}
	t := time.Now()
	v, err := f()
	s := Step{Name: name, Ms: time.Since(t).Milliseconds()}
	if err != nil {
		s.Err = err.Error()
	}
	r.res.Steps = append(r.res.Steps, s)
	if r.opt.OnStep != nil {
		r.opt.OnStep(s)
	}
	if err != nil {
		panic(r.vm.NewGoError(fmt.Errorf("%s：%v", name, err)))
	}
	if gv, ok := v.(goja.Value); ok {
		return gv
	}
	return r.vm.ToValue(v)
}

func (r *runner) wda(method, path string, body any) ([]byte, error) {
	return r.d.WDA(r.ctx, method, path, body)
}

// ---- 条件 ----

type query struct {
	Text    string `json:"text"`
	Partial bool   `json:"partial"`
	Type    string `json:"type"`
	ID      string `json:"id"`
	Visible *bool  `json:"visible"`
}

func predQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return strings.ReplaceAll(s, `'`, `\'`)
}

func (r *runner) toQuery(v goja.Value) query {
	var q query
	if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
		panic(r.vm.NewTypeError("探す条件がない"))
	}
	if s, ok := v.Export().(string); ok {
		q.Text = s
		return q
	}
	b, _ := json.Marshal(v.Export())
	_ = json.Unmarshal(b, &q)
	if q.Text == "" && q.Type == "" && q.ID == "" {
		panic(r.vm.NewTypeError("探す条件は text・type・id のどれかが要る"))
	}
	return q
}

func (q query) pred() string {
	var and []string
	if q.Text != "" {
		op := "=="
		if q.Partial {
			op = "CONTAINS"
		}
		t := predQuote(q.Text)
		and = append(and, fmt.Sprintf("(label %s '%s' OR name %s '%s' OR value %s '%s')", op, t, op, t, op, t))
	}
	if q.Type != "" {
		ty := q.Type
		if !strings.HasPrefix(ty, "XCUIElementType") {
			ty = "XCUIElementType" + ty
		}
		and = append(and, "type == '"+predQuote(ty)+"'")
	}
	if q.ID != "" {
		and = append(and, "identifier == '"+predQuote(q.ID)+"'")
	}
	// 見えるかを調べるのは文字で探すときだけ（種類だけで見えるものを全部探すと、WDA が 1 個ずつ調べて遅い。
	// 2026-12-05：StaticText 24 個で 8 秒）。visible を書けば、その通りにする
	if (q.Visible == nil && q.Text != "") || (q.Visible != nil && *q.Visible) {
		and = append(and, "visible == 1")
	}
	return strings.Join(and, " AND ")
}

func (q query) String() string {
	var p []string
	if q.Text != "" {
		p = append(p, "「"+q.Text+"」")
	}
	if q.Type != "" {
		p = append(p, q.Type)
	}
	if q.ID != "" {
		p = append(p, "id="+q.ID)
	}
	return strings.Join(p, " ")
}

func elementIDs(b []byte) []string {
	var v struct {
		Value []map[string]string `json:"value"`
	}
	_ = json.Unmarshal(b, &v)
	var ids []string
	for _, e := range v.Value {
		id := e["ELEMENT"]
		if id == "" {
			id = e["element-6066-11e4-a52e-4f735466cecf"]
		}
		if id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

func (r *runner) findIDs(q query) ([]string, error) {
	b, err := r.wda("POST", "/session/{s}/elements", map[string]any{"using": "predicate string", "value": q.pred()})
	if err != nil {
		return nil, err
	}
	return elementIDs(b), nil
}

func wdaValue(b []byte) any {
	var v struct {
		Value any `json:"value"`
	}
	_ = json.Unmarshal(b, &v)
	return v.Value
}

// ---- 部品 ----

func (r *runner) element(id string) *goja.Object {
	o := r.vm.NewObject()
	_ = o.Set("id", id)
	attr := func(name string) func() goja.Value {
		return func() goja.Value {
			b, err := r.wda("GET", "/session/{s}/element/"+id+"/attribute/"+name, nil)
			if err != nil {
				panic(r.vm.NewGoError(err))
			}
			return r.vm.ToValue(wdaValue(b))
		}
	}
	_ = o.Set("label", attr("label"))
	_ = o.Set("value", attr("value"))
	_ = o.Set("type", attr("type"))
	_ = o.Set("rect", func() goja.Value {
		b, err := r.wda("GET", "/session/{s}/element/"+id+"/rect", nil)
		if err != nil {
			panic(r.vm.NewGoError(err))
		}
		var v struct {
			Value struct {
				X      float64 `json:"x"`
				Y      float64 `json:"y"`
				Width  float64 `json:"width"`
				Height float64 `json:"height"`
			} `json:"value"`
		}
		_ = json.Unmarshal(b, &v)
		return r.vm.ToValue(map[string]any{"x": v.Value.X, "y": v.Value.Y, "w": v.Value.Width, "h": v.Value.Height})
	})
	_ = o.Set("tap", func() goja.Value { return r.tapID(id, "") })
	return o
}

// tapID：押す前に部品の文字を見て、最後の一押し（E）なら押さない
func (r *runner) tapID(id, known string) goja.Value {
	return r.step("押す "+known, func() (any, error) {
		label := known
		if r.opt.Final != nil {
			b, err := r.wda("GET", "/session/{s}/element/"+id+"/attribute/label", nil)
			if err == nil {
				if s, ok := wdaValue(b).(string); ok && s != "" {
					label = s
				}
			}
			if w := r.opt.Final(label); w != "" {
				return nil, fmt.Errorf("E（戻せない操作の最後の一押し）「%s」は Claude は押しません。押すのはカオル", label)
			}
		}
		_, err := r.wda("POST", "/session/{s}/element/"+id+"/click", map[string]any{})
		return nil, err
	})
}

// scrollIntoView：見えていない部品を探して、見えるところまでスクロールする
func (r *runner) scrollIntoView(q query) (string, error) {
	f := false
	q2 := q
	q2.Visible = &f
	ids, err := r.findIDs(q2)
	if err != nil {
		return "", err
	}
	if len(ids) > 0 {
		if _, err := r.wda("POST", "/session/{s}/wda/element/"+ids[0]+"/scroll", map[string]any{"toVisible": true}); err != nil {
			return "", err
		}
		return ids[0], nil
	}
	// 画面の外の行がまだ作られていない一覧（iOS 27 の設定など）：上になぞって見えるまで探す（8 回まで）。
	// 画面の高さは WDA の単位で 844（iPhone 16e）。真ん中あたりを上へ 300 なぞる
	for i := 0; i < 8; i++ {
		// 2026-12-05：300 ずつ・待ち 250 ミリ秒では「画面表示と明るさ」まで 5 秒かかった → 1 回で 450 なぞり、待ちを縮める
		if _, err := r.wda("POST", "/session/{s}/wda/dragfromtoforduration", map[string]any{"fromX": 195, "fromY": 680, "toX": 195, "toY": 230, "duration": 0.12}); err != nil {
			return "", err
		}
		time.Sleep(150 * time.Millisecond)
		if ids, err := r.findIDs(q); err == nil && len(ids) > 0 {
			return ids[0], nil
		}
	}
	return "", fmt.Errorf("%s は下へ 8 回なぞっても見つからない", q)
}

// ---- 関数を入れる ----

func (r *runner) install() {
	vm := r.vm
	set := func(name string, f any) { _ = vm.Set(name, f) }

	set("log", func(c goja.FunctionCall) goja.Value {
		var p []string
		for _, a := range c.Arguments {
			p = append(p, show(a.Export()))
		}
		r.res.Out = append(r.res.Out, strings.Join(p, " "))
		return goja.Undefined()
	})
	set("find", func(c goja.FunctionCall) goja.Value {
		q := r.toQuery(c.Argument(0))
		return r.step("探す "+q.String(), func() (any, error) {
			ids, err := r.findIDs(q)
			if err != nil {
				return nil, err
			}
			arr := make([]any, 0, len(ids))
			for _, id := range ids {
				arr = append(arr, r.element(id))
			}
			return vm.NewArray(arr...), nil
		})
	})
	set("first", func(c goja.FunctionCall) goja.Value {
		q := r.toQuery(c.Argument(0))
		return r.step("探す "+q.String(), func() (any, error) {
			ids, err := r.findIDs(q)
			if err != nil || len(ids) == 0 {
				return goja.Null(), err
			}
			return r.element(ids[0]), nil
		})
	})
	set("exists", func(c goja.FunctionCall) goja.Value {
		q := r.toQuery(c.Argument(0))
		return r.step("あるか "+q.String(), func() (any, error) {
			ids, err := r.findIDs(q)
			return len(ids) > 0, err
		})
	})
	set("tap", func(c goja.FunctionCall) goja.Value {
		a := c.Argument(0)
		if o, ok := a.(*goja.Object); ok {
			if id := o.Get("id"); id != nil && !goja.IsUndefined(id) {
				return r.tapID(id.String(), "")
			}
			if x, y := o.Get("x"), o.Get("y"); x != nil && y != nil && !goja.IsUndefined(x) {
				return r.step(fmt.Sprintf("押す (%v,%v)", x, y), func() (any, error) {
					_, err := r.wda("POST", "/session/{s}/wda/tap", map[string]any{"x": x.ToFloat(), "y": y.ToFloat()})
					return nil, err
				})
			}
		}
		q := r.toQuery(a)
		ids, err := r.findIDs(q)
		if err != nil {
			panic(vm.NewGoError(err))
		}
		if len(ids) == 0 {
			panic(vm.NewGoError(fmt.Errorf("%s が見つからない", q)))
		}
		return r.tapID(ids[0], q.Text)
	})
	set("type", func(c goja.FunctionCall) goja.Value {
		if len(c.Arguments) <= 1 {
			text := c.Argument(0).String()
			return r.step("打つ", func() (any, error) {
				_, err := r.wda("POST", "/session/{s}/wda/keys", map[string]any{"value": []string{text}})
				return nil, err
			})
		}
		q := r.toQuery(c.Argument(0))
		text := c.Argument(1).String()
		clear := false
		if o, ok := c.Argument(2).(*goja.Object); ok {
			clear = o.Get("clear") != nil && o.Get("clear").ToBoolean()
		}
		return r.step("打つ "+q.String(), func() (any, error) {
			ids, err := r.findIDs(q)
			if err != nil {
				return nil, err
			}
			if len(ids) == 0 {
				return nil, fmt.Errorf("入力欄 %s が見つからない", q)
			}
			if clear {
				if _, err := r.wda("POST", "/session/{s}/element/"+ids[0]+"/clear", map[string]any{}); err != nil {
					return nil, err
				}
			}
			_, err = r.wda("POST", "/session/{s}/element/"+ids[0]+"/value", map[string]any{"value": []string{text}})
			return nil, err
		})
	})
	set("read", func(c goja.FunctionCall) goja.Value {
		q := r.toQuery(c.Argument(0))
		return r.step("読む "+q.String(), func() (any, error) {
			ids, err := r.findIDs(q)
			if err != nil {
				return nil, err
			}
			if len(ids) == 0 {
				return goja.Null(), nil
			}
			for _, name := range []string{"value", "label"} {
				b, err := r.wda("GET", "/session/{s}/element/"+ids[0]+"/attribute/"+name, nil)
				if err != nil {
					return nil, err
				}
				if s, ok := wdaValue(b).(string); ok && s != "" {
					return s, nil
				}
			}
			return "", nil
		})
	})
	waitFor := func(c goja.FunctionCall, gone bool) goja.Value {
		q := r.toQuery(c.Argument(0))
		sec := 5.0
		if len(c.Arguments) > 1 {
			sec = c.Argument(1).ToFloat()
		}
		name := "待つ " + q.String()
		if gone {
			name = "消えるのを待つ " + q.String()
		}
		return r.step(name, func() (any, error) {
			deadline := time.Now().Add(time.Duration(sec * float64(time.Second)))
			for {
				ids, err := r.findIDs(q)
				if err != nil {
					return nil, err
				}
				if !gone && len(ids) > 0 {
					return r.element(ids[0]), nil
				}
				if gone && len(ids) == 0 {
					return true, nil
				}
				if time.Now().After(deadline) {
					return nil, fmt.Errorf("%.0f 秒待ったが%s", sec, map[bool]string{false: "出てこない", true: "消えない"}[gone])
				}
				select {
				case <-r.ctx.Done():
					return nil, r.ctx.Err()
				case <-time.After(150 * time.Millisecond):
				}
			}
		})
	}
	set("wait", func(c goja.FunctionCall) goja.Value { return waitFor(c, false) })
	set("gone", func(c goja.FunctionCall) goja.Value { return waitFor(c, true) })
	set("sleep", func(sec float64) {
		select {
		case <-r.ctx.Done():
		case <-time.After(time.Duration(sec * float64(time.Second))):
		}
	})
	set("swipe", func(c goja.FunctionCall) goja.Value {
		fx, fy, tx, ty := c.Argument(0).ToFloat(), c.Argument(1).ToFloat(), c.Argument(2).ToFloat(), c.Argument(3).ToFloat()
		dur := 0.2
		if len(c.Arguments) > 4 {
			dur = c.Argument(4).ToFloat()
		}
		w3c := false
		if o, ok := c.Argument(5).(*goja.Object); ok {
			w3c = o.Get("w3c") != nil && o.Get("w3c").ToBoolean()
		}
		return r.step(fmt.Sprintf("なぞる (%.0f,%.0f)→(%.0f,%.0f)", fx, fy, tx, ty), func() (any, error) {
			if w3c {
				_, err := r.wda("POST", "/session/{s}/actions", w3cSwipe(fx, fy, tx, ty, dur))
				return nil, err
			}
			_, err := r.wda("POST", "/session/{s}/wda/dragfromtoforduration", map[string]any{"fromX": fx, "fromY": fy, "toX": tx, "toY": ty, "duration": dur})
			return nil, err
		})
	})
	set("scroll", func(dir string) goja.Value {
		return r.step("スクロール "+dir, func() (any, error) {
			if dir != "up" && dir != "down" {
				return nil, fmt.Errorf(`"up" か "down"`)
			}
			_, err := r.wda("POST", "/session/{s}/wda/scroll", map[string]any{"direction": dir})
			return nil, err
		})
	})
	set("button", func(name string) goja.Value {
		return r.step("ボタン "+name, func() (any, error) {
			var err error
			switch name {
			case "home":
				_, err = r.wda("POST", "/wda/homescreen", map[string]any{})
			case "volumeup", "volumedown":
				_, err = r.wda("POST", "/session/{s}/wda/pressButton", map[string]any{"name": name})
			case "hide_keyboard":
				_, err = r.wda("POST", "/session/{s}/wda/keyboard/dismiss", map[string]any{})
			default:
				err = fmt.Errorf("home・volumeup・volumedown・hide_keyboard のどれか")
			}
			return nil, err
		})
	})
	appCall := func(what, path string) func(string) goja.Value {
		return func(bundle string) goja.Value {
			return r.step(what+" "+bundle, func() (any, error) {
				_, err := r.wda("POST", "/session/{s}/wda/apps/"+path, map[string]any{"bundleId": bundle})
				return nil, err
			})
		}
	}
	set("launch", appCall("開く", "launch"))
	set("activate", appCall("前に出す", "activate"))
	set("terminate", appCall("閉じる", "terminate"))
	set("app", func() goja.Value {
		return r.step("前のアプリ", func() (any, error) {
			b, err := r.wda("GET", "/wda/activeAppInfo", nil)
			if err != nil {
				return nil, err
			}
			if m, ok := wdaValue(b).(map[string]any); ok {
				return m["bundleId"], nil
			}
			return goja.Null(), nil
		})
	})
	set("alert", func() goja.Value {
		return r.step("確認の窓", func() (any, error) {
			b, err := r.wda("GET", "/session/{s}/alert/text", nil)
			if err != nil {
				return goja.Null(), nil // 窓が無いときはエラーで返る
			}
			return wdaValue(b), nil
		})
	})
	alertBtn := func(kind string) func(goja.FunctionCall) goja.Value {
		return func(c goja.FunctionCall) goja.Value {
			body := map[string]any{}
			label := ""
			if len(c.Arguments) > 0 {
				label = c.Argument(0).String()
				body["name"] = label
			}
			return r.step("確認の窓 "+kind+" "+label, func() (any, error) {
				if r.opt.Final != nil && label != "" && r.opt.Final(label) != "" {
					return nil, fmt.Errorf("E（戻せない操作の最後の一押し）「%s」は Claude は押しません。押すのはカオル", label)
				}
				_, err := r.wda("POST", "/session/{s}/alert/"+kind, body)
				return nil, err
			})
		}
	}
	set("accept", alertBtn("accept"))
	set("dismiss", alertBtn("dismiss"))
	set("goto", func(c goja.FunctionCall) goja.Value {
		path := c.Argument(0).String()
		fresh := false
		if o, ok := c.Argument(1).(*goja.Object); ok {
			fresh = o.Get("fresh") != nil && o.Get("fresh").ToBoolean()
		}
		parts := strings.Split(path, "/")
		var segs []string
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				segs = append(segs, p)
			}
		}
		if len(segs) == 0 {
			panic(vm.NewTypeError("goto には「アプリ/文字/…」が要る"))
		}
		t0 := time.Now()
		bundle := segs[0]
		if r.opt.ResolveApp != nil {
			if b := r.opt.ResolveApp(segs[0]); b != "" {
				bundle = b
			}
		}
		if fresh {
			r.step("閉じる "+bundle, func() (any, error) {
				_, err := r.wda("POST", "/session/{s}/wda/apps/terminate", map[string]any{"bundleId": bundle})
				return nil, err
			})
		}
		r.step("開く "+bundle, func() (any, error) {
			_, err := r.wda("POST", "/session/{s}/wda/apps/launch", map[string]any{"bundleId": bundle})
			return nil, err
		})
		for _, seg := range segs[1:] {
			q := query{Text: seg}
			var id string
			r.step("待つ 「"+seg+"」", func() (any, error) {
				start := time.Now()
				deadline := start.Add(5 * time.Second)
				scrolled := false
				for {
					ids, err := r.findIDs(q)
					if err != nil {
						return nil, err
					}
					if len(ids) > 0 {
						id = ids[0]
						return nil, nil
					}
					// 0.6 秒たっても見えなければ、画面の外にあるかを見て、あれば見えるところまでスクロールする（1 回だけ）
					if !scrolled && time.Since(start) > 600*time.Millisecond {
						scrolled = true
						if sid, err := r.scrollIntoView(q); err == nil {
							id = sid
							return nil, nil
						}
					}
					if time.Now().After(deadline) {
						return nil, fmt.Errorf("5 秒待ったが「%s」が出てこない（goto %s）", seg, path)
					}
					select {
					case <-r.ctx.Done():
						return nil, r.ctx.Err()
					case <-time.After(150 * time.Millisecond):
					}
				}
			})
			r.tapID(id, seg)
		}
		if r.opt.OnRoute != nil {
			r.opt.OnRoute(bundle, segs[1:], time.Since(t0).Milliseconds())
		}
		return goja.Undefined()
	})
	set("scrollTo", func(c goja.FunctionCall) goja.Value {
		q := r.toQuery(c.Argument(0))
		return r.step("見えるまでスクロール "+q.String(), func() (any, error) {
			if ids, err := r.findIDs(q); err == nil && len(ids) > 0 {
				return r.element(ids[0]), nil
			}
			id, err := r.scrollIntoView(q)
			if err != nil {
				return nil, err
			}
			return r.element(id), nil
		})
	})
	set("wdaSettings", func(c goja.FunctionCall) goja.Value {
		var m map[string]any
		if len(c.Arguments) > 0 {
			m, _ = c.Argument(0).Export().(map[string]any)
		}
		return r.step("WDA の設定", func() (any, error) {
			if m != nil {
				if _, err := r.wda("POST", "/session/{s}/appium/settings", map[string]any{"settings": m}); err != nil {
					return nil, err
				}
			}
			b, err := r.wda("GET", "/session/{s}/appium/settings", nil)
			if err != nil {
				return nil, err
			}
			return wdaValue(b), nil
		})
	})
	set("routes", func() goja.Value {
		if r.opt.Routes == nil {
			return vm.NewArray()
		}
		var out []any
		for _, x := range r.opt.Routes() {
			out = append(out, x)
		}
		return vm.NewArray(out...)
	})
	set("screen", func() goja.Value {
		return r.step("画面の部品（丸ごと）", func() (any, error) {
			b, err := r.wda("GET", "/source?format=json", nil)
			if err != nil {
				return nil, err
			}
			var root struct {
				Value node `json:"value"`
			}
			if err := json.Unmarshal(b, &root); err != nil {
				return nil, err
			}
			var out []any
			root.Value.walk(func(n node) {
				if !n.Visible() || (n.Label == "" && n.Value == "") {
					return
				}
				out = append(out, map[string]any{"type": strings.TrimPrefix(n.Type, "XCUIElementType"), "label": n.Label, "value": n.Value,
					"x": n.Rect.X, "y": n.Rect.Y, "w": n.Rect.Width, "h": n.Rect.Height})
			})
			return out, nil
		})
	})
}

// WDA の /source?format=json の 1 つ
type node struct {
	Type      string `json:"type"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	IsVisible any    `json:"isVisible"`
	Rect      struct {
		X      float64 `json:"x"`
		Y      float64 `json:"y"`
		Width  float64 `json:"width"`
		Height float64 `json:"height"`
	} `json:"rect"`
	Children []node `json:"children"`
}

func (n node) Visible() bool {
	switch v := n.IsVisible.(type) {
	case bool:
		return v
	case string:
		return v == "1" || v == "true"
	case float64:
		return v != 0
	}
	return true
}

func (n node) walk(f func(node)) {
	f(n)
	for _, c := range n.Children {
		c.walk(f)
	}
}

// Item は screen() の 1 つ。
type Item struct {
	Type  string  `json:"type"`
	Label string  `json:"label"`
	Value string  `json:"value"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
}

// ParseScreen は `return screen()` の値（JSON）を読む。
func ParseScreen(v string) ([]Item, error) {
	var items []Item
	err := json.Unmarshal([]byte(v), &items)
	return items, err
}

// w3cSwipe：W3C の指の動き（WDA の dragfromtoforduration は、なぞったあと画面が落ち着くまで 3 秒ほど待つため。2026-12-05）
func w3cSwipe(fx, fy, tx, ty, dur float64) map[string]any {
	return map[string]any{"actions": []any{map[string]any{
		"type": "pointer", "id": "finger1", "parameters": map[string]any{"pointerType": "touch"},
		"actions": []any{
			map[string]any{"type": "pointerMove", "duration": 0, "x": fx, "y": fy},
			map[string]any{"type": "pointerDown", "button": 0},
			map[string]any{"type": "pointerMove", "duration": int(dur * 1000), "x": tx, "y": ty},
			map[string]any{"type": "pointerUp", "button": 0},
		},
	}}}
}
