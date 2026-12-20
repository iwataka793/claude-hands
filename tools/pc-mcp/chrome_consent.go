package main

// カオルの Chrome の「リモート デバッグを許可しますか？」を、スイッチの窓とスマホ（HandsKey）に頼む（2026-12-21）。
//
// Chrome 144 からの自動接続では、カオルの Chrome につなぐと Chrome が自分の窓に確認を出し、押されるまでつながらない
// （押されなければ確認は出たまま。12-21 に確かめた）。Claude モード（画面が消えてロック中）では PC で押せないので、
// つないで数秒たってもつながらなければ「chrome-debug」の頼みを置く。カオルが窓かスマホ（Face ID）で［許可］すると、
// 窓が Chrome の［許可する］を押す（tools/switch-window/chrome_consent*.go）。この道具は Chrome の確認を押さない。
// 窓は押す前に「Chrome のデバッグの口へつないでいるのが常駐役だけ」かを確かめる。

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type whyKey struct{}

// consentErr：確認に答えてもらえなかった（断った・時間切れ・頼みを捨てた）。Claude にそのまま返す
type consentErr struct{ msg string }

func (e consentErr) Error() string { return e.msg }

// consentAskAfter：つないでからこれだけ待ってもつながらなければ、確認が出ていると見て頼む
// （すでに許可されている Chrome なら、つなぐのは 1 秒もかからない）
const consentAskAfter = 3 * time.Second

const consentKind = "chrome-debug"

// dialKaoruChrome：カオルの Chrome につなぐ。確認が出ていたら窓・スマホに頼み、返事を待つ
func dialKaoruChrome(ctx context.Context, u string) (*wsConn, error) {
	type res struct {
		ws  *wsConn
		err error
	}
	ch := make(chan res, 1)
	go func() {
		ws, err := wsDial(u, askWait+20*time.Second) // 頼みの返事（最大 180 秒）より少し長く待つ
		ch <- res{ws, err}
	}()
	select {
	case r := <-ch:
		return r.ws, consentTimeoutMsg(r.err)
	case <-time.After(consentAskAfter):
	}
	why, _ := ctx.Value(whyKey{}).(string)
	why = strings.TrimSpace(why)
	if why == "" || checkWhy(why) != "" {
		why = "Claude の道具がカオルの Chrome（profile=kaoru）を使うため"
	}
	if !askKaoru(consentKind, "browser", "", why) {
		r := <-ch // 頼めない（試験など）：今までどおり待つだけ
		return r.ws, consentTimeoutMsg(r.err)
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		var got *res
		select {
		case r := <-ch:
			if r.err == nil {
				_ = os.Remove(filepath.Join(requestDir(), consentKind+".txt")) // PC の Chrome で直接押された：窓がまだ読んでいなければ頼みを下げる
				return r.ws, nil
			}
			got = &r
		case <-tick.C:
		}
		// 返事が決まって途中でやめるとき、まだ待っているつなぎは後で閉じる（あとで PC で許可されても残さない）
		drain := func() {
			if got == nil {
				go func() {
					if r := <-ch; r.ws != nil {
						r.ws.Close()
					}
				}()
			}
		}
		switch readAnswer(consentKind) {
		case "deny":
			drain()
			return nil, consentErr{"カオルが Chrome の「リモート デバッグを許可しますか？」を断りました（または窓が［許可する］を押せませんでした。理由はスイッチの窓・スマホに出ています）。同じ操作をやり直さず、チャットでカオルに聞いてください"}
		case "unsigned":
			drain()
			return nil, consentErr{"頼みの署名が確かめられず、窓が頼みを捨てました（道具の版が古いか、合言葉 request.key が読めない）。カオルに伝えてください"}
		case "timeout":
			drain()
			return nil, consentErr{"Chrome に「リモート デバッグを許可しますか？」が出たので、カオルの PC とスマホに頼みましたが、返事がありませんでした（時間切れ。Chrome の確認は窓が［キャンセル］で閉じます）。チャットでカオルに聞いてください"}
		}
		if got != nil { // 窓の返事より先につなぐのが終わった（失敗）
			return nil, consentTimeoutMsg(got.err)
		}
		// allow：窓が［許可する］を押した。つながるのを待つ（ch）
	}
}

func consentTimeoutMsg(err error) error {
	if errors.Is(err, errConsentTimeout) {
		return consentErr{"Chrome に「リモート デバッグを許可しますか？」が出ていますが、返事がありませんでした。カオルに PC の Chrome かスイッチの窓・スマホで「許可」を押してもらってから、もう一度呼んでください"}
	}
	return err
}
