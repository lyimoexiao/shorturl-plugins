//go:build wasip1

package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/extism/go-pdk"
	"github.com/lyimoexiao/shorturl-plugins/plugins/multidomain/internal/multidomain"
)

//go:wasmimport extism:host/user shorturl_create_link
func hostCreateLink(uint64) uint64

type httpHandleRequest struct {
	Method      string         `json:"method"`
	Path        string         `json:"path"`
	Query       string         `json:"query,omitempty"`
	Body        string         `json:"body,omitempty"`
	ContentType string         `json:"content_type,omitempty"`
	Context     map[string]any `json:"context,omitempty"`
}

type httpHandleResponse struct {
	OK          bool   `json:"ok"`
	Status      int    `json:"status,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	Body        string `json:"body,omitempty"`
	ErrorCode   string `json:"error_code,omitempty"`
	Message     string `json:"message,omitempty"`
}

type createLinkRequest struct {
	Code           string `json:"code,omitempty"`
	CodeLength     int    `json:"code_length,omitempty"`
	DestinationURL string `json:"destination_url"`
	Domain         string `json:"domain,omitempty"`
}

type createLinkResult struct {
	OK        bool   `json:"ok"`
	ID        uint   `json:"id,omitempty"`
	Code      string `json:"code,omitempty"`
	Domain    string `json:"domain,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
	Message   string `json:"message,omitempty"`
}

type createLinkBody struct {
	Domain         string `json:"domain"`
	DestinationURL string `json:"destination_url"`
	Code           string `json:"code"`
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

//go:wasmexport http_handle
func http_handle() int32 {
	var input httpHandleRequest
	if err := pdk.InputJSON(&input); err != nil {
		output(httpHandleResponse{OK: false, ErrorCode: "invalid", Message: "插件输入格式不正确"})
		return 0
	}
	if admin, _ := input.Context["admin"].(bool); !admin {
		output(jsonResponse(http.StatusForbidden, map[string]any{"ok": false, "error": "仅管理员可访问"}))
		return 0
	}
	cfg := readConfig()
	basePath := text(input.Context, "plugin_base_path")
	if basePath == "" {
		basePath = "/__shorturl/admin/plugins/official.multidomain"
	}
	path := strings.TrimRight(strings.TrimSpace(input.Path), "/")
	if path == "" {
		path = "/"
	}
	switch path {
	case "/":
		if !strings.EqualFold(input.Method, http.MethodGet) {
			output(jsonResponse(http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "仅支持 GET 请求"}))
			return 0
		}
		output(httpHandleResponse{
			OK:          true,
			Status:      http.StatusOK,
			ContentType: "text/html",
			Body:        multidomain.BuildAdminPage(cfg, basePath),
		})
		return 0
	case "/api/domains":
		if !strings.EqualFold(input.Method, http.MethodGet) {
			output(jsonResponse(http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "仅支持 GET 请求"}))
			return 0
		}
		output(jsonResponse(http.StatusOK, map[string]any{"ok": true, "domains": cfg.Domains}))
		return 0
	case "/api/links":
		if !strings.EqualFold(input.Method, http.MethodPost) {
			output(jsonResponse(http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "仅支持 POST 请求"}))
			return 0
		}
		var body createLinkBody
		if err := json.Unmarshal([]byte(input.Body), &body); err != nil {
			output(jsonResponse(http.StatusBadRequest, map[string]any{"ok": false, "error": "请求 JSON 格式不正确"}))
			return 0
		}
		domain, ok := cfg.FindDomain(body.Domain)
		if !ok {
			output(jsonResponse(http.StatusBadRequest, map[string]any{"ok": false, "error": "域名未在多域名插件中配置"}))
			return 0
		}
		destination, err := multidomain.ValidateDestination(body.DestinationURL)
		if err != nil {
			output(jsonResponse(http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()}))
			return 0
		}
		code, err := multidomain.ValidateCode(body.Code)
		if err != nil {
			output(jsonResponse(http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()}))
			return 0
		}
		if code != "" && !cfg.AllowCustomCode {
			output(jsonResponse(http.StatusBadRequest, map[string]any{"ok": false, "error": "当前配置不允许自定义短码"}))
			return 0
		}
		result := callHostCreateLink(createLinkRequest{
			Code:           code,
			CodeLength:     cfg.CodeLength,
			DestinationURL: destination,
			Domain:         domain.Domain,
		})
		if !result.OK {
			status := http.StatusBadRequest
			switch result.ErrorCode {
			case "conflict":
				status = http.StatusConflict
			case "forbidden":
				status = http.StatusForbidden
			case "unavailable", "disabled", "not_configured":
				status = http.StatusServiceUnavailable
			}
			output(jsonResponse(status, map[string]any{"ok": false, "error": result.Message}))
			return 0
		}
		shortURL := multidomain.ComposeShortURL(text(input.Context, "base_url"), result.Domain, result.Code)
		output(jsonResponse(http.StatusCreated, map[string]any{
			"ok":        true,
			"code":      result.Code,
			"domain":    result.Domain,
			"short_url": shortURL,
		}))
		return 0
	default:
		output(jsonResponse(http.StatusNotFound, map[string]any{"ok": false, "error": "接口不存在"}))
		return 0
	}
}

//go:wasmexport test_connection
func test_connection() int32 {
	output(testResponse{OK: true, Steps: []testStep{{Name: "config", OK: true, Message: "多域名短链插件可用"}}})
	return 0
}

func readConfig() multidomain.Config {
	values := map[string]string{}
	for _, key := range []string{"domains", "allow_custom_code", "code_length", "page_title", "page_description"} {
		if value, ok := pdk.GetConfig(key); ok {
			values[key] = value
		}
	}
	return multidomain.ParseConfig(values)
}

func callHostCreateLink(request createLinkRequest) createLinkResult {
	payload, err := json.Marshal(request)
	if err != nil {
		return createLinkResult{ErrorCode: "invalid", Message: "创建短链请求编码失败"}
	}
	input := pdk.AllocateBytes(payload)
	defer input.Free()
	offset := hostCreateLink(input.Offset())
	memory := pdk.FindMemory(offset)
	var result createLinkResult
	if err := json.Unmarshal(memory.ReadBytes(), &result); err != nil {
		return createLinkResult{ErrorCode: "unavailable", Message: "创建短链响应解析失败"}
	}
	if result.Message == "" && result.ErrorCode != "" {
		result.Message = "创建短链失败"
	}
	return result
}

func jsonResponse(status int, payload map[string]any) httpHandleResponse {
	encoded, _ := json.Marshal(payload)
	return httpHandleResponse{
		OK:          true,
		Status:      status,
		ContentType: "application/json",
		Body:        string(encoded),
	}
}

func text(values map[string]any, key string) string {
	value, _ := values[key].(string)
	return value
}

func output(value any) {
	_ = pdk.OutputJSON(value)
}
