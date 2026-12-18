package challenge

import (
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"strconv"
	"strings"
)

const (
	ProviderTurnstile = "turnstile"
	ProviderRecaptcha = "recaptcha"
)

type Config struct {
	Provider          string
	SiteKey           string
	SecretKey         string
	PageTitle         string
	PageMessage       string
	LinkCodes         []string
	UAContains        []string
	ExcludeUAContains []string
	RefererContains   []string
	CountryCodes      []string
	ClearanceMinutes  int
}

type RequestContext struct {
	LinkCode    string
	UserAgent   string
	Referer     string
	CountryCode string
	ClientIP    string
	PluginID    string
	Endpoint    string
}

func ParseConfig(values map[string]string) Config {
	provider := strings.ToLower(strings.TrimSpace(values["provider"]))
	if provider == "" {
		provider = ProviderTurnstile
	}
	minutes := boundedInt(values["clearance_minutes"], 30, 1, 1440)
	return Config{
		Provider:          provider,
		SiteKey:           strings.TrimSpace(values["site_key"]),
		SecretKey:         values["secret_key"],
		PageTitle:         strings.TrimSpace(values["page_title"]),
		PageMessage:       strings.TrimSpace(values["page_message"]),
		LinkCodes:         splitList(values["link_codes"]),
		UAContains:        splitList(values["ua_contains"]),
		ExcludeUAContains: splitList(values["exclude_ua_contains"]),
		RefererContains:   splitList(values["referer_contains"]),
		CountryCodes:      upperList(splitList(values["country_codes"])),
		ClearanceMinutes:  minutes,
	}
}

func Match(cfg Config, ctx RequestContext) bool {
	if len(cfg.ExcludeUAContains) > 0 && containsAnyFold(ctx.UserAgent, cfg.ExcludeUAContains) {
		return false
	}
	if len(cfg.LinkCodes) > 0 && !containsExact(cfg.LinkCodes, ctx.LinkCode) {
		return false
	}
	if len(cfg.CountryCodes) > 0 && !containsExact(cfg.CountryCodes, strings.ToUpper(strings.TrimSpace(ctx.CountryCode))) {
		return false
	}
	if len(cfg.UAContains) > 0 && !containsAnyFold(ctx.UserAgent, cfg.UAContains) {
		return false
	}
	if len(cfg.RefererContains) > 0 && !containsAnyFold(ctx.Referer, cfg.RefererContains) {
		return false
	}
	return true
}

func ApplyRuleConfig(base Config, values map[string]string) Config {
	base.LinkCodes = nil
	base.UAContains = splitList(values["ua_contains"])
	base.ExcludeUAContains = splitList(values["exclude_ua_contains"])
	base.RefererContains = splitList(values["referer_contains"])
	base.CountryCodes = upperList(splitList(values["country_codes"]))
	return base
}

func BuildChallengePage(cfg Config, ctx RequestContext) (string, error) {
	if cfg.Provider != ProviderTurnstile && cfg.Provider != ProviderRecaptcha {
		return "", fmt.Errorf("不支持的验证服务")
	}
	title := cfg.PageTitle
	if title == "" {
		title = "安全验证"
	}
	message := cfg.PageMessage
	if message == "" {
		message = "请完成下方验证后继续访问"
	}
	endpoint := ctx.Endpoint
	if endpoint == "" {
		endpoint = "/__shorturl/challenge/verify"
	}
	pluginID, _ := json.Marshal(ctx.PluginID)
	linkCode, _ := json.Marshal(ctx.LinkCode)
	endpointJSON, _ := json.Marshal(endpoint)
	scriptURL := "https://challenges.cloudflare.com/turnstile/v0/api.js"
	widget := `<div class="cf-turnstile" data-sitekey="` + html.EscapeString(cfg.SiteKey) + `" data-theme="auto" data-callback="onChallengeToken" data-error-callback="onChallengeError" data-expired-callback="onChallengeExpired"></div>`
	if cfg.Provider == ProviderRecaptcha {
		scriptURL = "https://www.google.com/recaptcha/api.js"
		widget = `<div class="g-recaptcha" data-sitekey="` + html.EscapeString(cfg.SiteKey) + `" data-callback="onChallengeToken" data-error-callback="onChallengeError" data-expired-callback="onChallengeExpired"></div>`
	}
	page := `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>` + html.EscapeString(title) + `</title>
<script src="` + scriptURL + `" async defer></script>
<script>(function(){function apply(t){if(t==='dark'||t==='light')document.documentElement.dataset.theme=t}try{apply(new URLSearchParams(location.search).get('theme'))}catch(e){}window.addEventListener('message',function(e){if(e.origin!==location.origin)return;var d=e.data;if(d&&d.type==='shorturl:theme')apply(d.theme)});})();</script>
<style>
:root{color-scheme:light dark;--bg:#f5f7fa;--card:#ffffff;--text:#1f2d3d;--muted:#606266;--border:#e4e7ed;--accent:#409eff;--danger:#f56c6c}
:root[data-theme=light]{color-scheme:light}
:root[data-theme=dark]{color-scheme:dark;--bg:#141414;--card:#1d1e1f;--text:#e5eaf3;--muted:#a3a6ad;--border:#363637;--accent:#409eff}
@media (prefers-color-scheme:dark){:root:not([data-theme=light]){color-scheme:dark;--bg:#141414;--card:#1d1e1f;--text:#e5eaf3;--muted:#a3a6ad;--border:#363637;--accent:#409eff}}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;display:grid;place-items:center;padding:24px;background:var(--bg);color:var(--text);font-family:Inter,"PingFang SC","Microsoft YaHei",sans-serif}
main{width:min(100%,460px);padding:36px 32px;border:1px solid var(--border);border-radius:14px;background:var(--card);box-shadow:0 12px 32px rgba(0,0,0,.08);text-align:center}
h1{margin:0 0 10px;font-size:24px}
p{margin:0 0 22px;color:var(--muted);line-height:1.7}
.widget{display:flex;justify-content:center;min-height:78px}
.error{min-height:22px;margin-top:14px;color:var(--danger);font-size:13px}
</style>
</head>
<body>
<main>
<h1>` + html.EscapeString(title) + `</h1>
<p>` + html.EscapeString(message) + `</p>
<div class="widget">` + widget + `</div>
<div class="error" id="challenge-error" role="alert"></div>
</main>
<script>
(function () {
  var endpoint = ` + string(endpointJSON) + `;
  var pluginId = ` + string(pluginID) + `;
  var linkCode = ` + string(linkCode) + `;
  var busy = false;
  var errorBox = document.getElementById('challenge-error');
  function showError(message) { if (errorBox) errorBox.textContent = message || ''; }
  window.onChallengeToken = function (token) {
    if (busy || !token) return;
    busy = true;
    showError('');
    fetch(endpoint, {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ plugin_id: pluginId, code: linkCode, token: token })
    }).then(function (response) {
      return response.json().then(function (data) { return { ok: response.ok, data: data }; });
    }).then(function (result) {
      if (result.ok && result.data && result.data.status === 'ok') {
        location.reload();
        return;
      }
      busy = false;
      showError((result.data && result.data.error) || '验证失败，请重试');
      if (window.turnstile && window.turnstile.reset) window.turnstile.reset();
      if (window.grecaptcha && window.grecaptcha.reset) window.grecaptcha.reset();
    }).catch(function () {
      busy = false;
      showError('验证请求失败，请重试');
    });
  };
  window.onChallengeError = function () { showError('验证组件加载失败，请刷新重试'); };
  window.onChallengeExpired = function () { showError('验证已过期，请重新完成验证'); };
})();
</script>
</body>
</html>`
	return page, nil
}

func VerifyURL(provider string) string {
	if provider == ProviderRecaptcha {
		return "https://www.google.com/recaptcha/api/siteverify"
	}
	return "https://challenges.cloudflare.com/turnstile/v0/siteverify"
}

func ScriptURL(provider string) string {
	if provider == ProviderRecaptcha {
		return "https://www.google.com/recaptcha/api.js"
	}
	return "https://challenges.cloudflare.com/turnstile/v0/api.js"
}

func BuildVerifyForm(secret, token, remoteIP string) string {
	values := url.Values{}
	values.Set("secret", secret)
	values.Set("response", token)
	if strings.TrimSpace(remoteIP) != "" {
		values.Set("remoteip", strings.TrimSpace(remoteIP))
	}
	return values.Encode()
}

func ParseVerifyResponse(body []byte) (bool, error) {
	var payload struct {
		Success    bool     `json:"success"`
		ErrorCodes []string `json:"error-codes"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return false, fmt.Errorf("验证服务响应格式不正确")
	}
	if !payload.Success && len(payload.ErrorCodes) > 0 {
		return false, nil
	}
	return payload.Success, nil
}

func splitList(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '，' || r == '\n' || r == '\r'
	})
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func upperList(values []string) []string {
	result := make([]string, len(values))
	for index, value := range values {
		result[index] = strings.ToUpper(value)
	}
	return result
}

func containsExact(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func containsAnyFold(value string, keywords []string) bool {
	lower := strings.ToLower(value)
	for _, keyword := range keywords {
		if strings.Contains(lower, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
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
