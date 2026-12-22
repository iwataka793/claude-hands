package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// スマホの代わり：P-256 の鍵で、HandsKey と同じ文に署名する
type fakePhone struct{ k *ecdsa.PrivateKey }

func newFakePhone(t *testing.T) fakePhone {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return fakePhone{k}
}

func (f fakePhone) pub() string {
	return base64.StdEncoding.EncodeToString(elliptic.Marshal(elliptic.P256(), f.k.X, f.k.Y)) //nolint:staticcheck
}

func (f fakePhone) sign(m phoneMsg) phoneMsg {
	h := sha256.Sum256([]byte(m.signText()))
	s, _ := ecdsa.SignASN1(rand.Reader, f.k, h[:])
	m.Sig = base64.StdEncoding.EncodeToString(s)
	return m
}

func TestSealOpen(t *testing.T) {
	code := newPairCode()
	if len(code) != 16 {
		t.Fatalf("コードの長さ %d", len(code))
	}
	s, err := seal(code, map[string]string{"a": "頼み"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := openBox(showCode(code), s) // 区切りがあっても同じ
	if err != nil || string(b) != `{"a":"頼み"}` {
		t.Fatalf("開けない %v %s", err, b)
	}
	if _, err := openBox(newPairCode(), s); err == nil {
		t.Fatal("違うコードで開けてしまった")
	}
	if topicOf(code, "q") == topicOf(code, "a") || len(topicOf(code, "q")) != 28 {
		t.Fatal("話題の名前がおかしい")
	}
}

func TestCheckSigned(t *testing.T) {
	ph, other := newFakePhone(t), newFakePhone(t)
	now := time.Now()
	base := phoneMsg{T: "answer", ID: "abc", Kind: "pc-operate", Answer: "allow", At: now.UnixMilli()}
	var seen seenSet
	if why := checkSigned(ph.pub(), ph.sign(base), now, &seen); why != "" {
		t.Fatalf("正しい返事が通らない：%s", why)
	}
	if why := checkSigned(ph.pub(), ph.sign(base), now, &seen); why != "使い回し" {
		t.Fatalf("使い回しが通った：%q", why)
	}
	cases := map[string]phoneMsg{
		"署名なし": base,
		"違う鍵":  other.sign(base),
		"中身の書き換え": func() phoneMsg {
			m := ph.sign(phoneMsg{T: "answer", ID: "x1", Kind: "pc-operate", Answer: "deny", At: now.UnixMilli()})
			m.Answer = "allow"
			return m
		}(),
		"種類の書き換え": func() phoneMsg {
			m := ph.sign(phoneMsg{T: "answer", ID: "x2", Kind: "pc-view", Answer: "allow", At: now.UnixMilli()})
			m.Kind = "pc-allow"
			return m
		}(),
		"古い":   ph.sign(phoneMsg{T: "answer", ID: "x3", Kind: "pc-view", Answer: "allow", At: now.Add(-6 * time.Minute).UnixMilli()}),
		"先の時刻": ph.sign(phoneMsg{T: "answer", ID: "x4", Kind: "pc-view", Answer: "allow", At: now.Add(3 * time.Minute).UnixMilli()}),
		"番号なし": ph.sign(phoneMsg{T: "cmd", Cmd: "claude-mode", At: now.UnixMilli()}),
	}
	for name, m := range cases {
		if why := checkSigned(ph.pub(), m, now, &seen); why == "" {
			t.Errorf("%s が通ってしまった", name)
		}
	}
	if why := checkSigned("", ph.sign(base), now, nil); why == "" {
		t.Error("登録なしで通った")
	}
	c := ph.sign(phoneMsg{T: "cmd", Cmd: "mode", Arg: "pc:operate", N: "n1", At: now.UnixMilli()})
	if why := checkSigned(ph.pub(), c, now, &seen); why != "" {
		t.Fatalf("命令が通らない：%s", why)
	}
	c2 := c
	c2.Arg = "web:operate"
	if why := checkSigned(ph.pub(), c2, now, &seen); why == "" {
		t.Error("命令の書き換えが通った")
	}
	if fingerprint(ph.pub()) == fingerprint(other.pub()) || len(fingerprint(ph.pub())) != 11 {
		t.Error("指紋がおかしい")
	}
}

func TestPhoneAllowCheck(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HANDS_KEYS_DIR", dir)
	ph := newFakePhone(t)
	now := time.Now()
	f := filepath.Join(dir, "phone-allow.json")
	put := func(m phoneMsg) {
		b, _ := json.Marshal(m)
		_ = os.WriteFile(f, b, 0o644)
	}
	put(ph.sign(phoneMsg{T: "answer", ID: "a1", Kind: "pc-allow", Answer: "allow", At: now.UnixMilli()}))
	if _, why := phoneAllowCheck(f, now); why == "" {
		t.Fatal("登録なしで通った")
	}
	_ = os.WriteFile(filepath.Join(dir, "phone.pub"), []byte(ph.pub()), 0o644)
	m, why := phoneAllowCheck(f, now)
	if why != "" {
		t.Fatalf("正しい ALLOW が通らない：%s", why)
	}
	_ = phoneAllowMarkUsed(m.ID)
	if _, why := phoneAllowCheck(f, now); why != "使い回し" {
		t.Fatalf("使い回しが通った：%q", why)
	}
	put(ph.sign(phoneMsg{T: "answer", ID: "a5", Kind: "pc-operate+pc-allow", Answer: "allow", At: now.UnixMilli()}))
	if _, why := phoneAllowCheck(f, now); why != "" {
		t.Fatal("まとめた ALLOW が通らない：" + why)
	}
	put(ph.sign(phoneMsg{T: "answer", ID: "a6", Kind: "iphone-operate+pc-operate", Answer: "allow", At: now.UnixMilli()}))
	if _, why := phoneAllowCheck(f, now); why == "" {
		t.Fatal("ALLOW の入っていないまとめた許可で通った")
	}
	put(ph.sign(phoneMsg{T: "answer", ID: "a2", Kind: "pc-operate", Answer: "allow", At: now.UnixMilli()}))
	if _, why := phoneAllowCheck(f, now); why == "" {
		t.Fatal("ALLOW でない許可で通った")
	}
	put(newFakePhone(t).sign(phoneMsg{T: "answer", ID: "a3", Kind: "pc-allow", Answer: "allow", At: now.UnixMilli()}))
	if _, why := phoneAllowCheck(f, now); why == "" {
		t.Fatal("違う鍵で通った")
	}
	// スマホから自分で出す ALLOW 10 分（cmd allow-now）。2026-12-19
	put(ph.sign(phoneMsg{T: "cmd", Cmd: "allow-now", N: "n1", At: now.UnixMilli()}))
	m, why = phoneAllowCheck(f, now)
	if why != "" {
		t.Fatalf("ALLOW 10 分が通らない：%s", why)
	}
	_ = phoneAllowMarkUsed(m.useID())
	if _, why := phoneAllowCheck(f, now); why != "使い回し" {
		t.Fatalf("ALLOW 10 分の使い回しが通った：%q", why)
	}
	put(ph.sign(phoneMsg{T: "cmd", Cmd: "claude-mode", N: "n2", At: now.UnixMilli()}))
	if _, why := phoneAllowCheck(f, now); why == "" {
		t.Fatal("ALLOW でない命令で通った")
	}
	cm := ph.sign(phoneMsg{T: "cmd", Cmd: "allow-now", N: "n3", At: now.UnixMilli()})
	cm.N = "n4" // 署名のあとで番号を書き換えた
	put(cm)
	if _, why := phoneAllowCheck(f, now); why == "" {
		t.Fatal("書き換えた命令で通った")
	}
}
