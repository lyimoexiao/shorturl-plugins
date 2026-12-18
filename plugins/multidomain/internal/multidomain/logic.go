package multidomain

import (
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var (
	domainPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)*$`)
	codePattern   = regexp.MustCompile(`^[A-Za-z0-9_-]{2,64}$`)
)

type Domain struct {
	Domain string `json:"domain"`
	Label  string `json:"label,omitempty"`
}

type Config struct {
	Domains         []Domain
	AllowCustomCode bool
	CodeLength      int
	PageTitle       string
	PageDescription string
}

func ParseConfig(values map[string]string) Config {
	domains := make([]Domain, 0)
	if raw := strings.TrimSpace(values["domains"]); raw != "" {
		var items []struct {
			Domain string `json:"domain"`
			Label  string `json:"label"`
		}
		if err := json.Unmarshal([]byte(raw), &items); err == nil {
			seen := map[string]bool{}
			for _, item := range items {
				domain, ok := NormalizeDomain(item.Domain)
				if !ok || seen[domain] {
					continue
				}
				seen[domain] = true
				domains = append(domains, Domain{Domain: domain, Label: strings.TrimSpace(item.Label)})
			}
		}
	}
	allowCustom := true
	if raw, ok := values["allow_custom_code"]; ok {
		allowCustom = !strings.EqualFold(strings.TrimSpace(raw), "false")
	}
	title := strings.TrimSpace(values["page_title"])
	if title == "" {
		title = "多域名短链"
	}
	description := strings.TrimSpace(values["page_description"])
	if description == "" {
		description = "为已配置的域名创建与管理独立短链"
	}
	codeLength, err := strconv.Atoi(strings.TrimSpace(values["code_length"]))
	if err != nil || codeLength < 4 {
		codeLength = 7
	}
	if codeLength > 32 {
		codeLength = 32
	}
	return Config{
		Domains:         domains,
		AllowCustomCode: allowCustom,
		CodeLength:      codeLength,
		PageTitle:       title,
		PageDescription: description,
	}
}

func NormalizeDomain(raw string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(raw))
	value = strings.TrimSuffix(value, ".")
	if value == "" || strings.ContainsAny(value, "/\\@?# \t\r\n") {
		return "", false
	}
	host, port := value, ""
	if parsedHost, parsedPort, err := net.SplitHostPort(value); err == nil {
		host, port = parsedHost, parsedPort
	} else if strings.Count(value, ":") == 1 {
		index := strings.LastIndexByte(value, ':')
		host, port = value[:index], value[index+1:]
	} else if strings.Count(value, ":") > 1 {
		return "", false
	}
	host = strings.TrimSuffix(host, ".")
	if host == "" || len(host) > 253 {
		return "", false
	}
	for _, label := range strings.Split(host, ".") {
		if !domainPattern.MatchString(label) {
			return "", false
		}
	}
	if port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return "", false
		}
		if number == 80 || number == 443 {
			port = ""
		} else {
			port = strconv.Itoa(number)
		}
	}
	if port != "" {
		return host + ":" + port, true
	}
	return host, true
}

func (cfg Config) FindDomain(raw string) (Domain, bool) {
	normalized, ok := NormalizeDomain(raw)
	if !ok {
		return Domain{}, false
	}
	for _, item := range cfg.Domains {
		if item.Domain == normalized {
			return item, true
		}
	}
	return Domain{}, false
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

func ComposeShortURL(baseURL, domain, code string) string {
	scheme := "https"
	if index := strings.Index(baseURL, "://"); index > 0 {
		scheme = baseURL[:index]
	}
	return scheme + "://" + domain + "/" + code
}

func BuildAdminPage(cfg Config, pluginBasePath string) string {
	configJSON, _ := json.Marshal(map[string]any{
		"basePath":        strings.TrimRight(pluginBasePath, "/"),
		"allowCustomCode": cfg.AllowCustomCode,
		"pageTitle":       cfg.PageTitle,
		"pageDescription": cfg.PageDescription,
		"domains":         cfg.Domains,
	})
	options := `<option value="">全部域名</option>`
	for _, item := range cfg.Domains {
		label := item.Domain
		if item.Label != "" {
			label = item.Domain + "（" + item.Label + "）"
		}
		options += `<option value="` + html.EscapeString(item.Domain) + `">` + html.EscapeString(label) + `</option>`
	}
	createOptions := ""
	for _, item := range cfg.Domains {
		label := item.Domain
		if item.Label != "" {
			label = item.Domain + "（" + item.Label + "）"
		}
		createOptions += `<option value="` + html.EscapeString(item.Domain) + `">` + html.EscapeString(label) + `</option>`
	}
	title := html.EscapeString(cfg.PageTitle)
	description := html.EscapeString(cfg.PageDescription)
	codeInput := ""
	if cfg.AllowCustomCode {
		codeInput = `<input id="link-code" type="text" maxlength="64" autocomplete="off" placeholder="留空自动生成">`
	}
	return `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>` + title + `</title>
<script>(function(){function apply(t){if(t==='dark'||t==='light')document.documentElement.dataset.theme=t}try{apply(new URLSearchParams(location.search).get('theme'))}catch(e){}window.addEventListener('message',function(e){if(e.origin!==location.origin)return;var d=e.data;if(d&&d.type==='shorturl:theme')apply(d.theme)});})();</script>
<style>
:root{color-scheme:light dark;--bg:#f5f7fa;--card:#ffffff;--text:#303133;--muted:#909399;--border:#dcdfe6;--light-border:#ebeef5;--accent:#409eff;--danger:#f56c6c;--success:#67c23a;--fill:#f5f7fa}
:root[data-theme=light]{color-scheme:light}
:root[data-theme=dark]{color-scheme:dark;--bg:#141414;--card:#1d1e1f;--text:#e5eaf3;--muted:#a3a6ad;--border:#4c4d4f;--light-border:#363637;--accent:#409eff;--fill:#262727}
@media (prefers-color-scheme:dark){:root:not([data-theme=light]){color-scheme:dark;--bg:#141414;--card:#1d1e1f;--text:#e5eaf3;--muted:#a3a6ad;--border:#4c4d4f;--light-border:#363637;--accent:#409eff;--fill:#262727}}
*{box-sizing:border-box}
body{margin:0;padding:20px 24px 32px;background:var(--bg);color:var(--text);font-family:Inter,"PingFang SC","Microsoft YaHei",sans-serif}
.desc{margin:0 0 18px;color:var(--muted);font-size:13px}
.card{border:1px solid var(--light-border);border-radius:8px;background:var(--card);padding:18px;box-shadow:0 1px 4px rgba(0,0,0,.04)}
.create-grid{display:grid;grid-template-columns:200px 1fr 200px auto;gap:12px;align-items:end}
label{display:flex;flex-direction:column;gap:6px;color:var(--muted);font-size:12px}
select,input{height:36px;padding:0 10px;border:1px solid var(--border);border-radius:6px;background:var(--card);color:var(--text);font:inherit;outline:none}
select:focus,input:focus{border-color:var(--accent)}
button{height:36px;padding:0 16px;border:0;border-radius:6px;background:var(--accent);color:#fff;font:inherit;font-weight:600;cursor:pointer}
button:disabled{opacity:.6;cursor:not-allowed}
.error{min-height:20px;margin-top:10px;color:var(--danger);font-size:13px}
.success{min-height:20px;margin-top:10px;color:var(--success);font-size:13px;word-break:break-all}
.toolbar{display:flex;align-items:center;justify-content:space-between;gap:12px;margin:20px 0 12px}
.toolbar label{flex-direction:row;align-items:center;gap:8px}
.toolbar select{width:240px}
table{width:100%;border-collapse:collapse;font-size:13px}
th,td{padding:10px 12px;border-bottom:1px solid var(--light-border);text-align:left;vertical-align:middle}
th{color:var(--muted);font-weight:500;background:var(--fill)}
td a{color:var(--accent);text-decoration:none;font-weight:600}
td .dest{max-width:420px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;display:block;color:var(--muted)}
.tag{display:inline-flex;align-items:center;height:22px;padding:0 8px;border-radius:4px;font-size:12px;border:1px solid var(--border);color:var(--muted)}
.tag.active{color:var(--success);border-color:rgba(103,194,58,.4);background:rgba(103,194,58,.08)}
.empty{padding:36px 0;text-align:center;color:var(--muted)}
.pager{display:flex;align-items:center;justify-content:flex-end;gap:8px;margin-top:14px;color:var(--muted);font-size:13px}
.pager button{height:28px;padding:0 10px;background:transparent;color:var(--text);border:1px solid var(--border)}
@media (max-width:900px){.create-grid{grid-template-columns:1fr}}
</style>
</head>
<body>
<p class="desc">` + description + `</p>
<div class="card">
  <div class="create-grid">
    <label>域名<select id="create-domain">` + createOptions + `</select></label>
    <label>目标地址<input id="create-destination" type="url" placeholder="https://example.com/path"></label>
    <label>自定义短码（可选）` + codeInput + `</label>
    <button id="create-button" type="button">创建短链</button>
  </div>
  <div class="error" id="create-error" role="alert"></div>
  <div class="success" id="create-success"></div>
</div>
<div class="toolbar">
  <label>筛选域名<select id="filter-domain">` + options + `</select></label>
  <button id="refresh-button" type="button">刷新</button>
</div>
<div class="card">
  <table>
    <thead><tr><th>域名</th><th>短码</th><th>目标地址</th><th>状态</th><th>创建时间</th></tr></thead>
    <tbody id="link-rows"></tbody>
  </table>
  <div class="empty" id="empty-state" style="display:none">暂无短链</div>
  <div class="pager" id="pager" style="display:none">
    <span id="page-info"></span>
    <button id="prev-page" type="button">上一页</button>
    <button id="next-page" type="button">下一页</button>
  </div>
</div>
<script>
(function () {
  var config = ` + string(configJSON) + `;
  var links = [];
  var currentPage = 1;
  var pageSize = 10;
  var createButton = document.getElementById('create-button');
  var createError = document.getElementById('create-error');
  var createSuccess = document.getElementById('create-success');
  var filterSelect = document.getElementById('filter-domain');
  var rowsBody = document.getElementById('link-rows');
  var emptyState = document.getElementById('empty-state');
  var pager = document.getElementById('pager');
  var pageInfo = document.getElementById('page-info');
  var prevButton = document.getElementById('prev-page');
  var nextButton = document.getElementById('next-page');
  function setText(id, value) { var el = document.getElementById(id); if (el) el.textContent = value || ''; }
  function formatDate(value) {
    if (!value) return '-';
    var date = new Date(value);
    return isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN');
  }
  function filteredLinks() {
    var domain = filterSelect.value;
    return links.filter(function (link) { return !domain || link.domain === domain; });
  }
  function render() {
    var list = filteredLinks();
    var totalPages = Math.max(1, Math.ceil(list.length / pageSize));
    if (currentPage > totalPages) currentPage = totalPages;
    var pageItems = list.slice((currentPage - 1) * pageSize, currentPage * pageSize);
    rowsBody.innerHTML = '';
    emptyState.style.display = list.length === 0 ? 'block' : 'none';
    pager.style.display = list.length === 0 ? 'none' : 'flex';
    pageInfo.textContent = '第 ' + currentPage + ' / ' + totalPages + ' 页，共 ' + list.length + ' 条';
    prevButton.disabled = currentPage <= 1;
    nextButton.disabled = currentPage >= totalPages;
    pageItems.forEach(function (link) {
      var row = document.createElement('tr');
      var domainCell = document.createElement('td');
      domainCell.textContent = link.domain || '任意域名';
      var codeCell = document.createElement('td');
      var linkEl = document.createElement('a');
      linkEl.href = link.short_url || '#';
      linkEl.target = '_blank';
      linkEl.rel = 'noopener noreferrer';
      linkEl.textContent = link.code || '';
      codeCell.appendChild(linkEl);
      var destCell = document.createElement('td');
      var dest = document.createElement('span');
      dest.className = 'dest';
      dest.textContent = link.destination_url || (link.targets && link.targets[0] && link.targets[0].url) || '-';
      dest.title = dest.textContent;
      destCell.appendChild(dest);
      var statusCell = document.createElement('td');
      var tag = document.createElement('span');
      tag.className = 'tag' + (link.active ? ' active' : '');
      tag.textContent = link.active ? '启用' : '停用';
      statusCell.appendChild(tag);
      var createdCell = document.createElement('td');
      createdCell.textContent = formatDate(link.created_at);
      row.appendChild(domainCell);
      row.appendChild(codeCell);
      row.appendChild(destCell);
      row.appendChild(statusCell);
      row.appendChild(createdCell);
      rowsBody.appendChild(row);
    });
  }
  function loadLinks() {
    fetch('/api/links', { credentials: 'same-origin', headers: { 'Accept': 'application/json' } })
      .then(function (response) {
        if (!response.ok) throw new Error('加载短链失败（HTTP ' + response.status + '）');
        return response.json();
      })
      .then(function (data) { links = Array.isArray(data) ? data : []; render(); })
      .catch(function (error) { createError.textContent = error.message || '加载短链失败'; });
  }
  createButton.addEventListener('click', function () {
    createError.textContent = '';
    createSuccess.textContent = '';
    var destination = document.getElementById('create-destination').value.trim();
    var domain = document.getElementById('create-domain').value;
    var codeInput = document.getElementById('link-code');
    var code = codeInput ? codeInput.value.trim() : '';
    if (!destination) { createError.textContent = '请输入目标地址'; return; }
    createButton.disabled = true;
    createButton.textContent = '创建中...';
    fetch(config.basePath + '/api/links', {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ domain: domain, destination_url: destination, code: code })
    }).then(function (response) {
      return response.json().then(function (data) { return { ok: response.ok, data: data }; });
    }).then(function (result) {
      if (!result.ok || !result.data || !result.data.short_url) {
        throw new Error((result.data && result.data.error) || '创建短链失败');
      }
      createSuccess.textContent = '已创建：' + result.data.short_url;
      document.getElementById('create-destination').value = '';
      if (codeInput) codeInput.value = '';
      loadLinks();
    }).catch(function (error) {
      createError.textContent = error.message || '创建短链失败';
    }).finally(function () {
      createButton.disabled = false;
      createButton.textContent = '创建短链';
    });
  });
  filterSelect.addEventListener('change', function () { currentPage = 1; render(); });
  document.getElementById('refresh-button').addEventListener('click', loadLinks);
  prevButton.addEventListener('click', function () { if (currentPage > 1) { currentPage--; render(); } });
  nextButton.addEventListener('click', function () { currentPage++; render(); });
  loadLinks();
})();
</script>
</body>
</html>`
}
