package openlist

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
)

const (
	DefaultRequestTimeoutMS = 2000
	MaxRequestTimeoutMS     = 3000
	DefaultCacheTTLSeconds  = 60
	MaxCacheTTLSeconds      = 3600
	DefaultBrowsePageSize   = 50
)

var instanceIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

type Instance struct {
	ID       string
	Name     string
	Base     *url.URL
	BaseURL  string
	Username string
	Password string
}

func (instance Instance) DisplayName() string {
	if strings.TrimSpace(instance.Name) != "" {
		return instance.Name
	}
	return instance.ID
}

type Config struct {
	Instances            []Instance
	RequestTimeoutMS     int
	CacheTTLSeconds      int
	AllowPrivateNetworks bool
}

func (cfg Config) Instance(id string) (Instance, error) {
	target := strings.TrimSpace(id)
	if target == "" {
		if len(cfg.Instances) == 0 {
			return Instance{}, fmt.Errorf("未配置 OpenList 实例")
		}
		return cfg.Instances[0], nil
	}
	for _, instance := range cfg.Instances {
		if instance.ID == target {
			return instance, nil
		}
	}
	return Instance{}, fmt.Errorf("未找到 OpenList 实例 %q", target)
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

type FSListEntry struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	IsDir    bool   `json:"is_dir"`
	Modified string `json:"modified"`
}

type FSListResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Content []FSListEntry `json:"content"`
		Total   int64         `json:"total"`
	} `json:"data"`
}

type BrowseEntry struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	IsDir      bool   `json:"is_dir"`
	Selectable bool   `json:"selectable"`
	Size       int64  `json:"size,omitempty"`
	Modified   string `json:"modified,omitempty"`
}

type BrowseSource struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type BrowseOutput struct {
	Sources  []BrowseSource `json:"sources"`
	Source   string         `json:"source"`
	Path     string         `json:"path"`
	Parent   string         `json:"parent,omitempty"`
	Entries  []BrowseEntry  `json:"entries"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

func ParseConfig(values map[string]string) (Config, error) {
	instances, err := parseInstances(values["instances"])
	if err != nil {
		return Config{}, err
	}
	return Config{
		Instances:            instances,
		RequestTimeoutMS:     boundedInt(values["request_timeout_ms"], DefaultRequestTimeoutMS, 100, MaxRequestTimeoutMS),
		CacheTTLSeconds:      boundedInt(values["cache_ttl_seconds"], DefaultCacheTTLSeconds, 0, MaxCacheTTLSeconds),
		AllowPrivateNetworks: strings.EqualFold(strings.TrimSpace(values["allow_private_networks"]), "true"),
	}, nil
}

func parseInstances(raw string) ([]Instance, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("OpenList 实例未配置")
	}
	var items []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		BaseURL  string `json:"base_url"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
		return nil, fmt.Errorf("OpenList 实例配置格式不正确")
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("至少配置一个 OpenList 实例")
	}
	instances := make([]Instance, 0, len(items))
	seen := make(map[string]bool, len(items))
	for index, item := range items {
		id := strings.TrimSpace(item.ID)
		if !instanceIDPattern.MatchString(id) {
			return nil, fmt.Errorf("第 %d 个 OpenList 实例标识格式不正确", index+1)
		}
		if seen[id] {
			return nil, fmt.Errorf("OpenList 实例标识 %q 重复", id)
		}
		seen[id] = true
		base, normalized, err := NormalizeBaseURL(item.BaseURL)
		if err != nil {
			return nil, fmt.Errorf("实例 %s：%s", id, err.Error())
		}
		username := strings.TrimSpace(item.Username)
		if username == "" {
			return nil, fmt.Errorf("实例 %s 未配置用户名", id)
		}
		if item.Password == "" {
			return nil, fmt.Errorf("实例 %s 未配置密码", id)
		}
		instances = append(instances, Instance{
			ID:       id,
			Name:     strings.TrimSpace(item.Name),
			Base:     base,
			BaseURL:  normalized,
			Username: username,
			Password: item.Password,
		})
	}
	return instances, nil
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

func FSListURL(base *url.URL) string {
	return Endpoint(base, "/api/fs/list", nil)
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

func TargetInstance(targetConfig map[string]any) (string, error) {
	if len(targetConfig) == 0 {
		return "", nil
	}
	raw, exists := targetConfig["instance"]
	if !exists || raw == nil {
		return "", nil
	}
	value, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("OpenList 实例标识必须是字符串")
	}
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", nil
	}
	if len(trimmed) > 64 || strings.ContainsAny(trimmed, "\x00\r\n") {
		return "", fmt.Errorf("OpenList 实例标识不正确")
	}
	return trimmed, nil
}

func BuildFSListBody(targetPath string, page, perPage int) string {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = DefaultBrowsePageSize
	}
	payload, _ := json.Marshal(map[string]any{
		"path":     targetPath,
		"password": "",
		"page":     page,
		"per_page": perPage,
		"refresh":  false,
	})
	return string(payload)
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

func ParseFSListResponse(body []byte) (FSListResponse, error) {
	var response FSListResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return FSListResponse{}, fmt.Errorf("OpenList 目录列表响应格式不正确")
	}
	return response, nil
}

func BuildBrowseEntries(response FSListResponse, parentPath string) []BrowseEntry {
	entries := make([]BrowseEntry, 0, len(response.Data.Content))
	for _, item := range response.Data.Content {
		name := strings.TrimSpace(item.Name)
		if name == "" || strings.ContainsAny(name, "/\x00\r\n") {
			continue
		}
		entries = append(entries, BrowseEntry{
			Name:       name,
			Path:       JoinPath(parentPath, name),
			IsDir:      item.IsDir,
			Selectable: !item.IsDir,
			Size:       item.Size,
			Modified:   item.Modified,
		})
	}
	return entries
}

func JoinPath(parent, name string) string {
	base := strings.TrimRight(parent, "/")
	if base == "" {
		base = ""
	}
	return base + "/" + name
}

func ParentPath(value string) string {
	cleaned := path.Clean("/" + strings.TrimSpace(value))
	if cleaned == "/" {
		return ""
	}
	parent := path.Dir(cleaned)
	if parent == "." || parent == "/" {
		return "/"
	}
	return parent
}

func TokenVarKey(instanceID string) string {
	return "openlist_token_" + instanceID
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
