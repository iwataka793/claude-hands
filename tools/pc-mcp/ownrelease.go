package main

// 自分の GitHub の試しの道具だけ、本物で動かせるようにする（2026-12-05。カオルが決めた）。
//
// devkit\downloads の動くものは、箱の外では動かさない（guard.go の tryMsg）。ただ、iPhone の道具の試しの道具 probe.exe は
// iPhone（usbmux 127.0.0.1:27015）につなぐので、箱の中では動かない（箱は localhost にもつなげない。2026-12-05 に記録で確かめた）。
// そこで、次の全部を満たすときだけ、real:true で、カオルの許可（ALLOW）のあとに本物で動かす：
//   - 台本に書いてある devkit\downloads の動くものが、全部フルパスで書いてあり、全部 .exe
//   - その中身の SHA-256 が、claude-hands の GitHub の Releases の「probe-」で始まる版の、同じ名前のファイルの印（digest）と同じ
//     （CI が自分で組み立てて置いたもの。中身が 1 バイトでも違えば合わない）
//   - Defender の検査で見つからない
// どれか 1 つでも合わなければ、今までどおり止める（pc_try を使う）。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const ownRepo = "iwataka793/claude-hands"

// 台本の中の devkit\downloads の動くもの（フルパス）
var downloadFullRe = regexp.MustCompile(`(?i)[a-z]:\\[^'"\r\n;|&<>]*?\\devkit\\downloads\\[^'"\r\n;|&<>]*?\.` + riskyExt + `\b`)

// ownReleaseCheck：台本が動かす devkit\downloads のものが、全部「自分の GitHub の試しの道具と同じ中身」か。
// よければ（説明, ""）。だめなら（"", 理由）。
func ownReleaseCheck(ctx context.Context, script string) (string, string) {
	text := strings.ReplaceAll(script, "/", `\`)
	all := riskyDownloadRe.FindAllString(text, -1)
	full := downloadFullRe.FindAllString(text, -1)
	if len(all) == 0 {
		return "", "動かすものが見つからない"
	}
	if len(full) != len(all) {
		return "", "devkit\\downloads のものはフルパス（C:\\…）で書いたときだけ確かめられる"
	}
	for _, p := range full {
		if !strings.EqualFold(filepath.Ext(p), ".exe") {
			return "", "exe だけ（" + filepath.Base(p) + "）"
		}
	}
	assets, err := probeAssets(ctx)
	if err != nil {
		return "", "GitHub の Releases を読めない：" + err.Error()
	}
	seen := map[string]bool{}
	var names []string
	for _, p := range full {
		if seen[strings.ToLower(p)] {
			continue
		}
		seen[strings.ToLower(p)] = true
		sum, err := fileSHA256(p)
		if err != nil {
			return "", "中身を読めない：" + err.Error()
		}
		tag := ""
		for _, a := range assets {
			if strings.EqualFold(a.name, filepath.Base(p)) && strings.EqualFold(a.digest, "sha256:"+sum) {
				tag = a.tag
				break
			}
		}
		if tag == "" {
			return "", filepath.Base(p) + " の中身が、GitHub の試しの道具（probe-N）のどれとも合わない"
		}
		found, err := defenderScan(ctx, p)
		if err != nil {
			return "", err.Error()
		}
		if found != "" {
			return "", found
		}
		names = append(names, filepath.Base(p)+"（"+tag+"・中身が GitHub と同じ・Defender で見つからない）")
	}
	return strings.Join(names, "、"), ""
}

type relAsset struct{ tag, name, digest string }

func probeAssets(ctx context.Context) ([]relAsset, error) {
	c, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(c, "GET", "https://api.github.com/repos/"+ownRepo+"/releases?per_page=50", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	var rels []struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &rels); err != nil {
		return nil, err
	}
	var out []relAsset
	for _, r := range rels {
		if !strings.HasPrefix(r.Tag, "probe-") {
			continue
		}
		for _, a := range r.Assets {
			if a.Digest != "" {
				out = append(out, relAsset{r.Tag, a.Name, a.Digest})
			}
		}
	}
	return out, nil
}

func fileSHA256(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
