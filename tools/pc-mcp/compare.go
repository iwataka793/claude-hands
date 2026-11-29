package main

// COMPARE（8 番。docs/LINK-DESIGN.md の 2「並べる」）：同じページを PC の Chrome（Claude 用）と iPhone の Safari で開き、
// 両方の画面を撮って 1 枚に並べる（スマホでの見え方の確かめ）。hands action=compare url=… か、台本の手 {"tool":"compare","args":{"url":…}}。
// 並べた絵は %USERPROFILE%\devkit\hands\compare\日時.jpg に残す（14 日で消す）。hands のときは絵も返す（台本は文字だけ）。
// 道具は増やさない。PC の手はふつうの道（browser_tabs・browser_do・browser_screenshot）、iPhone の手は連動の口（iphone_app・iphone_screenshot）。

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	compareH    = 1100 // 並べる高さ（画素）
	compareGap  = 24
	compareKeep = 14 * 24 * time.Hour
)

func compareDir() string { return filepath.Join(handsUserDir(), "compare") }

// compareRun：url を両方で開いて撮り、並べる
func (a *Agent) compareRun(ctx context.Context, url string) Reply {
	url = strings.TrimSpace(url)
	if !httpURLRe.MatchString(url) || strings.ContainsAny(url, " \n\r\t") {
		return errText("compare の url は http(s) の URL だけ（%q）", url)
	}
	if a.st.Mode() == ModeOff {
		return errText("PC のスイッチがオフなので動かしません")
	}
	t0 := time.Now()
	// PC：Claude 用の Chrome に新しいタブで開いて、少し待って撮る
	if r := a.call(ctx, "browser_tabs", []byte(fmt.Sprintf(`{"action":"new","url":%q}`, url))); r.IsError {
		return errText("PC の Chrome で開けません：%s", firstLine(r.Text))
	}
	_ = a.call(ctx, "browser_do", []byte(`{"steps":[{"wait_for":{"css":"body","timeout":10000}},{"wait":1500}]}`))
	pc := a.call(ctx, "browser_screenshot", []byte(`{"max_width":1400,"quality":80}`))
	if pc.IsError || len(pc.Images) == 0 {
		return errText("PC の画面を撮れません：%s", firstLine(pc.Text))
	}
	// iPhone：Safari で開いて、少し待って撮る
	if r := callIPhoneLink(ctx, "iphone_app", map[string]any{"action": "url", "url": url, "show": "never"}); r.IsError {
		return errText("iPhone で開けません：%s", firstLine(r.Text))
	}
	select {
	case <-ctx.Done():
		return errText("止めた：%v", ctx.Err())
	case <-time.After(3 * time.Second):
	}
	ip := callIPhoneLink(ctx, "iphone_screenshot", map[string]any{"full": true})
	if ip.IsError || len(ip.Images) == 0 {
		return errText("iPhone の画面を撮れません：%s", firstLine(ip.Text))
	}
	jpg, err := sideBySide(pc.Images[0].Data, ip.Images[0].Data)
	if err != nil {
		return errText("並べられません：%v", err)
	}
	_ = os.MkdirAll(compareDir(), 0o755)
	p := filepath.Join(compareDir(), time.Now().Format("20060102-150405")+".jpg")
	if err := os.WriteFile(p, jpg, 0o644); err != nil {
		return errText("残せません：%v", err)
	}
	go sweepCompare(time.Now())
	return Reply{Text: fmt.Sprintf("並べた（左 PC の Chrome・右 iPhone の Safari。%.1f 秒）：%s\n残した場所：%s", time.Since(t0).Seconds(), url, p),
		Images: []Image{{Data: jpg, MIME: "image/jpeg"}}, Lane: "A"}
}

// sideBySide：2 枚を同じ高さにして左右に並べる（近いところの点を取るだけの縮め方）
func sideBySide(left, right []byte) ([]byte, error) {
	l, _, err := image.Decode(bytes.NewReader(left))
	if err != nil {
		return nil, fmt.Errorf("左の絵：%w", err)
	}
	r, _, err := image.Decode(bytes.NewReader(right))
	if err != nil {
		return nil, fmt.Errorf("右の絵：%w", err)
	}
	ls, rs := scaleH(l, compareH), scaleH(r, compareH)
	w := ls.Bounds().Dx() + compareGap + rs.Bounds().Dx()
	out := image.NewRGBA(image.Rect(0, 0, w, compareH))
	draw.Draw(out, out.Bounds(), &image.Uniform{color.RGBA{14, 14, 18, 255}}, image.Point{}, draw.Src)
	draw.Draw(out, ls.Bounds(), ls, image.Point{}, draw.Src)
	draw.Draw(out, rs.Bounds().Add(image.Pt(ls.Bounds().Dx()+compareGap, 0)), rs, image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 80}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func scaleH(src image.Image, h int) *image.RGBA {
	b := src.Bounds()
	if b.Dy() == 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, h))
	}
	w := b.Dx() * h / b.Dy()
	if w < 1 {
		w = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		sy := b.Min.Y + y*b.Dy()/h
		for x := 0; x < w; x++ {
			dst.Set(x, y, src.At(b.Min.X+x*b.Dx()/w, sy))
		}
	}
	return dst
}

func sweepCompare(now time.Time) {
	es, _ := os.ReadDir(compareDir())
	for _, e := range es {
		if fi, err := e.Info(); err == nil && !e.IsDir() && strings.HasSuffix(e.Name(), ".jpg") && now.Sub(fi.ModTime()) > compareKeep {
			_ = os.Remove(filepath.Join(compareDir(), e.Name()))
		}
	}
}
