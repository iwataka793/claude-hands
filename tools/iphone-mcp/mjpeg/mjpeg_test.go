package mjpeg

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
	"time"
)

func testJPEG(t *testing.T, w, h int, c color.Color) []byte {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, im, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// WDA の FBMjpegServer.m と同じ形の流れを読めるか
func TestReadMJPEG(t *testing.T) {
	var s bytes.Buffer
	s.WriteString("HTTP/1.0 200 OK\r\nServer: WDA MJPEG Server\r\nConnection: close\r\nContent-Type: multipart/x-mixed-replace; boundary=--BoundaryString\r\n\r\n")
	var want [][]byte
	for i := 0; i < 5; i++ {
		j := testJPEG(t, 40, 80, color.RGBA{uint8(i * 40), 0, 0, 255})
		want = append(want, j)
		fmt.Fprintf(&s, "--BoundaryString\r\nContent-type: image/jpeg\r\nContent-Length: %d\r\n\r\n", len(j))
		s.Write(j)
		s.WriteString("\r\n\r\n")
	}
	fs, _ := Read(context.Background(), bufio.NewReader(&s), time.Minute)
	if len(fs) != 5 {
		t.Fatalf("枚数 %d（5 のはず）", len(fs))
	}
	for i := range fs {
		if !bytes.Equal(fs[i].JPG, want[i]) {
			t.Fatalf("%d 枚目が違う", i)
		}
	}
}

func TestPickAndSheet(t *testing.T) {
	var all []Frame
	for i := 0; i < 30; i++ {
		all = append(all, Frame{At: time.Duration(i) * 100 * time.Millisecond, JPG: testJPEG(t, 40, 80, color.Gray{uint8(i * 8)})})
	}
	p := Pick(all, 8)
	if len(p) != 8 || p[0].At != 0 || p[7].At != all[29].At {
		t.Fatalf("選び方が違う：%d 枚・最初 %v・最後 %v", len(p), p[0].At, p[len(p)-1].At)
	}
	b, w, h, err := Sheet(p, 4, 2)
	if err != nil {
		t.Fatal(err)
	}
	if w != 4*20+3*4 || h != 2*40+4 {
		t.Fatalf("大きさ %dx%d", w, h)
	}
	if _, err := jpeg.Decode(bytes.NewReader(b)); err != nil {
		t.Fatal(err)
	}
}
