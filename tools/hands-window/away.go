package main

// 外から PC を使うとき（2026-12-26 カオル「外出した時外で動かせるかが今回の核」）。この窓はサインインすると始まり、ずっと残るので、ここで 2 つのことをする。
//   - Claude の道具が動いている間は、PC を眠らせない（画面を消す時間で眠るのは、最後に道具が動いてから 15 分たってから）
//   - スマホ（家のリモコン）から起こしたとき、Claude デスクトップが閉じていたら開く（マイコンが起こしたあとに F24 を押す）
// 記録：devkit\hands\away.log

import (
	"os"
	"path/filepath"
	"time"
)

// 道具が動いてから、眠らせずに待つ時間。1 回の道具は長くて 10 分（pc_powershell の上限）なので、その間も切れない
const awakeFor = 15 * time.Minute

// lastTool：PC・ブラウザ・iPhone の道具が最後に呼ばれた時刻
func lastTool() time.Time {
	var last time.Time
	for _, d := range []string{"pc-agent", "browser", "iphone-mcp"} {
		if st, err := os.Stat(filepath.Join(home(), "devkit", d, "last-used.txt")); err == nil && st.ModTime().After(last) {
			last = st.ModTime()
		}
	}
	return last
}

// workingNow：Claude が作業中と見るか（時計が戻ったときの、先の時刻は数えない）
func workingNow(last, now time.Time) bool {
	d := now.Sub(last)
	return !last.IsZero() && d < awakeFor && d > -time.Minute
}

func awayLog(s string) {
	p := filepath.Join(handsDir(), "away.log")
	if st, err := os.Stat(p); err == nil && st.Size() > 200<<10 {
		_ = os.Rename(p, p+".1")
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(time.Now().Format("2006-01-02 15:04:05") + " " + s + "\r\n")
}
