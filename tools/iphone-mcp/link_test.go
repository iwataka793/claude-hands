package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type fakeIn struct {
	Text string `json:"text,omitempty"`
	Why  string `json:"why,omitempty"`
}

// 連動の口：合言葉・使える道具・why を外す・ふつうの道具の返事が返る
func TestLink(t *testing.T) {
	s := mcp.NewServer(&mcp.Implementation{Name: "t", Version: "0"}, nil)
	mcp.AddTool(s, &mcp.Tool{Name: "iphone_clipboard"}, func(ctx context.Context, req *mcp.CallToolRequest, in fakeIn) (*mcp.CallToolResult, any, error) {
		if in.Why != "" {
			return fail("why が残っていた"), nil, nil
		}
		return text("入れた：" + in.Text), nil, nil
	})
	mcp.AddTool(s, &mcp.Tool{Name: "iphone_location"}, func(ctx context.Context, req *mcp.CallToolRequest, in fakeIn) (*mcp.CallToolResult, any, error) {
		return text("動いてはいけない"), nil, nil
	})
	dir := t.TempDir()
	startLink(s, dir)
	b, err := os.ReadFile(linkPath(dir))
	if err != nil {
		t.Fatalf("link.json が無い：%v", err)
	}
	var lf linkFile
	_ = json.Unmarshal(b, &lf)
	url := "http://127.0.0.1:" + strconv.Itoa(lf.Port) + "/call"
	post := func(key string, q linkReq) (int, linkRes) {
		body, _ := json.Marshal(q)
		req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
		req.Header.Set("X-Hands-Key", key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var r linkRes
		_ = json.NewDecoder(res.Body).Decode(&r)
		return res.StatusCode, r
	}
	if code, _ := post("wrong", linkReq{Tool: "iphone_clipboard"}); code != http.StatusForbidden {
		t.Errorf("合言葉が違うのに %d", code)
	}
	if _, r := post(lf.Key, linkReq{Tool: "iphone_clipboard", Args: map[string]any{"text": "あ", "why": "x"}}); !r.OK || r.Text != "入れた：あ" {
		t.Errorf("ふつうの呼び出し：%+v", r)
	}
	if _, r := post(lf.Key, linkReq{Tool: "iphone_location"}); r.OK {
		t.Errorf("使えない道具が動いた：%+v", r)
	}
}
