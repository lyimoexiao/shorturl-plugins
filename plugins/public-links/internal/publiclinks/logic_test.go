package publiclinks

import (
	"strings"
	"testing"
)

func TestValidateDestinationAndCode(t *testing.T) {
	if _, err := ValidateDestination("https://example.com/a?b=1"); err != nil {
		t.Fatalf("valid destination rejected: %v", err)
	}
	for _, invalid := range []string{"", "ftp://example.com", "javascript:alert(1)", "https://user:pass@example.com", "https://example.com/a b"} {
		if _, err := ValidateDestination(invalid); err == nil {
			t.Fatalf("expected invalid destination %q to fail", invalid)
		}
	}
	if code, err := ValidateCode("demo-1"); err != nil || code != "demo-1" {
		t.Fatalf("valid code rejected: %q %v", code, err)
	}
	if _, err := ValidateCode("bad/code"); err == nil {
		t.Fatal("expected invalid code to fail")
	}
}

func TestBuildHomePageEscapesConfigAndEndpoint(t *testing.T) {
	page := BuildHomePage(ParseConfig(map[string]string{
		"title":             `<script>alert(1)</script>`,
		"description":       `<b>desc</b>`,
		"allow_custom_code": "true",
	}), "/__shorturl/plugins/official.public-links")
	if strings.Contains(page, "<script>alert(1)</script>") || strings.Contains(page, "<b>desc</b>") {
		t.Fatal("config values were not escaped")
	}
	for _, expected := range []string{"/__shorturl/plugins/official.public-links/api/links", "id=\"code\"", "生成短链"} {
		if !strings.Contains(page, expected) {
			t.Fatalf("home page missing %q", expected)
		}
	}
}

func TestComposeShortURL(t *testing.T) {
	if got := ComposeShortURL("https://short.example.com/base", "go.example.com", "go.example.com", "abc"); got != "https://go.example.com/abc" {
		t.Fatalf("unexpected scoped short URL: %s", got)
	}
	if got := ComposeShortURL("https://short.example.com/base", "go.example.com", "", "abc"); got != "https://short.example.com/base/abc" {
		t.Fatalf("unexpected global short URL: %s", got)
	}
}
