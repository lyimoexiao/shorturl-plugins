package challenge

import (
	"strings"
	"testing"
)

func TestMatchConditions(t *testing.T) {
	cfg := ParseConfig(map[string]string{
		"link_codes":          "demo,download",
		"ua_contains":         "Android,iPhone",
		"referer_contains":    "example.com",
		"country_codes":       "CN,HK",
		"exclude_ua_contains": "Googlebot",
	})
	base := RequestContext{LinkCode: "demo", UserAgent: "Mozilla iPhone", Referer: "https://example.com/a", CountryCode: "cn"}
	if !Match(cfg, base) {
		t.Fatal("expected matching request to require challenge")
	}
	excluded := base
	excluded.UserAgent = "Googlebot/2.1"
	if Match(cfg, excluded) {
		t.Fatal("expected excluded UA to skip challenge")
	}
	wrongCode := base
	wrongCode.LinkCode = "other"
	if Match(cfg, wrongCode) {
		t.Fatal("expected non-listed code to skip challenge")
	}
	wrongCountry := base
	wrongCountry.CountryCode = "US"
	if Match(cfg, wrongCountry) {
		t.Fatal("expected non-listed country to skip challenge")
	}
}

func TestBuildChallengePageEscapesAndLoadsProvider(t *testing.T) {
	cfg := ParseConfig(map[string]string{
		"provider": "recaptcha",
		"site_key": `site"key`,
	})
	page, err := BuildChallengePage(cfg, RequestContext{LinkCode: `a"b`, PluginID: "official.challenge"})
	if err != nil {
		t.Fatalf("BuildChallengePage returned error: %v", err)
	}
	for _, expected := range []string{"https://www.google.com/recaptcha/api.js", "g-recaptcha", "site&#34;key", `a\"b`, "/__shorturl/challenge/verify"} {
		if !strings.Contains(page, expected) {
			t.Fatalf("challenge page missing %q", expected)
		}
	}
	if strings.Contains(page, `site"key`) {
		t.Fatal("site key attribute was not escaped")
	}
}

func TestVerifyFormAndResponse(t *testing.T) {
	form := BuildVerifyForm("secret=&", "token+=", "203.0.113.5")
	for _, expected := range []string{"secret=secret%3D%26", "response=token%2B%3D", "remoteip=203.0.113.5"} {
		if !strings.Contains(form, expected) {
			t.Fatalf("verify form missing %q: %s", expected, form)
		}
	}
	ok, err := ParseVerifyResponse([]byte(`{"success":true}`))
	if err != nil || !ok {
		t.Fatalf("expected successful verify response, got %v, %v", ok, err)
	}
	ok, err = ParseVerifyResponse([]byte(`{"success":false,"error-codes":["invalid-input-response"]}`))
	if err != nil || ok {
		t.Fatalf("expected failed verify response, got %v, %v", ok, err)
	}
}
