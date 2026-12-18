//go:build wasip1

package main

import (
	"github.com/extism/go-pdk"
	"github.com/lyimoexiao/shorturl-plugins/plugins/interstitial/internal/interstitial"
)

type guardRequest struct {
	Context map[string]any `json:"context"`
}

type guardResponse struct {
	Action    string `json:"action"`
	HTML      string `json:"html,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
	Message   string `json:"message,omitempty"`
}

type testResponse struct {
	OK    bool       `json:"ok"`
	Steps []testStep `json:"steps"`
}

type testStep struct {
	Name       string `json:"name"`
	OK         bool   `json:"ok"`
	Message    string `json:"message,omitempty"`
	DurationMS int64  `json:"duration_ms"`
}

func main() {}

//go:wasmexport request_guard
func request_guard() int32 {
	var input guardRequest
	if err := pdk.InputJSON(&input); err != nil {
		output(guardResponse{Action: "error", Message: "插件输入格式不正确"})
		return 0
	}
	cfg := readConfig()
	ctx := interstitial.RequestContext{
		LinkCode:    text(input.Context, "link_code"),
		TargetURL:   text(input.Context, "target_url"),
		UserAgent:   text(input.Context, "user_agent"),
		Referer:     text(input.Context, "referer"),
		CountryCode: text(input.Context, "country_code"),
	}
	if ctx.LinkCode == "" {
		ctx.LinkCode = text(input.Context, "code")
	}
	if ctx.TargetURL == "" || !interstitial.Match(cfg, ctx) {
		output(guardResponse{Action: "allow"})
		return 0
	}
	output(guardResponse{Action: "page", HTML: interstitial.BuildPage(cfg, ctx)})
	return 0
}

//go:wasmexport test_connection
func test_connection() int32 {
	output(testResponse{OK: true, Steps: []testStep{{Name: "config", OK: true, Message: "中间页插件可用"}}})
	return 0
}

func readConfig() interstitial.Config {
	values := map[string]string{}
	for _, key := range []string{
		"link_codes", "ua_contains", "exclude_ua_contains", "referer_contains",
		"country_codes", "delay_seconds", "title", "message", "button_text", "show_target_url",
	} {
		if value, ok := pdk.GetConfig(key); ok {
			values[key] = value
		}
	}
	return interstitial.ParseConfig(values)
}

func text(values map[string]any, key string) string {
	value, _ := values[key].(string)
	return value
}

func output(value any) {
	_ = pdk.OutputJSON(value)
}
