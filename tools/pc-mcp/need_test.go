package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPlanNeeds(t *testing.T) {
	infos := map[string]scriptInfo{
		"Get-Date":                  {Cmds: []string{"Get-Date"}},
		"mkdir x":                   {Cmds: []string{"New-Item"}},
		"Invoke-WebRequest u":       {Cmds: []string{"Invoke-WebRequest"}},
		"cmdkey /list":              {Cmds: []string{"cmdkey"}},
		"Get-ItemProperty HKLM:\\x": {Cmds: []string{"Get-ItemProperty"}},
		`Set-Content C:\ProgramData\pc-agent\mode.txt operate`: {Cmds: []string{"Set-Content"}},
	}
	insp := func(s string) (scriptInfo, error) {
		i, ok := infos[s]
		if !ok {
			return i, errors.New("知らない台本：" + s)
		}
		return i, nil
	}
	type m = map[string]any
	off := have{}
	for _, c := range []struct {
		name, tool string
		in         any
		now        have
		want       string
	}{
		{"読むだけ", "pc_powershell", m{"script": "Get-Date"}, off, "pc-view"},
		{"箱で変える", "pc_powershell", m{"script": "mkdir x"}, off, "pc-operate"},
		{"箱の中の通信は許可なし", "pc_powershell", m{"script": "Invoke-WebRequest u"}, off, "pc-operate"},
		{"本物で落とす", "pc_powershell", m{"script": "Invoke-WebRequest u", "real": true}, off, "pc-operate+pc-allow"},
		{"本物で落とす・今は見るだけ", "pc_powershell", m{"script": "Invoke-WebRequest u", "real": true}, have{pc: ModeView}, "pc-operate+pc-allow"},
		{"本物で落とす・スイッチはある", "pc_powershell", m{"script": "Invoke-WebRequest u", "real": true}, have{pc: ModeOperate}, "pc-allow"},
		{"切り替えると ALLOW は消えるので一緒に", "pc_powershell", m{"script": "Invoke-WebRequest u", "real": true}, have{pc: ModeView, allow: true}, "pc-operate+pc-allow"},
		{"全部ある", "pc_powershell", m{"script": "Invoke-WebRequest u", "real": true}, have{pc: ModeOperate, allow: true}, ""},
		{"読むだけで許可が要る", "pc_powershell", m{"script": "Get-ItemProperty HKLM:\\x"}, off, "pc-view+pc-allow"},
		{"箱でも資格情報は許可", "pc_powershell", m{"script": "cmdkey /list"}, off, "pc-operate+pc-allow"},
		{"守りで止まるものには余分に頼まない", "pc_powershell", m{"script": `Set-Content C:\ProgramData\pc-agent\mode.txt operate`, "real": true}, off, "pc-view"},
		{"読めない台本は今までどおり", "pc_powershell", m{"script": "???"}, off, "pc-view"},
		{"鍵の場所を読む", "pc_files", m{"action": "read", "path": `C:\Users\x\.ssh\id_ed25519`}, off, "pc-view+pc-allow"},
		{"ふつうのファイル", "pc_files", m{"action": "read", "path": `C:\Users\x\a.txt`}, off, "pc-view"},
		{"消す", "pc_trash", m{"paths": []string{`C:\Users\x\a.txt`}}, off, "pc-operate"},
		{"起動時に動くものの場所を消す", "pc_trash", m{"paths": []string{`C:\Users\x\a.txt`, `C:\Users\x\Start Menu\Programs\Startup\x.lnk`}}, off, "pc-operate+pc-allow"},
		{"タブを見る", "browser_tabs", m{}, off, "browser-view"},
		{"銀行を開く", "browser_tabs", m{"action": "new", "url": "https://bank.example.com/login"}, off, "browser-operate+pc-allow"},
		{"手の中で開く", "browser_do", m{"steps": []any{m{"if": m{"text": "x", "then": []any{m{"goto": "https://bank.example.com/login"}}}}}}, off, "browser-operate+pc-allow"},
		{"作業の始まり", "hands", handsIn{Action: "start", Title: "x", Need: []string{"allow", "pc-operate", "iphone-operate"}}, off, "iphone-operate+pc-operate+pc-allow"},
		{"作業の始まり・iPhone はある", "hands", handsIn{Action: "start", Title: "x", Need: []string{"pc-operate", "iphone-view"}}, have{iphone: ModeOperate}, "pc-operate"},
	} {
		n := planNeeds(c.tool, c.in, insp)
		if g := comboKind(n, c.now); g != c.want {
			t.Errorf("%s：%q（%q のはず）", c.name, g, c.want)
		}
		if strings.Contains(c.want, "allow") && c.tool != "hands" && n.what == "" {
			t.Errorf("%s：窓に出す説明が無い", c.name)
		}
	}
	if new(needs).add("pc-allow2") || new(needs).add("") {
		t.Error("知らない need")
	}
}

// 通しの試し：常駐役（まね）が止まっている所から、頼みが 1 回だけ出て、許可されたら道具が動く
func TestOneAsk(t *testing.T) {
	h := t.TempDir()
	t.Setenv("USERPROFILE", h)
	t.Setenv("PC_AGENT_DIR", filepath.Join(h, "devkit", "pc-agent"))
	t.Setenv("PC_BROWSER_DIR", filepath.Join(h, "devkit", "browser"))
	t.Setenv("PC_AGENT_ALLOW_DIR", filepath.Join(h, "allow"))
	t.Setenv("DEVKIT_NO_ASK", "")
	os.Unsetenv("DEVKIT_NO_ASK")
	_ = os.MkdirAll(iphoneDir(), 0o755)
	_ = os.MkdirAll(allowDir(), 0o755)
	_ = os.MkdirAll(stateDir(), 0o755)
	_ = os.WriteFile(filepath.Join(stateDir(), "token.txt"), []byte("t"), 0o644)
	mode := func(dir, m string) { _ = os.WriteFile(filepath.Join(dir, "mode.txt"), []byte(m), 0o644) }

	calls := 0
	agent := func() { // まねの常駐役
		ln, err := net.Listen("tcp", agentAddr)
		if err != nil {
			t.Error(err)
			return
		}
		srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var q struct{ Tool string }
			_ = json.NewDecoder(r.Body).Decode(&q)
			rep := okText("できた")
			if q.Tool == "pc_trash" {
				calls++
				if hv := haveNow(); hv.pc < ModeOperate {
					rep = errText("スイッチが「見るだけ」なので操作できません")
				} else if !hv.allow {
					rep = errText("%s", allowMsg("x")).needs("x")
				}
			}
			_ = json.NewEncoder(w).Encode(rep)
		})}
		go func() { _ = srv.Serve(ln) }()
		t.Cleanup(func() { _ = srv.Close() })
	}
	var asks []askRequest
	stop := make(chan struct{})
	defer close(stop)
	go func() { // まねの窓：頼みが来たら、その中身だけを入れる
		for {
			select {
			case <-stop:
				return
			case <-time.After(50 * time.Millisecond):
			}
			fs, _ := filepath.Glob(filepath.Join(requestDir(), "*.txt"))
			for _, f := range fs {
				b, _ := os.ReadFile(f)
				var r askRequest
				if json.Unmarshal(b, &r) != nil || os.Remove(f) != nil {
					continue
				}
				if len(asks) == 0 {
					agent()
				}
				for _, k := range strings.Split(r.Kind, "+") {
					switch k {
					case "pc-operate":
						mode(stateDir(), "operate")
					case "iphone-operate":
						mode(iphoneDir(), "operate")
					case "pc-allow":
						time.Sleep(30 * time.Millisecond)
						_ = os.WriteFile(allowFile(), []byte("allow"), 0o644)
					}
				}
				asks = append(asks, r)
			}
		}
	}()
	type trashIn struct {
		whyArg
		Paths []string `json:"paths"`
	}
	res, _, _ := forward[trashIn]("pc_trash", 5*time.Second)(context.Background(), nil,
		trashIn{whyArg{"起動時に動く古いショートカットを消します。頼まれた作業の片付けです。"}, []string{`C:\Users\x\Start Menu\Programs\Startup\x.lnk`}})
	b, _ := json.Marshal(res)
	if res.IsError || !strings.Contains(string(b), "できた") {
		t.Fatalf("通らなかった：%s", b)
	}
	if len(asks) != 1 || asks[0].Kind != "pc-operate+pc-allow" || asks[0].What == actionOf("pc_trash") || calls != 1 {
		t.Fatalf("頼み %d 回・呼び出し %d 回：%+v", len(asks), calls, asks)
	}
	// 作業の始まりに iPhone も：足りない iPhone だけを頼む
	res, _, _ = forward[handsIn]("hands", 5*time.Second)(context.Background(), nil,
		handsIn{whyArg: whyArg{"スマホの表示を確かめて直す作業を始めます。"}, Action: "start", Title: "作業 A", Need: []string{"pc-operate", "iphone-operate"}})
	if res.IsError || len(asks) != 2 || asks[1].Kind != "iphone-operate" || !strings.Contains(asks[1].What, "作業 A") {
		b, _ := json.Marshal(res)
		t.Fatalf("%s %+v", b, asks)
	}
}
