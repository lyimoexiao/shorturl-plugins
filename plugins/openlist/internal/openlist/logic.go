package openlist

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const (
	DefaultRequestTimeoutMS = 2000
	MaxRequestTimeoutMS     = 3000
	DefaultCacheTTLSeconds  = 60
	MaxCacheTTLSeconds      = 3600
)

type Config struct {
	Base                 *url.URL
	BaseURL              string
	Username             string
	Password             string
	RequestTimeoutMS     int
	CacheTTLSeconds      int
	AllowPrivateNetworks bool
}

type LoginResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Token string `json:"token"`
	} `json:"data"`
}

type FSGetResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		RawURL string `json:"raw_url"`
		IsDir  bool   `json:"is_dir"`
	} `json:"data"`
}

func ParseConfig(values map[string]string) (Config, error) {
	baseRaw := strings.TrimSpace(values["base_url"])
	if baseRaw == "" {
		return Config{}, fmt.Errorf("OpenList 地址未配置")
	}
	base, normalized, err := NormalizeBaseURL(baseRaw)
	if err != nil {
		return Config{}, err
	}
	username := strings.TrimSpace(values["username"])
	if username == "" {
		return Config{}, fmt.Errorf("OpenList 用户名未配置")
	}
	password := values["password"]
	if password == "" {
		return Config{}, fmt.Errorf("OpenList 密码未配置")
	}
	return Config{
		Base:                 base,
		BaseURL:              normalized,
		Username:             username,
		Password:             password,
		RequestTimeoutMS:     boundedInt(values["request_timeout_ms"], DefaultRequestTimeoutMS, 100, MaxRequestTimeoutMS),
		CacheTTLSeconds:      boundedInt(values["cache_ttl_seconds"], DefaultCacheTTLSeconds, 0, MaxCacheTTLSeconds),
		AllowPrivateNetworks: strings.EqualFold(strings.TrimSpace(values["allow_private_networks"]), "true"),
	}, nil
}

func NormalizeBaseURL(raw string) (*url.URL, string, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, "", fmt.Errorf("OpenList 地址格式不正确")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, "", fmt.Errorf("OpenList 地址必须使用 http 或 https")
	}
	if parsed.Host == "" || parsed.User != nil {
		return nil, "", fmt.Errorf("OpenList 地址缺少有效主机名")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, "", fmt.Errorf("OpenList 地址不能包含查询参数或片段")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawPath = ""
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed, parsed.String(), nil
}

func Endpoint(base *url.URL, apiPath string, query url.Values) string {
	target := *base
	target.Path = strings.TrimRight(base.Path, "/") + apiPath
	target.RawPath = ""
	target.RawQuery = query.Encode()
	return target.String()
}

func FSGetURL(base *url.URL, filePath string) string {
	query := url.Values{}
	query.Set("path", filePath)
	return Endpoint(base, "/api/fs/get", query)
}

func ValidateTargetPath(value string) (string, error) {
	if value == "" {
		return "", fmt.Errorf("OpenList 文件路径不能为空")
	}
	if !strings.HasPrefix(value, "/") {
		return "", fmt.Errorf("OpenList 文件路径必须以 / 开头")
	}
	if len(value) > 4096 {
		return "", fmt.Errorf("OpenList 文件路径过长")
	}
	if strings.ContainsAny(value, "\x00\r\n") {
		return "", fmt.Errorf("OpenList 文件路径包含非法字符")
	}
	return value, nil
}

func TargetPath(targetConfig map[string]any) (string, error) {
	if len(targetConfig) == 0 {
		return "", nil
	}
	raw, exists := targetConfig["path"]
	if !exists || raw == nil {
		return "", nil
	}
	value, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("OpenList 文件路径必须是字符串")
	}
	if value == "" {
		return "", nil
	}
	return ValidateTargetPath(value)
}

func ResolveRawURL(base *url.URL, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("OpenList 未返回下载地址")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("OpenList 返回的下载地址无效")
	}
	if !parsed.IsAbs() {
		relativeBase := *base
		if relativeBase.Path == "" {
			relativeBase.Path = "/"
		} else if !strings.HasSuffix(relativeBase.Path, "/") {
			relativeBase.Path += "/"
		}
		parsed = relativeBase.ResolveReference(parsed)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("OpenList 下载地址必须使用 http 或 https")
	}
	if parsed.Host == "" || parsed.User != nil {
		return "", fmt.Errorf("OpenList 下载地址缺少有效主机名")
	}
	return parsed.String(), nil
}

func ParseLoginResponse(body []byte) (string, error) {
	var response LoginResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("OpenList 登录响应格式不正确")
	}
	if response.Code != 0 && response.Code != 200 {
		return "", fmt.Errorf("OpenList 登录失败（code %d）", response.Code)
	}
	token := strings.TrimSpace(response.Data.Token)
	if token == "" {
		return "", fmt.Errorf("OpenList 未返回登录令牌")
	}
	return token, nil
}

func ParseFSGetResponse(body []byte) (FSGetResponse, error) {
	var response FSGetResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return FSGetResponse{}, fmt.Errorf("OpenList 文件信息响应格式不正确")
	}
	return response, nil
}

func boundedInt(raw string, fallback, minimum, maximum int) int {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	if value < minimum {
		return minimum
	}
	if value > maximum {
		return maximum
	}
	return value
}
