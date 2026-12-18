package interstitial

import (
	"encoding/json"
	"html"
	"net/url"
	"strconv"
	"strings"
)

type Config struct {
	LinkCodes         []string
	UAContains        []string
	ExcludeUAContains []string
	RefererContains   []string
	CountryCodes      []string
	DelaySeconds      int
	Title             string
	Message           string
	ButtonText        string
	ShowTargetURL     bool
}

type RequestContext struct {
	LinkCode    string
	TargetURL   string
	UserAgent   string
	Referer     string
	CountryCode string
}

func ParseConfig(values map[string]string) Config {
	title := strings.TrimSpace(values["title"])
	if title == "" {
		title = "即将离开当前页面"
	}
	message := strings.TrimSpace(values["message"])
	if message == "" {
		message = "你即将访问外部链接，请确认目标地址后继续。"
	}
	buttonText := strings.TrimSpace(values["button_text"])
	if buttonText == "" {
		buttonText = "继续访问"
	}
	delay, err := strconv.Atoi(strings.TrimSpace(values["delay_seconds"]))
	if err != nil {
		delay = 5
	}
	if delay < 0 {
		delay = 0
	}
	if delay > 60 {
		delay = 60
	}
	showTarget := true
	if raw, ok := values["show_target_url"]; ok {
		showTarget = !strings.EqualFold(strings.TrimSpace(raw), "false")
	}
	return Config{
		LinkCodes:         splitList(values["link_codes"]),
		UAContains:        splitList(values["ua_contains"]),
		ExcludeUAContains: splitList(values["exclude_ua_contains"]),
		RefererContains:   splitList(values["referer_contains"]),
		CountryCodes:      upperList(splitList(values["country_codes"])),
		DelaySeconds:      delay,
		Title:             title,
		Message:           message,
		ButtonText:        buttonText,
		ShowTargetURL:     showTarget,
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

func BuildPage(cfg Config, ctx RequestContext) string {
	targetJSON, _ := json.Marshal(ctx.TargetURL)
	delayJSON, _ := json.Marshal(cfg.DelaySeconds)
	title := html.EscapeString(cfg.Title)
	message := html.EscapeString(cfg.Message)
	button := html.EscapeString(cfg.ButtonText)
	target := html.EscapeString(ctx.TargetURL)
	targetHost := ""
	if parsed, err := url.Parse(ctx.TargetURL); err == nil {
		targetHost = parsed.Host
	}
	hostBlock := ""
	if targetHost != "" {
		hostBlock = `<div class="host">` + html.EscapeString(targetHost) + `</div>`
	}
	urlBlock := ""
	if cfg.ShowTargetURL {
		urlBlock = `<div class="target">` + target + `</div>`
	}
	countdownBlock := ""
	if cfg.DelaySeconds > 0 {
		countdownBlock = `<div class="countdown" id="countdown">` + strconv.Itoa(cfg.DelaySeconds) + ` 秒后自动跳转</div>`
	} else {
		countdownBlock = `<div class="countdown">请点击下方按钮确认继续访问</div>`
	}
	return `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>` + title + `</title>
<script>(function(){function apply(t){if(t==='dark'||t==='light')document.documentElement.dataset.theme=t}try{apply(new URLSearchParams(location.search).get('theme'))}catch(e){}window.addEventListener('message',function(e){if(e.origin!==location.origin)return;var d=e.data;if(d&&d.type==='shorturl:theme')apply(d.theme)});})();</script>
<style>
:root{color-scheme:light dark;--bg:#f5f7fa;--card:#ffffff;--text:#1f2d3d;--muted:#606266;--border:#e4e7ed;--accent:#409eff}
:root[data-theme=light]{color-scheme:light}
:root[data-theme=dark]{color-scheme:dark;--bg:#141414;--card:#1d1e1f;--text:#e5eaf3;--muted:#a3a6ad;--border:#363637;--accent:#409eff}
@media (prefers-color-scheme:dark){:root:not([data-theme=light]){color-scheme:dark;--bg:#141414;--card:#1d1e1f;--text:#e5eaf3;--muted:#a3a6ad;--border:#363637;--accent:#409eff}}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;display:grid;place-items:center;padding:24px;background:var(--bg);color:var(--text);font-family:Inter,"PingFang SC","Microsoft YaHei",sans-serif}
main{width:min(100%,560px);padding:36px 32px;border:1px solid var(--border);border-radius:14px;background:var(--card);box-shadow:0 12px 32px rgba(0,0,0,.08)}
h1{margin:0 0 12px;font-size:24px;line-height:1.35}
p{margin:0;color:var(--muted);line-height:1.7}
.destination{margin:20px 0;padding:14px;border:1px solid var(--border);border-radius:10px;background:var(--bg)}
.host{font-weight:600;word-break:break-all}
.target{margin-top:6px;color:var(--muted);font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:12px;word-break:break-all}
.countdown{margin-bottom:16px;color:var(--muted);font-size:13px}
.button{display:inline-flex;align-items:center;justify-content:center;width:100%;height:40px;border-radius:8px;background:var(--accent);color:#fff;text-decoration:none;font-weight:600}
.button:hover{opacity:.9}
</style>
</head>
<body>
<main>
<h1>` + title + `</h1>
<p>` + message + `</p>
<div class="destination">` + hostBlock + urlBlock + `</div>
` + countdownBlock + `
<a class="button" href="` + target + `" rel="noopener noreferrer">` + button + `</a>
</main>
<script>
(function () {
  var targetURL = ` + string(targetJSON) + `;
  var delay = ` + string(delayJSON) + `;
  var countdown = document.getElementById('countdown');
  if (!delay || delay <= 0) return;
  var remaining = delay;
  function tick() {
    if (remaining <= 0) {
      location.replace(targetURL);
      return;
    }
    if (countdown) countdown.textContent = remaining + ' 秒后自动跳转';
    remaining -= 1;
    setTimeout(tick, 1000);
  }
  setTimeout(tick, 1000);
})();
</script>
</body>
</html>`
}

func splitList(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '，' || r == '\n' || r == '\r'
	})
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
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
