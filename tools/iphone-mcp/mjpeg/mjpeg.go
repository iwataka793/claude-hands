// Package mjpeg は WDA の MJPEG（画面の動画）を読んで、何枚かを 1 枚の絵に並べる（2026-12-04）。
// 道具（iphone-mcp）と試しの道具（probe）の両方で使う（probe で PC で確かめたものを、そのまま道具に入れるため）。
package mjpeg

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"strconv"
	"strings"
	"time"
)

type Frame struct {
	At  time.Duration // 読み始めてから
	JPG []byte
}

// Read：WDA の MJPEG を dur のあいだ読む。形は（FBMjpegServer.m）
// 「HTTP/1.0 200 OK …空行」のあと「--BoundaryString / Content-type / Content-Length: N / 空行 / JPEG N バイト / 空行 2 つ」のくり返し。
// 行を読み、Content-Length を覚えて、空行が来たら N バイト読む（ほかの行は読み捨てる）
func Read(ctx context.Context, r *bufio.Reader, dur time.Duration) ([]Frame, error) {
	var out []Frame
	start := time.Now()
	n := 0
	for time.Since(start) < dur && ctx.Err() == nil {
		line, err := r.ReadString('\n')
		if err != nil {
			return out, err
		}
		line = strings.TrimRight(line, "\r\n")
		if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "Content-Length") {
			n, _ = strconv.Atoi(strings.TrimSpace(v))
			continue
		}
		if line != "" || n <= 0 {
			continue
		}
		if n > 20<<20 {
			return out, fmt.Errorf("1 枚が大きすぎる（%d バイト）", n)
		}
		b := make([]byte, n)
		if _, err := io.ReadFull(r, b); err != nil {
			return out, err
		}
		n = 0
		out = append(out, Frame{At: time.Since(start), JPG: b})
	}
	return out, nil
}

// Pick：全部の枚から n 枚を、時間で均等に選ぶ（最初と最後は入れる）
func Pick(all []Frame, n int) []Frame {
	if len(all) <= n {
		return all
	}
	out := make([]Frame, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, all[i*(len(all)-1)/(n-1)])
	}
	return out
}

// Sheet：選んだ枚を左上から右へ並べた 1 枚の JPEG（cols 列。1 枚を 1/half に縮める）
func Sheet(fs []Frame, cols, half int) ([]byte, int, int, error) {
	var imgs []image.Image
	for _, f := range fs {
		im, err := jpeg.Decode(bytes.NewReader(f.JPG))
		if err != nil {
			continue
		}
		imgs = append(imgs, im)
	}
	if len(imgs) == 0 {
		return nil, 0, 0, fmt.Errorf("絵を読めません")
	}
	if half < 1 {
		half = 1
	}
	b := imgs[0].Bounds()
	cw, ch := b.Dx()/half, b.Dy()/half
	const gap = 4
	if cols > len(imgs) {
		cols = len(imgs)
	}
	rows := (len(imgs) + cols - 1) / cols
	W, H := cols*cw+(cols-1)*gap, rows*ch+(rows-1)*gap
	dst := image.NewRGBA(image.Rect(0, 0, W, H))
	for i := range dst.Pix {
		dst.Pix[i] = 0x40 // 枚の間は灰色
	}
	for i, im := range imgs {
		ox, oy := (i%cols)*(cw+gap), (i/cols)*(ch+gap)
		ib := im.Bounds()
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				var r, g, bl uint32
				for dy := 0; dy < half; dy++ {
					for dx := 0; dx < half; dx++ {
						cr, cg, cb, _ := im.At(ib.Min.X+x*half+dx, ib.Min.Y+y*half+dy).RGBA()
						r, g, bl = r+cr, g+cg, bl+cb
					}
				}
				n := uint32(half * half)
				dst.Set(ox+x, oy+y, color.RGBA64{uint16(r / n), uint16(g / n), uint16(bl / n), 0xffff})
			}
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 75}); err != nil {
		return nil, 0, 0, err
	}
	return buf.Bytes(), W, H, nil
}
