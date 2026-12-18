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
}

func TestParseConfigBounds(t *testing.T) {
	cfg, err := ParseConfig(map[string]string{
		"base_url":               "https://example.com/",
		"username":               "user",
		"password":               "pass",
		"request_timeout_ms":     "99999",
		"cache_ttl_seconds":      "-5",
		"allow_private_networks": "true",
	})
	if err != nil {
		t.Fatalf("ParseConfig returned error: %v", err)
	}
	if cfg.RequestTimeoutMS != MaxRequestTimeoutMS || cfg.CacheTTLSeconds != 0 || !cfg.AllowPrivateNetworks {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestValidateTargetPath(t *testing.T) {
	if _, err := ValidateTargetPath("downloads/demo.zip"); err == nil {
		t.Fatal("expected invalid path error")
	}
	got, err := ValidateTargetPath("/下载/demo file.zip")
	if err != nil || got != "/下载/demo file.zip" {
		t.Fatalf("unexpected path result: %q err=%v", got, err)
	}
}
