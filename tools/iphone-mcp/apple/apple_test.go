package apple

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newR(onLAN bool, listedAfter int) (*Relister, *int) {
	n, restarts := 0, 0
	r := &Relister{
		OnLAN:   func(context.Context) bool { return onLAN },
		Restart: func(context.Context) error { restarts++; return nil },
		Listed:  func() bool { n++; return listedAfter > 0 && restarts > 0 && n > listedAfter },
		Every:   time.Hour, Wait: 60 * time.Millisecond, Poll: 5 * time.Millisecond,
	}
	return r, &restarts
}

func TestNoReplyNoRestart(t *testing.T) { // iPhone が家にいない・画面が消えているときは触らない
	r, n := newR(false, 1)
	if got, _ := r.Try(context.Background()); got != NotOnLAN || *n != 0 {
		t.Fatal(got, *n)
	}
}

func TestRestartOnceThenListed(t *testing.T) {
	r, n := newR(true, 3)
	if got, _ := r.Try(context.Background()); got != Fixed || *n != 1 {
		t.Fatal(got, *n)
	}
}

func TestNotFixedDoesNotRepeat(t *testing.T) { // 直らないときに何度も起動し直さない
	r, n := newR(true, 0)
	if got, _ := r.Try(context.Background()); got != NotFixed {
		t.Fatal(got)
	}
	if got, _ := r.Try(context.Background()); got != TooSoon || *n != 1 {
		t.Fatal(got, *n)
	}
}

func TestCameBackWhileAsking(t *testing.T) { // 聞いている間に一覧に戻ったら、起動し直さない
	r, n := newR(true, 0)
	r.Listed = func() bool { return true }
	if got, _ := r.Try(context.Background()); got != Fixed || *n != 0 {
		t.Fatal(got, *n)
	}
}

func TestCantStart(t *testing.T) {
	r, _ := newR(true, 1)
	r.Restart = func(context.Context) error { return errors.New("x") }
	if got, err := r.Try(context.Background()); got != CantStart || err == nil {
		t.Fatal(got, err)
	}
}

func TestIsReply(t *testing.T) {
	q := query()
	if isReply(q) {
		t.Fatal("質問を返事と数えた")
	}
	a := append([]byte(nil), q...)
	a[2], a[7] = 0x84, 1
	if !isReply(a) || isReply(a[:12]) {
		t.Fatal("返事を見分けられない")
	}
	a[7] = 0
	if isReply(a) {
		t.Fatal("答えの無い返事を数えた")
	}
}

func TestOnLANEnds(t *testing.T) { // iPhone のいないネットで、決めた長さで終わる
	s := time.Now()
	if OnLAN(context.Background(), 700*time.Millisecond) {
		t.Fatal("いないのに見つけた")
	}
	if d := time.Since(s); d > 3*time.Second {
		t.Fatal(d)
	}
}
