//go:build wasip1

package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/extism/go-pdk"
	"github.com/lyimoexiao/shorturl-plugins/plugins/openlist/internal/openlist"
)

const tokenVarKey = "openlist_bearer_token"

//go:wasmimport extism:host/user shorturl_http
func hostHTTP(uint64) uint64

type resolveRequest struct {
	TargetConfig map[string]any `json:"target_config"`
	Context      map[string]any `json:"context"`
}

type resolveResponse struct {
	OK              bool           `json:"ok"`
	TargetURL       string         `json:"target_url,omitempty"`
	CacheTTLSeconds *int           `json:"cache_ttl_seconds,omitempty"`
	Metadata        map[string]any `json:"metadata,omitempty"`
	ErrorCode       string         `json:"error_code,omitempty"`
	Message         string         `json:"message,omitempty"`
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

//go:wasmexport target_resolve
func target_resolve() int32 {
	var input resolveRequest
	if err := pdk.InputJSON(&input); err != nil {
		outputResolveError("invalid", "插件输入格式不正确")
		return 0
	}
	config, err := readConfig()
	if err != nil {
		outputResolveError("not_configured", err.Error())
		return 0
	}
	targetPath, err := openlist.TargetPath(input.TargetConfig)
	if err != nil {
		outputResolveError("invalid", err.Error())
		return 0
	}
	if targetPath == "" {
		outputResolveError("invalid", "OpenList 文件路径不能为空")
		return 0
	}
	targetURL, err := resolveRawURL(config, targetPath)
	if err != nil {
		outputResolveError("unavailable", err.Error())
		return 0
	}
	ttl := config.CacheTTLSeconds
	_ = pdk.OutputJSON(resolveResponse{
		OK:              true,
		TargetURL:       targetURL,
		CacheTTLSeconds: &ttl,
		Metadata: map[string]any{
			"provider": "openlist",
			"path":     targetPath,
		},
	})
	return 0
}

//go:wasmexport test_connection
func test_connection() int32 {
	var input resolveRequest
	if raw := pdk.Input(); len(raw) > 0 {
		if err := json.Unmarshal(raw, &input); err != nil {
			outputTest(testResponse{
				OK:    false,
				Steps: []testStep{{Name: "input", OK: false, Message: "插件输入格式不正确"}},
			})
			return 0
		}
	}
	config, err := readConfig()
	if err != nil {
		outputTest(testResponse{
			OK:    false,
			Steps: []testStep{{Name: "config", OK: false, Message: err.Error()}},
		})
		return 0
	}
	steps := []testStep{
		runTestStep("ping", func() error { return ping(config) }, "连接成功"),
	}
	if !steps[0].OK {
		outputTest(testResponse{OK: false, Steps: steps})
		return 0
	}

	loginStep := runTestStep("login", func() error {
		_, loginErr := login(config)
		return loginErr
	}, "登录成功")
	steps = append(steps, loginStep)
	if !loginStep.OK {
		outputTest(testResponse{OK: false, Steps: steps})
		return 0
	}

	targetPath, pathErr := openlist.TargetPath(input.TargetConfig)
	if pathErr != nil {
		steps = append(steps, testStep{Name: "fs/get", OK: false, Message: pathErr.Error()})
		outputTest(testResponse{OK: false, Steps: steps})
		return 0
	}
	if targetPath != "" {
		fsStep := runTestStep("fs/get", func() error {
			_, resolveErr := resolveRawURL(config, targetPath)
			return resolveErr
		}, "文件解析成功")
		steps = append(steps, fsStep)
	}
	ok := true
	for _, step := range steps {
		if !step.OK {
			ok = false
			break
		}
	}
	outputTest(testResponse{OK: ok, Steps: steps})
	return 0
}

func readConfig() (openlist.Config, error) {
	values := map[string]string{}
	for _, key := range []string{
		"base_url",
		"username",
		"password",
		"request_timeout_ms",
		"cache_ttl_seconds",
		"allow_private_networks",
	} {
		if value, ok := pdk.GetConfig(key); ok {
			values[key] = value
		}
	}
	return openlist.ParseConfig(values)
}

func ping(config openlist.Config) error {
	response, err := callHostHTTP(httpRequest{
		Method:    "GET",
		URL:       openlist.Endpoint(config.Base, "/ping", nil),
		TimeoutMS: config.RequestTimeoutMS,
	})
	if err != nil {
		return fmt.Errorf("无法连接 OpenList：%s", sanitizeError(err.Error()))
	}
	if response.Status != 200 || strings.TrimSpace(response.Body) != "pong" {
		return fmt.Errorf("OpenList ping 检查失败")
	}
	return nil
}

func login(config openlist.Config) (string, error) {
	payload, err := json.Marshal(map[string]string{
		"username": config.Username,
		"password": config.Password,
	})
	if err != nil {
		return "", fmt.Errorf("OpenList 登录请求生成失败")
	}
	response, err := callHostHTTP(httpRequest{
		Method: "POST",
		URL:    openlist.Endpoint(config.Base, "/api/auth/login", nil),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body:      string(payload),
		TimeoutMS: config.RequestTimeoutMS,
	})
	if err != nil {
		return "", fmt.Errorf("OpenList 登录请求失败：%s", sanitizeError(err.Error()))
	}
	if response.Status == 401 || response.Status == 403 {
		return "", fmt.Errorf("OpenList 登录失败，请检查用户名、密码和账号状态")
	}
	if response.Status < 200 || response.Status >= 300 {
		return "", fmt.Errorf("OpenList 登录失败（HTTP %d）", response.Status)
	}
	token, err := openlist.ParseLoginResponse([]byte(response.Body))
	if err != nil {
		return "", err
	}
	pdk.SetVar(tokenVarKey, []byte(token))
	return token, nil
}

func getToken(config openlist.Config, force bool) (string, error) {
	if !force {
		if token := strings.TrimSpace(string(pdk.GetVar(tokenVarKey))); token != "" {
			return token, nil
		}
	}
	return login(config)
}

func resolveRawURL(config openlist.Config, targetPath string) (string, error) {
	response, err := fetchFSGet(config, targetPath)
	if err != nil {
		return "", err
	}
	if response.Data.IsDir {
		return "", fmt.Errorf("目标路径是目录，无法生成下载直链")
	}
	if strings.TrimSpace(response.Data.RawURL) == "" {
		return "", fmt.Errorf("OpenList 未返回可用的下载地址")
	}
	return openlist.ResolveRawURL(config.Base, response.Data.RawURL)
}

func fetchFSGet(config openlist.Config, targetPath string) (openlist.FSGetResponse, error) {
	token, err := getToken(config, false)
	if err != nil {
		return openlist.FSGetResponse{}, err
	}
	response, body, err := requestFSGet(config, targetPath, token)
	if err != nil {
		return openlist.FSGetResponse{}, err
	}
	if response.Status == 401 || response.Status == 403 {
		return retryFSGet(config, targetPath)
	}
	if response.Status != 200 {
		return openlist.FSGetResponse{}, fmt.Errorf("OpenList 文件解析失败（HTTP %d）", response.Status)
	}
	parsed, err := openlist.ParseFSGetResponse(body)
	if err != nil {
		return openlist.FSGetResponse{}, err
	}
	if parsed.Code == 401 || parsed.Code == 403 {
		return retryFSGet(config, targetPath)
	}
	if parsed.Code != 0 && parsed.Code != 200 {
		return openlist.FSGetResponse{}, fmt.Errorf("OpenList 文件解析失败（code %d）", parsed.Code)
	}
	return parsed, nil
}

func retryFSGet(config openlist.Config, targetPath string) (openlist.FSGetResponse, error) {
	pdk.RemoveVar(tokenVarKey)
	token, err := getToken(config, true)
	if err != nil {
		return openlist.FSGetResponse{}, err
	}
	response, body, err := requestFSGet(config, targetPath, token)
	if err != nil {
		return openlist.FSGetResponse{}, err
	}
	if response.Status == 401 || response.Status == 403 {
		return openlist.FSGetResponse{}, fmt.Errorf("OpenList 认证失败")
	}
	if response.Status != 200 {
		return openlist.FSGetResponse{}, fmt.Errorf("OpenList 文件解析失败（HTTP %d）", response.Status)
	}
	parsed, err := openlist.ParseFSGetResponse(body)
	if err != nil {
		return openlist.FSGetResponse{}, err
	}
	if parsed.Code == 401 || parsed.Code == 403 {
		return openlist.FSGetResponse{}, fmt.Errorf("OpenList 认证失败")
	}
	if parsed.Code != 0 && parsed.Code != 200 {
		return openlist.FSGetResponse{}, fmt.Errorf("OpenList 文件解析失败（code %d）", parsed.Code)
	}
	return parsed, nil
}

func requestFSGet(config openlist.Config, targetPath, token string) (httpResponse, []byte, error) {
	response, err := callHostHTTP(httpRequest{
		Method: "GET",
		URL:    openlist.FSGetURL(config.Base, targetPath),
		Headers: map[string]string{
			"Authorization": "Bearer " + token,
		},
		TimeoutMS: config.RequestTimeoutMS,
	})
	if err != nil {
		return httpResponse{}, nil, fmt.Errorf("OpenList 文件解析请求失败：%s", sanitizeError(err.Error()))
	}
	return response, []byte(response.Body), nil
}

func callHostHTTP(request httpRequest) (httpResponse, error) {
	payload, err := json.Marshal(request)
	if err != nil {
		return httpResponse{}, fmt.Errorf("HTTP request encoding failed")
	}
	input := pdk.AllocateBytes(payload)
	defer input.Free()
	responseOffset := hostHTTP(input.Offset())
	memory := pdk.FindMemory(responseOffset)
	var response httpResponse
	if err := json.Unmarshal(memory.ReadBytes(), &response); err != nil {
		return httpResponse{}, fmt.Errorf("HTTP response decoding failed")
	}
	if response.Error != "" {
		return response, fmt.Errorf("%s", sanitizeError(response.Error))
	}
	return response, nil
}

func runTestStep(name string, action func() error, successMessage string) testStep {
	start := time.Now()
	err := action()
	step := testStep{
		Name:       name,
		OK:         err == nil,
		Message:    successMessage,
		DurationMS: elapsedMilliseconds(start),
	}
	if err != nil {
		step.Message = sanitizeError(err.Error())
	}
	return step
}

func elapsedMilliseconds(start time.Time) int64 {
	elapsed := time.Since(start).Milliseconds()
	if elapsed < 0 {
		return 0
	}
	return elapsed
}

func outputResolveError(code, message string) {
	_ = pdk.OutputJSON(resolveResponse{
		OK:        false,
		ErrorCode: code,
		Message:   sanitizeError(message),
	})
}

func outputTest(result testResponse) {
	_ = pdk.OutputJSON(result)
}

func sanitizeError(message string) string {
	trimmed := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(message, "\r", " "), "\n", " "))
	if len(trimmed) > 240 {
		return trimmed[:240]
	}
	return trimmed
}
