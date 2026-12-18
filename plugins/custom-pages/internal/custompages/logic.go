package custompages

import (
	"html"
	"strconv"
	"strings"
)

type PageConfig struct {
	Enabled bool
	Title   string
	HTML    string
}

type PageContext struct {
	Status  int
	Title   string
	Code    string
	Path    string
	Message string
	Host    string
	BaseURL string
}

func DefaultTitle(page string) string {
	switch page {
	case "home":
		return "ShortURL"
	case "forbidden":
		return "访问受限"
	case "not_found":
		return "页面不存在"
	case "error":
		return "服务暂时不可用"
	default:
		return "ShortURL"
	}
}

func DefaultMessage(page string) string {
	switch page {
	case "home":
		return "短链服务运行正常"
	case "forbidden":
		return "当前访问不满足该短链的访问条件"
	case "not_found":
		return "你访问的页面或短链不存在"
	case "error":
		return "服务暂时不可用，请稍后重试"
	default:
		return ""
	}
}

func Render(page string, cfg PageConfig, ctx PageContext) string {
	if ctx.Title == "" {
		ctx.Title = cfg.Title
	}
	if ctx.Title == "" {
		ctx.Title = DefaultTitle(page)
	}
	if ctx.Message == "" {
		ctx.Message = DefaultMessage(page)
	}
	values := map[string]string{
		"status":  strconv.Itoa(ctx.Status),
		"title":   html.EscapeString(ctx.Title),
		"code":    html.EscapeString(ctx.Code),
		"path":    html.EscapeString(ctx.Path),
		"message": html.EscapeString(ctx.Message),
	}
	template := strings.TrimSpace(cfg.HTML)
	if template == "" {
		return BuiltinTemplate(values)
	}
	for key, value := range values {
		template = strings.ReplaceAll(template, "{{"+key+"}}", value)
	}
	return template
}

func BuiltinTemplate(values map[string]string) string {
	status := values["status"]
	if status == "" {
		status = "200"
	}
	title := values["title"]
	message := values["message"]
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
main{width:min(100%,560px);padding:40px 36px;border:1px solid var(--border);border-radius:14px;background:var(--card);box-shadow:0 12px 32px rgba(0,0,0,.08);text-align:center}
.status{display:inline-flex;align-items:center;justify-content:center;min-width:64px;height:32px;padding:0 12px;border-radius:999px;background:rgba(64,158,255,.12);color:var(--accent);font-weight:700;letter-spacing:.04em}
h1{margin:18px 0 10px;font-size:26px;line-height:1.35}
p{margin:0;color:var(--muted);line-height:1.7;word-break:break-word}
.path{margin-top:14px;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:12px;color:var(--muted);word-break:break-all}
.links{margin-top:24px;display:flex;justify-content:center;gap:12px;flex-wrap:wrap}
a{color:var(--accent);text-decoration:none;font-size:14px}
a:hover{text-decoration:underline}
</style>
</head>
<body>
<main>
<div class="status">` + status + `</div>
<h1>` + title + `</h1>
<p>` + message + `</p>
` + optionalPath(values["path"]) + `
<div class="links"><a href="/admin/">管理后台</a></div>
</main>
</body>
</html>`
}

func optionalPath(path string) string {
	if strings.TrimSpace(path) == "" {
		return ""
	}
	return `<div class="path">` + path + `</div>`
}
