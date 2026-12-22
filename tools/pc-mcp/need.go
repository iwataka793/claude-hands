package main

// 許可の頼みを 1 回にまとめる（2026-12-22 カオル）。
// 今までは、足りないものに 1 つ当たるたびに頼んでいた（オフ → 見るだけ → 操作 → ALLOW で最大 3 回）。
// ここでは、道具の引数から「この呼び出しには最後まで何が要るか」を先に見分けて、足りない分を 1 つの頼みにする。
// 決めるのは今までどおり常駐役の守り（ここは見分けるだけで、何も通さない）。見分けられないもの（いま前にある窓・開いているページなど）は、
// 今までどおり当たったときに頼む。

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type needs struct {
	pc, web, iphone Mode
	allow           bool
	what            string // ALLOW が要る理由（窓の WHAT）
}

func (n *needs) addAllow(what string) {
	n.allow = true
	if what != "" && !strings.Contains(n.what, what) {
		n.what = joinWhat([]string{n.what, what})
	}
}

func (n *needs) path(path string, modify bool) {
	cls, _ := pathClass(path)
	if cls == "sensitive" || (cls == "system" && modify) {
		n.addAllow(pathWhat(cls, sensitivePathRe.FindString(matchForm(normPath(path))), modify))
	}
}

func (n *needs) url(u string) {
	u = strings.TrimSpace(u)
	if u != "" && !strings.Contains(u, ":") {
		u = "https://" + u
	}
	if t := (targetInfo{URL: u}); pageNeedsAllow(t) != "" {
		n.addAllow(pageWhat(t, "を開く"))
	}
}

const jsWhat = "ページのクッキー・保存領域・パスワードを読む・変える（JavaScript）"

// psNeed：pc_powershell の台本に要るもの（powershell() の決まりと同じ順）。守りで止まる台本は、余分な許可を頼まない
func psNeed(info scriptInfo, src string, real bool) needs {
	n := needs{pc: ModeView}
	block, needAllow, viewNG, what := checkScriptWhat(info, src)
	if !real && (viewNG != "" || block == tryMsg) { // 箱で動かす
		block, needAllow, what = boxScriptCheck(info, src)
		viewNG = "箱"
	}
	if block != "" {
		return n
	}
	if viewNG != "" {
		n.pc = ModeOperate
	}
	if needAllow != "" {
		n.addAllow(what)
	}
	return n
}

func planNeeds(tool string, in any, inspect func(string) (scriptInfo, error)) needs {
	b, _ := json.Marshal(in)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	str := func(k string) string { s, _ := m[k].(string); return s }
	var n needs
	if isBrowserTool(tool) {
		n.web = toolNeed[tool]
	} else {
		n.pc = toolNeed[tool]
	}
	act := strings.ToLower(strings.TrimSpace(str("action")))
	switch tool {
	case "pc_powershell":
		if info, err := inspect(str("script")); err == nil {
			real, _ := m["real"].(bool)
			return psNeed(info, str("script"), real)
		}
	case "pc_try":
		if s := str("script"); s != "" && (act == "" || act == "run") {
			if info, err := inspect(s); err == nil {
				if block, need, what := boxScriptCheck(info, s); block == "" && need != "" {
					n.addAllow(what)
				}
			}
		}
	case "pc_files":
		if act == "read" {
			n.path(str("path"), false)
		}
	case "pc_open":
		t, args := str("target"), str("args")
		if openRuns(t, args) == "" && !strings.Contains(t, "://") {
			n.path(t, false)
		}
		if w := sensitiveWindowRe.FindString(t + " " + args); w != "" {
			n.addAllow("「" + w + "」にかかわりそうなものを開く")
		} else if strings.Contains(strings.ToLower(args), "runas") {
			n.addAllow("アプリを管理者として開く（UAC）")
		}
	case "pc_trash":
		ps, _ := m["paths"].([]any)
		for _, p := range ps {
			if s, ok := p.(string); ok {
				n.path(s, true)
			}
		}
	case "hands":
		switch act {
		case "undo", "save":
			n.pc = ModeOperate
		case "start":
			xs, _ := m["need"].([]any)
			for _, x := range xs {
				s, _ := x.(string)
				n.add(s)
			}
		}
	case "browser_tabs":
		if act != "" && act != "list" {
			n.web = ModeOperate
		}
		if act == "new" {
			n.url(str("url"))
		}
	case "browser_js":
		if jsAllowRe.MatchString(str("code")) {
			n.addAllow(jsWhat)
		}
	case "browser_do":
		n.steps(m["steps"])
	}
	return n
}

// steps：ブラウザの手の並び（if・repeat の中も）にある goto と js
func (n *needs) steps(v any) {
	xs, _ := v.([]any)
	for _, x := range xs {
		st, _ := x.(map[string]any)
		if u, ok := st["goto"].(string); ok {
			n.url(u)
		}
		if c, ok := st["js"].(string); ok && jsAllowRe.MatchString(c) {
			n.addAllow(jsWhat)
		}
		for _, k := range []string{"if", "repeat"} {
			if in, ok := st[k].(map[string]any); ok {
				n.steps(in["then"])
				n.steps(in["else"])
				n.steps(in["steps"])
			}
		}
	}
}

// add：hands start の need の 1 つ
func (n *needs) add(s string) bool {
	raise := func(m *Mode, to Mode) bool {
		if *m < to {
			*m = to
		}
		return true
	}
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "pc-view":
		return raise(&n.pc, ModeView)
	case "pc-operate":
		return raise(&n.pc, ModeOperate)
	case "iphone-view":
		return raise(&n.iphone, ModeView)
	case "iphone-operate":
		return raise(&n.iphone, ModeOperate)
	case "browser-view":
		return raise(&n.web, ModeView)
	case "browser-operate":
		return raise(&n.web, ModeOperate)
	case "allow":
		n.addAllow("")
		return true
	}
	return false
}

// have：今のスイッチと ALLOW
type have struct {
	pc, web, iphone Mode
	allow           bool
}

func iphoneDir() string { return filepath.Join(os.Getenv("USERPROFILE"), "devkit", "iphone-mcp") }

func haveNow() have {
	st, bst := NewState(stateDir(), 0), NewState(browserDir(), 0)
	st.revokers = []string{bst.path("mode.txt")}
	ok, _ := st.Allowed()
	h := have{pc: st.Mode(), web: bst.Mode(), allow: ok}
	if os.Getenv("USERPROFILE") != "" {
		if _, err := os.Stat(iphoneDir()); err == nil {
			h.iphone = NewState(iphoneDir(), 0).Mode()
		}
	}
	return h
}

// comboKind：足りない分だけの頼みの種類（窓の kindParts と同じ書き方・同じ順）。足りていれば ""
func comboKind(n needs, h have) string {
	var out []string
	one := func(name string, need, cur Mode) bool {
		if need <= cur {
			return false
		}
		out = append(out, name+map[Mode]string{ModeView: "-view", ModeOperate: "-operate"}[need])
		return true
	}
	one("iphone", n.iphone, h.iphone)
	sw := one("pc", n.pc, h.pc)
	sw = one("browser", n.web, h.web) || sw
	if n.allow && (!h.allow || sw) { // PC・ブラウザのスイッチを切り替えると ALLOW は取り消しになるので、一緒に頼む
		out = append(out, "pc-allow")
	}
	return strings.Join(out, "+")
}

// granted：頼んだものが全部入ったか
func granted(ctx context.Context, n needs) bool {
	h := haveNow()
	if h.pc < n.pc || h.web < n.web || h.iphone < n.iphone || (n.allow && !h.allow) {
		return false
	}
	if n.pc > ModeOff || n.web > ModeOff {
		_, err := callAgent(ctx, "pc_status", noIn{}, 5*time.Second)
		return err == nil
	}
	return true
}

// inspectHere：台本を読み分ける（文法を調べるだけで、動かさない）。常駐役が止まっているときのため、道具の側で 1 回だけ PowerShell を起こす
func inspectHere(ctx context.Context) func(string) (scriptInfo, error) {
	return func(src string) (scriptInfo, error) {
		if !canAsk() { // 頼めないとき（試験・Windows でない）は調べない
			return scriptInfo{}, fmt.Errorf("頼めない")
		}
		r := NewRunner()
		defer r.Close()
		return (&Agent{ps: r}).inspect(ctx, src)
	}
}

// askNeeds：足りない分を 1 回で頼んで待つ。
// 返り値：頼んだか（足りていれば・頼めなければ false）・通らなかった理由
func askNeeds(ctx context.Context, tool, what string, n needs, in any) (asked bool, why string) {
	return askKind(ctx, comboKind(n, haveNow()), tool, what, n, in)
}

func askKind(ctx context.Context, kind, tool, what string, n needs, in any) (bool, string) {
	if kind == "" {
		return false, ""
	}
	if n.what != "" {
		what = n.what
	}
	asked, msg := askFor(kind, tool, what, in)
	if msg != "" || !asked {
		return false, msg
	}
	if ok, w := waitKaoru(kind, askWait, func() bool { return granted(ctx, n) }); !ok {
		return true, w
	}
	return true, ""
}

// askNeedsDown：常駐役が止まっているのにスイッチのファイルは入ったまま、のとき（agentDown）は、同じ強さでもう一度頼む（窓が常駐役を起こす）
func askNeedsDown(ctx context.Context, tool string, n needs, in any, agentDown bool) (bool, string) {
	if agentDown && comboKind(n, haveNow()) == "" {
		h := haveNow()
		if isBrowserTool(tool) {
			h.web = ModeOff
		} else {
			h.pc = ModeOff
		}
		return askKind(ctx, comboKind(n, h), tool, actionOf(tool), n, in)
	}
	return askNeeds(ctx, tool, actionOf(tool), n, in)
}
