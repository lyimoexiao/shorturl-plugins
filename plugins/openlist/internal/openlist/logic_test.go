package openlist

import (
	"net/url"
	"strings"
	"testing"
)

func TestNormalizeBaseURLPreservesPrefix(t *testing.T) {
	base, normalized, err := NormalizeBaseURL("https://example.com/openlist/")
	if err != nil {
		t.Fatalf("NormalizeBaseURL returned error: %v", err)
	}
	if normalized != "https://example.com/openlist" {
		t.Fatalf("unexpected normalized base URL: %s", normalized)
	}
	got := FSGetURL(base, "/下载/demo file.zip")
	parsed, err := url.Parse(got)
	if err != nil {
		t.Fatalf("parse generated URL: %v", err)
	}
	if parsed.Path != "/openlist/api/fs/get" {
		t.Fatalf("unexpected API path: %s", parsed.Path)
	}
	if parsed.Query().Get("path") != "/下载/demo file.zip" {
		t.Fatalf("unexpected path query: %s", parsed.Query().Get("path"))
	}
	if listURL := FSListURL(base); listURL != "https://example.com/openlist/api/fs/list" {
		t.Fatalf("unexpected fs/list URL: %s", listURL)
	}
}

func TestResolveRawURL(t *testing.T) {
	base, _, _ := NormalizeBaseURL("https://openlist.example.com/openlist")
	cases := []struct {
		raw  string
		want string
	}{
		{raw: "https://cdn.example.com/file.zip?sign=abc", want: "https://cdn.example.com/file.zip?sign=abc"},
		{raw: "/p/demo.zip", want: "https://openlist.example.com/p/demo.zip"},
		{raw: "downloads/demo.zip", want: "https://openlist.example.com/openlist/downloads/demo.zip"},
		{raw: "//cdn.example.com/demo.zip", want: "https://cdn.example.com/demo.zip"},
	}
	for _, item := range cases {
		got, err := ResolveRawURL(base, item.raw)
		if err != nil {
			t.Fatalf("ResolveRawURL(%q) error: %v", item.raw, err)
		}
		if got != item.want {
			t.Fatalf("ResolveRawURL(%q) = %q, want %q", item.raw, got, item.want)
		}
	}
}

func TestResolveRawURLRejectsUnsafeAddresses(t *testing.T) {
	base, _, _ := NormalizeBaseURL("https://openlist.example.com")
	for _, raw := range []string{"", "javascript:alert(1)", "ftp://example.com/a.zip", "https://user:pass@example.com/a.zip"} {
		if got, err := ResolveRawURL(base, raw); err == nil {
			t.Fatalf("ResolveRawURL(%q) = %q, expected error", raw, got)
		}
	}
}

func TestParseResponses(t *testing.T) {
	token, err := ParseLoginResponse([]byte(`{"code":200,"data":{"token":"token-value"}}`))
	if err != nil || token != "token-value" {
		t.Fatalf("unexpected login result: token=%q err=%v", token, err)
	}
	if _, err := ParseLoginResponse([]byte(`{"code":403,"message":"bad password"}`)); err == nil || strings.Contains(err.Error(), "bad password") {
		t.Fatalf("unexpected login failure: %v", err)
	}
	response, err := ParseFSGetResponse([]byte(`{"code":200,"data":{"raw_url":"https://cdn.example.com/a.zip","is_dir":false}}`))
	if err != nil || response.Data.RawURL != "https://cdn.example.com/a.zip" || response.Data.IsDir {
		t.Fatalf("unexpected fs/get result: %+v err=%v", response, err)
	}
	list, err := ParseFSListResponse([]byte(`{"code":200,"data":{"content":[{"name":"demo.zip","size":1024,"is_dir":false,"modified":"2026-01-01T00:00:00Z"},{"name":"docs","is_dir":true}],"total":2}}`))
	if err != nil || len(list.Data.Content) != 2 || list.Data.Total != 2 {
		t.Fatalf("unexpected fs/list result: %+v err=%v", list, err)
	}
}

func TestParseConfigMultiInstances(t *testing.T) {
	cfg, err := ParseConfig(map[string]string{
		"instances": `[
			{"id":"primary","name":"主站","base_url":"https://example.com/","username":"user","password":"pass"},
			{"id":"backup","base_url":"https://backup.example.com/openlist","username":"user2","password":"pass2"}
		]`,
		"request_timeout_ms":     "99999",
		"cache_ttl_seconds":      "-5",
		"allow_private_networks": "true",
	})
	if err != nil {
		t.Fatalf("ParseConfig returned error: %v", err)
	}
	if len(cfg.Instances) != 2 || cfg.RequestTimeoutMS != MaxRequestTimeoutMS || cfg.CacheTTLSeconds != 0 || !cfg.AllowPrivateNetworks {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	instance, err := cfg.Instance("backup")
	if err != nil || instance.BaseURL != "https://backup.example.com/openlist" {
		t.Fatalf("unexpected instance lookup: %+v err=%v", instance, err)
	}
	if defaultInstance, err := cfg.Instance(""); err != nil || defaultInstance.ID != "primary" {
		t.Fatalf("unexpected default instance: %+v err=%v", defaultInstance, err)
	}
	if _, err := cfg.Instance("missing"); err == nil {
		t.Fatal("expected missing instance to fail")
	}
}

func TestParseConfigRejectsInvalidInstances(t *testing.T) {
	for _, raw := range []string{
		"",
		"[]",
		`[{"id":"bad/id","base_url":"https://example.com","username":"u","password":"p"}]`,
		`[{"id":"a","base_url":"ftp://example.com","username":"u","password":"p"}]`,
		`[{"id":"a","base_url":"https://example.com","username":"","password":"p"}]`,
		`[{"id":"a","base_url":"https://example.com","username":"u","password":""}]`,
		`[{"id":"a","base_url":"https://a.example.com","username":"u","password":"p"},{"id":"a","base_url":"https://b.example.com","username":"u","password":"p"}]`,
	} {
		if _, err := ParseConfig(map[string]string{"instances": raw}); err == nil {
			t.Fatalf("expected invalid instances config to fail: %s", raw)
		}
	}
}

func TestValidateTargetPathAndInstances(t *testing.T) {
	if _, err := ValidateTargetPath("downloads/demo.zip"); err == nil {
		t.Fatal("expected invalid path error")
	}
	got, err := ValidateTargetPath("/下载/demo file.zip")
	if err != nil || got != "/下载/demo file.zip" {
		t.Fatalf("unexpected path result: %q err=%v", got, err)
	}
	instance, err := TargetInstance(map[string]any{"instance": " primary "})
	if err != nil || instance != "primary" {
		t.Fatalf("unexpected instance target: %q err=%v", instance, err)
	}
	if _, err := TargetInstance(map[string]any{"instance": 123}); err == nil {
		t.Fatal("expected non-string instance to fail")
	}
}

func TestBuildBrowseEntriesAndPaths(t *testing.T) {
	response := FSListResponse{Data: struct {
		Content []FSListEntry `json:"content"`
		Total   int64         `json:"total"`
	}{
		Content: []FSListEntry{
			{Name: "demo.zip", Size: 10},
			{Name: "docs", IsDir: true},
			{Name: "bad/name"},
		},
		Total: 2,
	}}
	entries := BuildBrowseEntries(response, "/downloads")
	if len(entries) != 2 {
		t.Fatalf("unexpected entry count: %#v", entries)
	}
	if entries[0].Path != "/downloads/demo.zip" || !entries[0].Selectable {
		t.Fatalf("unexpected file entry: %#v", entries[0])
	}
	if entries[1].Path != "/downloads/docs" || entries[1].Selectable {
		t.Fatalf("unexpected directory entry: %#v", entries[1])
	}
	if ParentPath("/downloads/demo.zip") != "/downloads" || ParentPath("/a") != "/" || ParentPath("/") != "" {
		t.Fatalf("unexpected parent paths: %q %q %q", ParentPath("/downloads/demo.zip"), ParentPath("/a"), ParentPath("/"))
	}
	body := BuildFSListBody("/downloads", 2, 20)
	for _, expected := range []string{`"path":"/downloads"`, `"page":2`, `"per_page":20`} {
		if !strings.Contains(body, expected) {
			t.Fatalf("fs/list body missing %q: %s", expected, body)
		}
	}
}
