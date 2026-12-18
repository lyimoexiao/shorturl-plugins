package publiclinks

import (
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var codePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{2,64}$`)

type Config struct {
	Title           string
	Description     string
	ScopeToHost     bool
	AllowCustomCode bool
	CodeLength      int
}

func ParseConfig(values map[string]string) Config {
	title := strings.TrimSpace(values["title"])
	if title == "" {
		title = "公共短链"
	}
	description := strings.TrimSpace(values["description"])
	if description == "" {
		description = "输入目标地址，快速生成可分享的短链接"
	}
	scopeToHost := true
	if raw, ok := values["scope_to_host"]; ok {
		scopeToHost = !strings.EqualFold(strings.TrimSpace(raw), "false")
	}
	allowCustomCode := true
	if raw, ok := values["allow_custom_code"]; ok {
		allowCustomCode = !strings.EqualFold(strings.TrimSpace(raw), "false")
	}
	codeLength, err := strconv.Atoi(strings.TrimSpace(values["code_length"]))
	if err != nil || codeLength < 4 {
		codeLength = 7
	}
	if codeLength > 32 {
		codeLength = 32
	}
	return Config{
		Title:           title,
		Description:     description,
		ScopeToHost:     scopeToHost,
		AllowCustomCode: allowCustomCode,
		CodeLength:      codeLength,
	}
}

func ValidateDestination(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("请输入目标地址")
	}
	if strings.ContainsAny(trimmed, " \t\r\n") {
		return "", fmt.Errorf("目标地址不能包含空白字符")
	}
	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", fmt.Errorf("目标地址必须是有效的 http 或 https 地址")
	}
	if parsed.User != nil {
		return "", fmt.Errorf("目标地址不能包含用户名或密码")
	}
	return trimmed, nil
}

func ValidateCode(raw string) (string, error) {
	code := strings.TrimSpace(raw)
	if code == "" {
		return "", nil
	}
	if !codePattern.MatchString(code) {
		return "", fmt.Errorf("短码只能包含 2-64 位字母、数字、下划线或连字符")
	}
	return code, nil
}

func ComposeShortURL(baseURL, requestHost, domain, code string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if domain != "" && strings.TrimSpace(requestHost) != "" {
		scheme := "https"
		if index := strings.Index(base, "://"); index > 0 {
			scheme = base[:index]
		}
		return scheme + "://" + strings.TrimSpace(requestHost) + "/" + code
	}
	if base == "" {
		return "/" + code
	}
	return base + "/" + code
}

func BuildHomePage(cfg Config, pluginBasePath string) string {
	baseJSON, _ := json.Marshal(strings.TrimRight(pluginBasePath, "/") + "/api/links")
	title := html.EscapeString(cfg.Title)
	description := html.EscapeString(cfg.Description)
	customCodeField := ""
	if cfg.AllowCustomCode {
		customCodeField = `<label class="field">
  <span>自定义短码（可选）</span>
  <input id="code" name="code" type="text" maxlength="64" autocomplete="off" placeholder="留空自动生成">
</label>`
	}
	return `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>` + title + `</title>
<script>(function(){function apply(t){if(t==='dark'||t==='light')document.documentElement.dataset.theme=t}try{apply(new URLSearchParams(location.search).get('theme'))}catch(e){}window.addEventListener('message',function(e){if(e.origin!==location.origin)return;var d=e.data;if(d&&d.type==='shorturl:theme')apply(d.theme)});})();</script>
<style>
:root{color-scheme:light dark;--bg:#f5f7fa;--card:#ffffff;--text:#1f2d3d;--muted:#606266;--border:#dcdfe6;--accent:#409eff;--success:#67c23a;--danger:#f56c6c;--fill:#f5f7fa}
:root[data-theme=light]{color-scheme:light}
:root[data-theme=dark]{color-scheme:dark;--bg:#141414;--card:#1d1e1f;--text:#e5eaf3;--muted:#a3a6ad;--border:#4c4d4f;--fill:#262727}
@media (prefers-color-scheme:dark){:root:not([data-theme=light]){color-scheme:dark;--bg:#141414;--card:#1d1e1f;--text:#e5eaf3;--muted:#a3a6ad;--border:#4c4d4f;--fill:#262727}}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;display:grid;place-items:center;padding:24px;background:var(--bg);color:var(--text);font-family:Inter,"PingFang SC","Microsoft YaHei",sans-serif}
main{width:min(100%,620px);padding:36px;border:1px solid var(--border);border-radius:14px;background:var(--card);box-shadow:0 12px 32px rgba(0,0,0,.08)}
h1{margin:0 0 8px;font-size:26px;line-height:1.35}
.desc{margin:0 0 24px;color:var(--muted);line-height:1.7}
form{display:flex;flex-direction:column;gap:16px}
.field{display:flex;flex-direction:column;gap:6px;color:var(--muted);font-size:13px}
input{height:40px;padding:0 12px;border:1px solid var(--border);border-radius:8px;background:var(--card);color:var(--text);font:inherit;outline:none}
input:focus{border-color:var(--accent);box-shadow:0 0 0 2px rgba(64,158,255,.15)}
button{height:40px;border:0;border-radius:8px;background:var(--accent);color:#fff;font:inherit;font-weight:600;cursor:pointer}
button:disabled{opacity:.6;cursor:not-allowed}
.error{min-height:20px;color:var(--danger);font-size:13px}
.result{display:none;margin-top:20px;padding:16px;border:1px solid var(--border);border-radius:10px;background:var(--fill)}
.result.visible{display:block}
.result-label{color:var(--muted);font-size:12px;margin-bottom:8px}
.result-row{display:flex;align-items:center;gap:10px}
.result-row a{flex:1;color:var(--accent);word-break:break-all;text-decoration:none;font-weight:600}
.copy{width:auto;padding:0 14px;height:34px;background:transparent;color:var(--accent);border:1px solid var(--accent)}
.copy:hover{background:rgba(64,158,255,.08)}
.footer{margin-top:20px;text-align:right;font-size:13px}
.footer a{color:var(--muted);text-decoration:none}
</style>
</head>
<body>
<main>
<h1>` + title + `</h1>
<p class="desc">` + description + `</p>
<form id="create-form" novalidate>
  <label class="field">
    <span>目标地址</span>
    <input id="destination" name="destination_url" type="url" inputmode="url" required placeholder="https://example.com/path">
  </label>
  ` + customCodeField + `
  <div class="error" id="error" role="alert"></div>
  <button id="submit" type="submit">生成短链</button>
</form>
<div class="result" id="result">
  <div class="result-label">短链接已生成</div>
  <div class="result-row">
    <a id="short-url" href="#" target="_blank" rel="noopener noreferrer"></a>
    <button type="button" class="copy" id="copy">复制</button>
  </div>
</div>
<div class="footer"><a href="/admin/">管理后台</a></div>
</main>
<script>
(function () {
  var endpoint = ` + string(baseJSON) + `;
  var form = document.getElementById('create-form');
  var submit = document.getElementById('submit');
  var errorBox = document.getElementById('error');
  var resultBox = document.getElementById('result');
  var shortLink = document.getElementById('short-url');
  var copyButton = document.getElementById('copy');
  var currentShortURL = '';
  function showError(message) { errorBox.textContent = message || ''; }
  form.addEventListener('submit', function (event) {
    event.preventDefault();
    showError('');
    var payload = { destination_url: document.getElementById('destination').value.trim() };
    var codeInput = document.getElementById('code');
    if (codeInput && codeInput.value.trim()) payload.code = codeInput.value.trim();
    submit.disabled = true;
    submit.textContent = '生成中...';
    fetch(endpoint, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload)
    }).then(function (response) {
      return response.json().then(function (data) { return { ok: response.ok, data: data }; });
    }).then(function (result) {
      if (!result.ok || !result.data || !result.data.short_url) {
        throw new Error((result.data && result.data.error) || '创建短链失败');
      }
      currentShortURL = result.data.short_url;
      shortLink.href = currentShortURL;
      shortLink.textContent = currentShortURL;
      resultBox.classList.add('visible');
    }).catch(function (error) {
      resultBox.classList.remove('visible');
      showError(error.message || '创建短链失败');
    }).finally(function () {
      submit.disabled = false;
      submit.textContent = '生成短链';
    });
  });
  copyButton.addEventListener('click', function () {
    if (!currentShortURL) return;
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(currentShortURL).then(function () {
        copyButton.textContent = '已复制';
        setTimeout(function () { copyButton.textContent = '复制'; }, 1500);
      }).catch(function () {});
    }
  });
})();
</script>
</body>
</html>`
}
