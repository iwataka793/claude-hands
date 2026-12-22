package main

// スマホの承認アプリ（HandsKey）とのやりとりの中身（Wails・Win32・ネットを使わない部分）。docs/REMOTE-DESIGN.md の 4。
//   - 合言葉（つなぐコード）：PC の窓が作り、カオルがスマホに打つ。中継（ntfy）の話題の名前と、中身の暗号の鍵はここから作る
//   - スマホの鍵：iPhone の Secure Enclave の P-256。秘密の鍵はスマホの外に出ない。PC は確かめる側の鍵（phone.pub）だけを
//     %ProgramData%\claude-hands\keys に置く（管理者だけが書ける。置くときは UAC）
//   - 許可・断る・スイッチを入れる・Claude モードは、スマホの署名（Face ID のたび）が合ったものだけ受け付ける
//     署名には頼みの番号・時刻を入れる。使い回し・5 分より古いものは捨てる
//   - 署名なしで受け付けるのは、害のないもの（様子を聞く・全部オフ）だけ

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	phoneMaxAge  = 5 * time.Minute // 署名の時刻がこれより古い返事は捨てる
	phoneAskSecs = 170             // スマホがつながっているときの返事の待ち時間（スイッチ・ALLOW とも）
	ntfyBase     = "https://ntfy.sh"
)

// ---- 合言葉と話題 ----

// newPairCode：16 文字（A-Z と 2-7）。画面には 4 文字ずつ区切って出す
func newPairCode() string {
	b := make([]byte, 10)
	_, _ = rand.Read(b)
	return base32.StdEncoding.EncodeToString(b)
}

func normCode(c string) string {
	c = strings.ToUpper(strings.TrimSpace(c))
	c = strings.NewReplacer("-", "", " ", "", "　", "").Replace(c)
	return c
}

func showCode(c string) string {
	c = normCode(c)
	var parts []string
	for i := 0; i < len(c); i += 4 {
		j := i + 4
		if j > len(c) {
			j = len(c)
		}
		parts = append(parts, c[i:j])
	}
	return strings.Join(parts, "-")
}

// topicOf：中継の話題の名前。q＝PC→スマホ（頼み・様子）、a＝スマホ→PC（返事・命令）、n＝通知（ntfy のアプリで受ける）
func topicOf(code, which string) string {
	h := sha256.Sum256([]byte("claude-hands-topic-v1\n" + which + "\n" + normCode(code)))
	return "chr-" + hex.EncodeToString(h[:])[:24]
}

func boxKey(code string) []byte {
	h := sha256.Sum256([]byte("claude-hands-remote-v1\n" + normCode(code)))
	return h[:]
}

// seal・open：AES-GCM（前に 12 バイトの nonce）。iPhone の CryptoKit の AES.GCM.SealedBox.combined と同じ並び
func seal(code string, v any) (string, error) {
	pt, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	blk, _ := aes.NewCipher(boxKey(code))
	g, _ := cipher.NewGCM(blk)
	n := make([]byte, g.NonceSize())
	_, _ = rand.Read(n)
	return base64.StdEncoding.EncodeToString(g.Seal(n, n, pt, nil)), nil
}

func openBox(code, s string) ([]byte, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return nil, err
	}
	blk, _ := aes.NewCipher(boxKey(code))
	g, _ := cipher.NewGCM(blk)
	if len(b) < g.NonceSize()+g.Overhead() {
		return nil, errors.New("短すぎる")
	}
	return g.Open(nil, b[:g.NonceSize()], b[g.NonceSize():], nil)
}

// ---- スマホから来るもの ----

type phoneMsg struct {
	T      string `json:"t"`      // answer・cmd・pair
	ID     string `json:"id"`     // answer：頼みの番号
	Kind   string `json:"kind"`   // answer：頼みの種類
	Answer string `json:"answer"` // answer：allow・deny
	Cmd    string `json:"cmd"`    // cmd：status・all-off・mode・claude-mode・sleep・watch・allow-now・auto・try・undo・check-close
	Arg    string `json:"arg"`    // cmd mode：pc:view など
	N      string `json:"n"`      // cmd：使い捨ての番号
	Pub    string `json:"pub"`    // pair：確かめる側の鍵（X9.63・base64）
	Name   string `json:"name"`   // pair
	At     int64  `json:"at"`     // 署名した時刻（ミリ秒）
	Sig    string `json:"sig"`    // ECDSA P-256 SHA-256（DER・base64）
}

// signText：スマホが署名する文（HandsKey の Proto.swift と同じ）
func (m phoneMsg) signText() string {
	at := itoa64(m.At)
	switch m.T {
	case "answer":
		return strings.Join([]string{"claude-hands-phone-v1", "answer", m.ID, m.Kind, m.Answer, at}, "\n")
	case "cmd":
		return strings.Join([]string{"claude-hands-phone-v1", "cmd", m.Cmd, m.Arg, m.N, at}, "\n")
	case "pair":
		return strings.Join([]string{"claude-hands-phone-v1", "pair", m.Pub, at}, "\n")
	}
	return ""
}

func itoa64(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func parsePub(b64 string) (*ecdsa.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil {
		return nil, err
	}
	x, y := elliptic.Unmarshal(elliptic.P256(), raw) //nolint:staticcheck // X9.63 の 65 バイト（iPhone の SecKeyCopyExternalRepresentation）
	if x == nil {
		return nil, errors.New("鍵の形が違う")
	}
	return &ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}, nil
}

// fingerprint：鍵の指紋（スマホの画面と同じ 4 組。HandsKey の KeyStore.fingerprint と同じ）
func fingerprint(b64 string) string {
	raw, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	h := sha256.Sum256(raw)
	var p []string
	for _, c := range h[:4] {
		p = append(p, strings.ToUpper(hex.EncodeToString([]byte{c})))
	}
	return strings.Join(p, "-")
}

// sigOK：pub の鍵で m の署名が合うか
func sigOK(pubB64 string, m phoneMsg) bool {
	pub, err := parsePub(pubB64)
	if err != nil || m.Sig == "" {
		return false
	}
	sig, err := base64.StdEncoding.DecodeString(m.Sig)
	if err != nil {
		return false
	}
	h := sha256.Sum256([]byte(m.signText()))
	return ecdsa.VerifyASN1(pub, h[:], sig)
}

// checkSigned：登録したスマホの鍵で署名が合い、時刻が新しく、使い回しでないか（"" なら通る。ほかは捨てた理由）
func checkSigned(pubB64 string, m phoneMsg, now time.Time, seen *seenSet) string {
	if pubB64 == "" {
		return "スマホがまだ登録されていない"
	}
	if (m.T == "answer" && m.ID == "") || (m.T == "cmd" && m.N == "") {
		return "番号が無い"
	}
	if !sigOK(pubB64, m) {
		return "署名が合わない"
	}
	at := time.UnixMilli(m.At)
	if now.Sub(at) > phoneMaxAge || at.Sub(now) > time.Minute {
		return "時刻が古い（または先の時刻）"
	}
	// 使い回しは番号で見る（署名は同じ文から別の形も作れるので、署名では見ない）
	if seen != nil && !seen.add(m.T+":"+m.ID+m.N, now) {
		return "使い回し"
	}
	return ""
}

// seenSet：受け付けた番号（使い回しを捨てる）。5 分より古いものは忘れる
type seenSet struct {
	mu sync.Mutex
	m  map[string]time.Time
}

func (s *seenSet) add(k string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = map[string]time.Time{}
	}
	for x, t := range s.m {
		if now.Sub(t) > phoneMaxAge+time.Minute {
			delete(s.m, x)
		}
	}
	if _, ok := s.m[k]; ok {
		return false
	}
	s.m[k] = now
	return true
}

// ---- PC からスマホへ ----

type phoneAsk struct {
	T      string `json:"t"` // ask
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Head   string `json:"head"`
	Target string `json:"target"`
	What   string `json:"what"`
	Why    string `json:"why"`
	Task   string `json:"task"`
	If     string `json:"if"`
	Until  int64  `json:"until"` // この時刻（ミリ秒）で時間切れ
	NoSig  bool   `json:"noSig"`
}

type phoneDone struct {
	T      string `json:"t"` // done
	ID     string `json:"id"`
	Answer string `json:"answer"` // allow・deny・timeout
	By     string `json:"by"`     // pc・phone・auto
}

type phoneStatus struct {
	T         string    `json:"t"` // status
	Re        string    `json:"re,omitempty"`
	At        int64     `json:"at"`
	Devs      []DevView `json:"devs"`
	AllowSecs int       `json:"allowSecs"`
	Live      LiveView  `json:"live"`
	Asks      []string  `json:"asks"` // 待っている頼みの番号
	ClaudeAt  int64     `json:"claudeAt"`
	ClaudeOn  bool      `json:"claudeOn"` // 今 Claude モードか（スマホのボタンを SLEEP に変える）
	Msg       string    `json:"msg,omitempty"`
	Version   string    `json:"version"`
	// PC の窓と同じにする分（phone_more.go）
	Auto   bool           `json:"auto"`
	LastAt int64          `json:"lastAt"` // 最後の動きの時刻（ミリ秒。「何分前」はスマホで数える）
	Try    *phoneTry      `json:"try,omitempty"`
	Done   *phoneDoneView `json:"done,omitempty"`
	Check  *phoneCheck    `json:"check,omitempty"`
	// 命令の結果（様子と 1 通にまとめる）と、中継の今日の残り（12-19）
	Ok          *bool `json:"ok,omitempty"`
	Budget      int   `json:"budget"`                // 今日の残り（-1 は分からない）
	BudgetReset int64 `json:"budgetReset,omitempty"` // 残りが戻る時刻（ミリ秒）
}

func newID() string {
	b := make([]byte, 9)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func cut(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// PhoneView：窓（PC の画面）の「スマホ」の札
type PhoneView struct {
	Code     string `json:"code"`    // つなぐコード（4 文字ずつ）
	Paired   bool   `json:"paired"`  // 登録済み
	FP       string `json:"fp"`      // 登録したスマホの指紋
	OfferFP  string `json:"offerFp"` // 登録の頼みが来ている（指紋）
	OfferWho string `json:"offerWho"`
	Conn     string `json:"conn"`
}

// ---- 置き場所 ----

func keysDir() string {
	if d := os.Getenv("HANDS_KEYS_DIR"); d != "" {
		return d
	}
	return filepath.Dir(requestKeyFile())
}

// phonePub：登録したスマホの確かめる側の鍵（無ければ ""）
func phonePub() string {
	b, err := os.ReadFile(filepath.Join(keysDir(), "phone.pub"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))
}

// remoteConf：合言葉（devkit\hands\remote.json。カオルの権限で書ける場所。読まれても、署名が要るものは作れない）
type remoteConf struct {
	Code  string    `json:"code"`
	At    time.Time `json:"at"`
	Click string    `json:"click,omitempty"` // 通知を押したら開く URL（HandsKey が教える。入れ物の番号つき）
}

func remoteConfPath() string { return filepath.Join(handsDir(), "remote.json") }

func readRemoteConf() remoteConf {
	var c remoteConf
	if b, err := os.ReadFile(remoteConfPath()); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	c.Code = normCode(c.Code)
	return c
}

func writeRemoteConf(c remoteConf) error {
	if err := os.MkdirAll(handsDir(), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(remoteConfPath(), b, 0o644)
}

// logPhone：スマホとのやりとりの記録（devkit\hands\phone.jsonl。署名・合言葉は書かない）
func logPhone(what string, kv map[string]any) {
	if kv == nil {
		kv = map[string]any{}
	}
	kv["t"] = time.Now()
	kv["what"] = what
	b, _ := json.Marshal(kv)
	_ = os.MkdirAll(handsDir(), 0o755)
	f, err := os.OpenFile(filepath.Join(handsDir(), "phone.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(b, '\n'))
}

// ---- ALLOW を書く管理者の仕事（/phone-allow。予定のタスク \claude-hands\PhoneAllow が SYSTEM で動かす） ----
// 窓（カオルの権限）が置いた返事のファイルを読み、自分でもう一度スマホの署名を確かめてから allow.txt を書く。
// 使った番号は keys\phone-used.txt（管理者だけが書ける）に残し、同じ返事では 2 回書かない。

func phoneAllowCheck(file string, now time.Time) (phoneMsg, string) {
	var m phoneMsg
	b, err := os.ReadFile(file)
	if err != nil {
		return m, "返事のファイルが読めない"
	}
	if json.Unmarshal(b, &m) != nil {
		return m, "返事の形が違う"
	}
	// 頼みへの許可（answer）か、スマホから自分で出す ALLOW 10 分（cmd allow-now）だけ
	if !(m.T == "answer" && m.Kind == "pc-allow" && m.Answer == "allow") && !(m.T == "cmd" && m.Cmd == "allow-now") {
		return m, "ALLOW の許可ではない"
	}
	if why := checkSigned(phonePub(), m, now, nil); why != "" {
		return m, why
	}
	used := filepath.Join(keysDir(), "phone-used.txt")
	ub, _ := os.ReadFile(used)
	for _, l := range strings.Split(string(ub), "\n") {
		if strings.TrimSpace(l) == m.useID() {
			return m, "使い回し"
		}
	}
	return m, ""
}

// useID：使った番号として残すもの（返事は頼みの番号、命令は使い捨ての番号）
func (m phoneMsg) useID() string {
	if m.T == "cmd" {
		return "cmd:" + m.N
	}
	return m.ID
}

func phoneAllowMarkUsed(id string) error {
	used := filepath.Join(keysDir(), "phone-used.txt")
	ub, _ := os.ReadFile(used)
	lines := strings.Split(strings.TrimSpace(string(ub)), "\n")
	if len(lines) > 200 {
		lines = lines[len(lines)-200:]
	}
	lines = append(lines, id)
	return os.WriteFile(used, []byte(strings.TrimSpace(strings.Join(lines, "\n"))+"\n"), 0o644)
}
