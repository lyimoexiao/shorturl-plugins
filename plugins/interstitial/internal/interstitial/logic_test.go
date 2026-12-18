package interstitial

import (
	"strings"
	"testing"
)

func TestMatchAndBuildPage(t *testing.T) {
	cfg := ParseConfig(map[string]string{
		"ua_contains":     "Android",
		"delay_seconds":   "3",
		"show_target_url": "true",
		"button_text":     "Continue",
	})
	ctx := RequestContext{
		LinkCode:  "demo",
		TargetURL: `https://example.com/file?a=1&b="2"`,
		UserAgent: "Mozilla Android 14",
	}
	if !Match(cfg, ctx) {
		t.Fatal("expected Android UA to match")
	}
	if Match(cfg, RequestContext{UserAgent: "Mozilla Desktop"}) {
		t.Fatal("expected desktop UA not to match")
	}
	page := BuildPage(cfg, ctx)
	for _, expected := range []string{"Continue", "example.com", "3 秒后自动跳转", "rel=\"noopener noreferrer\"", "location.replace"} {
		if !strings.Contains(page, expected) {
			t.Fatalf("interstitial page missing %q", expected)
		}
	}
	if !strings.Contains(page, `https://example.com/file?a=1&amp;b=&#34;2&#34;`) {
		t.Fatalf("target URL was not HTML escaped: %s", page)
	}
}
