package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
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

// 札を持っていない方：「別の iPhone の道具」で失敗したら、link.json の先（札を持った方）へ回し、画像も返す
func TestForward(t *testing.T) {
	holder := mcp.NewServer(&mcp.Implementation{Name: "holder", Version: "0"}, nil)
	mcp.AddTool(holder, &mcp.Tool{Name: "iphone_lc_install"}, func(ctx context.Context, req *mcp.CallToolRequest, in fakeIn) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.ImageContent{Data: []byte{1, 2}, MIMEType: "image/jpeg"}, &mcp.TextContent{Text: "持っている方で動いた：" + in.Why}}}, nil, nil
	})
	dir := t.TempDir()
	startLink(holder, dir)
	old := selfPID
	selfPID = -1 // 自分は link.json の持ち主ではない
	defer func() { selfPID = old }()

	other := mcp.NewServer(&mcp.Implementation{Name: "other", Version: "0"}, nil)
	mcp.AddTool(other, &mcp.Tool{Name: "iphone_lc_install"}, func(ctx context.Context, req *mcp.CallToolRequest, in fakeIn) (*mcp.CallToolResult, any, error) {
		return fail("別の iPhone の道具（Claude のほかの会話など）が iPhone を使っています"), nil, nil
	})
	other.AddReceivingMiddleware(forwardMiddleware(dir))
	st, ct := mcp.NewInMemoryTransports()
	if _, err := other.Connect(context.Background(), st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "0"}, nil).Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "iphone_lc_install", Arguments: map[string]any{"why": "理由"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError || len(res.Content) != 2 {
		t.Fatalf("回せていない：%+v", res.Content)
	}
	if im, ok := res.Content[0].(*mcp.ImageContent); !ok || len(im.Data) != 2 {
		t.Errorf("画像が返らない")
	}
	if tx, ok := res.Content[1].(*mcp.TextContent); !ok || !strings.Contains(tx.Text, "持っている方で動いた：理由") {
		t.Errorf("文：%+v", res.Content[1])
	}
}
