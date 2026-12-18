//go:build wasip1

package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/extism/go-pdk"
	"github.com/lyimoexiao/shorturl-plugins/plugins/challenge/internal/challenge"
)

//go:wasmimport extism:host/user shorturl_http
func hostHTTP(uint64) uint64

type guardRequest struct {
	Context map[string]any `json:"context"`
}

type guardResponse struct {
	Action    string `json:"action"`
	HTML      string `json:"html,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
	Message   string `json:"message,omitempty"`
}

type ruleRequest struct {
	RuleConfig map[string]any `json:"rule_config"`
	Context    map[string]any `json:"context"`
}

type ruleResponse struct {
	Action    string `json:"action"`
	Matched   bool   `json:"matched"`
	HTML      string `json:"html,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
	Message   string `json:"message,omitempty"`
}

type challengeVerifyRequest struct {
	Token   string         `json:"token"`
	Context map[string]any `json:"context"`
}

type challengeVerifyResponse struct {
	OK                  bool   `json:"ok"`
	ClearanceTTLSeconds *int   `json:"clearance_ttl_seconds,omitempty"`
	ErrorCode           string `json:"error_code,omitempty"`
	Message             string `json:"message,omitempty"`
}

type testRequest struct {
	TargetConfig map[string]any `json:"target_config"`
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

type httpRequest struct {
	Method    string            `json:"method"`
	URL       string            `json:"url"`
	Headers   map[string]string `json:"headers,omitempty"`
	Body      string            `json:"body,omitempty"`
	TimeoutMS int               `json:"timeout_ms,omitempty"`
}

type httpResponse struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body"`
	Error   string            `json:"error,omitempty"`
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
	ctx := requestContext(input.Context)
	if cleared, _ := input.Context["clearance"].(bool); cleared {
		output(guardResponse{Action: "allow"})
		return 0
	}
	if !challenge.Match(cfg, ctx) {
		output(guardResponse{Action: "allow"})
		return 0
	}
	page, err := challenge.BuildChallengePage(cfg, ctx)
	if err != nil {
		output(guardResponse{Action: "error", Message: err.Error()})
		return 0
	}
	output(guardResponse{Action: "page", HTML: page})
	return 0
}

//go:wasmexport rule_evaluate
func rule_evaluate() int32 {
	var input ruleRequest
	if err := pdk.InputJSON(&input); err != nil {
		output(ruleResponse{Action: "error", Matched: true, ErrorCode: "invalid", Message: "插件输入格式不正确"})
		return 0
	}
	cfg := challenge.ApplyRuleConfig(readConfig(), ruleValues(input.RuleConfig))
	ctx := requestContext(input.Context)
	if !challenge.Match(cfg, ctx) {
		output(ruleResponse{Action: "allow", Matched: false})
		return 0
	}
	if cleared, _ := input.Context["clearance"].(bool); cleared {
		output(ruleResponse{Action: "allow", Matched: true})
		return 0
	}
	if cfg.SiteKey == "" || cfg.SecretKey == "" {
		output(ruleResponse{Action: "error", Matched: true, ErrorCode: "not_configured", Message: "验证服务配置不完整"})
		return 0
	}
	page, err := challenge.BuildChallengePage(cfg, ctx)
	if err != nil {
		output(ruleResponse{Action: "error", Matched: true, ErrorCode: "error", Message: err.Error()})
		return 0
	}
	output(ruleResponse{Action: "page", Matched: true, HTML: page})
	return 0
}

//go:wasmexport challenge_verify
func challenge_verify() int32 {
	var input challengeVerifyRequest
	if err := pdk.InputJSON(&input); err != nil {
		output(challengeVerifyResponse{OK: false, ErrorCode: "invalid", Message: "插件输入格式不正确"})
		return 0
	}
	cfg := readConfig()
	token := strings.TrimSpace(input.Token)
	if token == "" || cfg.SecretKey == "" || cfg.SiteKey == "" {
		output(challengeVerifyResponse{OK: false, ErrorCode: "not_configured", Message: "验证服务配置不完整"})
		return 0
	}
	ctx := requestContext(input.Context)
	response, err := callHostHTTP(httpRequest{
		Method: "POST",
		URL:    challenge.VerifyURL(cfg.Provider),
		Headers: map[string]string{
			"Content-Type": "application/x-www-form-urlencoded",
		},
		Body:      challenge.BuildVerifyForm(cfg.SecretKey, token, ctx.ClientIP),
		TimeoutMS: 8000,
	})
	if err != nil {
		output(challengeVerifyResponse{OK: false, ErrorCode: "unavailable", Message: sanitize("验证服务请求失败：" + err.Error())})
		return 0
	}
	if response.Status != 200 {
		output(challengeVerifyResponse{OK: false, ErrorCode: "unavailable", Message: fmt.Sprintf("验证服务返回异常（HTTP %d）", response.Status)})
		return 0
	}
	ok, err := challenge.ParseVerifyResponse([]byte(response.Body))
	if err != nil {
		output(challengeVerifyResponse{OK: false, ErrorCode: "unavailable", Message: err.Error()})
		return 0
	}
	if !ok {
		output(challengeVerifyResponse{OK: false, ErrorCode: "forbidden", Message: "验证未通过，请重试"})
		return 0
	}
	ttl := cfg.ClearanceMinutes * 60
	output(challengeVerifyResponse{OK: true, ClearanceTTLSeconds: &ttl})
	return 0
}

//go:wasmexport test_connection
func test_connection() int32 {
	cfg := readConfig()
	steps := []testStep{runTestStep("config", func() error {
		if cfg.SiteKey == "" || cfg.SecretKey == "" {
			return fmt.Errorf("Site Key 或 Secret Key 未配置")
		}
		if cfg.Provider != challenge.ProviderTurnstile && cfg.Provider != challenge.ProviderRecaptcha {
			return fmt.Errorf("不支持的验证服务")
		}
		return nil
	}, "验证服务配置完整")}
	steps = append(steps, runTestStep("provider", func() error {
		response, err := callHostHTTP(httpRequest{Method: "GET", URL: challenge.ScriptURL(cfg.Provider), TimeoutMS: 5000})
		if err != nil {
			return err
		}
		if response.Status != 200 {
			return fmt.Errorf("验证服务脚本返回 HTTP %d", response.Status)
		}
		return nil
	}, "验证服务可访问"))
	ok := true
	for _, step := range steps {
		if !step.OK {
			ok = false
		}
	}
	output(testResponse{OK: ok, Steps: steps})
	return 0
}

func readConfig() challenge.Config {
	values := map[string]string{}
	for _, key := range []string{
		"provider", "site_key", "secret_key", "page_title", "page_message",
		"link_codes", "ua_contains", "exclude_ua_contains", "referer_contains",
		"country_codes", "clearance_minutes",
	} {
		if value, ok := pdk.GetConfig(key); ok {
			values[key] = value
		}
	}
	return challenge.ParseConfig(values)
}

func ruleValues(values map[string]any) map[string]string {
	result := map[string]string{}
	for _, key := range []string{"ua_contains", "exclude_ua_contains", "referer_contains", "country_codes"} {
		if value, ok := values[key].(string); ok {
			result[key] = value
		}
	}
	return result
}

func requestContext(values map[string]any) challenge.RequestContext {
	linkCode := text(values, "link_code")
	if linkCode == "" {
		linkCode = text(values, "code")
	}
	endpoint := text(values, "challenge_endpoint")
	if endpoint == "" {
		endpoint = "/__shorturl/challenge/verify"
	}
	return challenge.RequestContext{
		LinkCode:    linkCode,
		UserAgent:   text(values, "user_agent"),
		Referer:     text(values, "referer"),
		CountryCode: text(values, "country_code"),
		ClientIP:    text(values, "client_ip"),
		PluginID:    text(values, "plugin_id"),
		Endpoint:    endpoint,
	}
}

func text(values map[string]any, key string) string {
	value, _ := values[key].(string)
	return value
}

func callHostHTTP(request httpRequest) (httpResponse, error) {
	payload, err := json.Marshal(request)
	if err != nil {
		return httpResponse{}, fmt.Errorf("HTTP 请求编码失败")
	}
	input := pdk.AllocateBytes(payload)
	defer input.Free()
	responseOffset := hostHTTP(input.Offset())
	memory := pdk.FindMemory(responseOffset)
	var response httpResponse
	if err := json.Unmarshal(memory.ReadBytes(), &response); err != nil {
		return httpResponse{}, fmt.Errorf("HTTP 响应解析失败")
	}
	if response.Error != "" {
		return response, fmt.Errorf("%s", sanitize(response.Error))
	}
	return response, nil
}

func runTestStep(name string, action func() error, success string) testStep {
	start := time.Now()
	err := action()
	step := testStep{Name: name, OK: err == nil, Message: success, DurationMS: time.Since(start).Milliseconds()}
	if err != nil {
		step.Message = sanitize(err.Error())
	}
	return step
}

func sanitize(message string) string {
	trimmed := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(message, "\r", " "), "\n", " "))
	if len(trimmed) > 240 {
		return trimmed[:240]
	}
	return trimmed
}

func output(value any) {
	_ = pdk.OutputJSON(value)
}
