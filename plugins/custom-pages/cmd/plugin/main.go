//go:build wasip1

package main

import (
	"strings"

	"github.com/extism/go-pdk"
	"github.com/lyimoexiao/shorturl-plugins/plugins/custom-pages/internal/custompages"
)

type pageRenderRequest struct {
	Page    string         `json:"page"`
	Context map[string]any `json:"context"`
}

type pageRenderResponse struct {
	OK      bool   `json:"ok"`
	Handled bool   `json:"handled"`
	HTML    string `json:"html,omitempty"`
	Message string `json:"message,omitempty"`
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

//go:wasmexport page_render
func page_render() int32 {
	var input pageRenderRequest
	if err := pdk.InputJSON(&input); err != nil {
		output(pageRenderResponse{OK: false, Message: "插件输入格式不正确"})
		return 0
	}
	var cfg custompages.PageConfig
	var titleKey, htmlKey, enabledKey string
	switch input.Page {
	case "home":
		enabledKey, titleKey, htmlKey = "home_enabled", "home_title", "home_html"
	case "forbidden":
		enabledKey, titleKey, htmlKey = "forbidden_enabled", "forbidden_title", "forbidden_html"
	case "not_found":
		enabledKey, titleKey, htmlKey = "not_found_enabled", "not_found_title", "not_found_html"
	case "error":
		enabledKey, titleKey, htmlKey = "error_enabled", "error_title", "error_html"
	default:
		output(pageRenderResponse{OK: true, Handled: false})
		return 0
	}
	cfg.Enabled = boolConfig(enabledKey, input.Page != "home")
	if !cfg.Enabled {
		output(pageRenderResponse{OK: true, Handled: false})
		return 0
	}
	cfg.Title = stringConfig(titleKey)
	cfg.HTML = stringConfig(htmlKey)
	ctx := custompages.PageContext{
		Status:  intConfig(input.Context, "status", defaultStatus(input.Page)),
		Title:   cfg.Title,
		Code:    stringContext(input.Context, "code"),
		Path:    stringContext(input.Context, "path"),
		Message: stringContext(input.Context, "message"),
		Host:    stringContext(input.Context, "host"),
		BaseURL: stringContext(input.Context, "base_url"),
	}
	output(pageRenderResponse{OK: true, Handled: true, HTML: custompages.Render(input.Page, cfg, ctx)})
	return 0
}

//go:wasmexport test_connection
func test_connection() int32 {
	output(testResponse{OK: true, Steps: []testStep{{Name: "config", OK: true, Message: "自定义页面插件可用"}}})
	return 0
}

func defaultStatus(page string) int {
	switch page {
	case "not_found":
		return 404
	case "forbidden":
		return 403
	case "error":
		return 503
	default:
		return 200
	}
}

func stringConfig(key string) string {
	if value, ok := pdk.GetConfig(key); ok {
		return strings.TrimSpace(value)
	}
	return ""
}

func boolConfig(key string, fallback bool) bool {
	value, ok := pdk.GetConfig(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1":
		return true
	case "false", "0":
		return false
	default:
		return fallback
	}
}

func stringContext(ctx map[string]any, key string) string {
	if value, ok := ctx[key].(string); ok {
		return value
	}
	return ""
}

func intConfig(ctx map[string]any, key string, fallback int) int {
	if value, ok := ctx[key].(float64); ok && value > 0 {
		return int(value)
	}
	return fallback
}

func output(value any) {
	_ = pdk.OutputJSON(value)
}
