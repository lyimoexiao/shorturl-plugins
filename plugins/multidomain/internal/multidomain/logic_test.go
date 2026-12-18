package multidomain

import (
	"strings"
	"testing"
)

func TestParseConfigAndFindDomain(t *testing.T) {
	cfg := ParseConfig(map[string]string{
		"domains": `[{"domain":"Go.Example.com","label":"主站"},{"domain":"go.example.com","label":"重复"},{"domain":"localhost:8080","label":"本地"},{"domain":"bad/domain"}]`,
	})
	if len(cfg.Domains) != 2 || cfg.Domains[0].Domain != "go.example.com" || cfg.Domains[1].Domain != "localhost:8080" {
		t.Fatalf("unexpected domains: %#v", cfg.Domains)
	}
	if _, ok := cfg.FindDomain("LOCALHOST:8080"); !ok {
		t.Fatal("expected domain lookup with port to match")
	}
	if _, ok := cfg.FindDomain("GO.EXAMPLE.COM"); !ok {
		t.Fatal("expected domain lookup to be case-insensitive")
	}
	if _, ok := cfg.FindDomain("other.example.com"); ok {
		t.Fatal("unexpected domain match")
	}
}

func TestValidateAndCompose(t *testing.T) {
	if _, err := ValidateDestination("https://example.com/a"); err != nil {
		t.Fatalf("valid destination rejected: %v", err)
	}
	if _, err := ValidateDestination("javascript:alert(1)"); err == nil {
		t.Fatal("expected invalid destination to fail")
	}
	if _, err := ValidateCode("bad/code"); err == nil {
		t.Fatal("expected invalid code to fail")
	}
	if got := ComposeShortURL("https://admin.example.com", "go.example.com", "demo"); got != "https://go.example.com/demo" {
		t.Fatalf("unexpected short URL: %s", got)
	}
	if got := ComposeShortURL("http://localhost:8080", "localhost:8080", "demo"); got != "http://localhost:8080/demo" {
		t.Fatalf("unexpected port short URL: %s", got)
	}
}

func TestBuildAdminPageEscapesAndEmbedsConfig(t *testing.T) {
	cfg := ParseConfig(map[string]string{
		"domains":          `[{"domain":"go.example.com","label":"<b>main</b>"}]`,
		"page_title":       `<script>alert(1)</script>`,
		"page_description": `<i>desc</i>`,
	})
	page := BuildAdminPage(cfg, "/__shorturl/admin/plugins/official.multidomain")
	if strings.Contains(page, "<script>alert(1)</script>") || strings.Contains(page, "<b>main</b>") || strings.Contains(page, "<i>desc</i>") {
		t.Fatal("page config was not escaped")
	}
	for _, expected := range []string{"/__shorturl/admin/plugins/official.multidomain", "go.example.com", "/api/links"} {
		if !strings.Contains(page, expected) {
			t.Fatalf("admin page missing %q", expected)
		}
	}
}
