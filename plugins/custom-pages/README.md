# 自定义页面插件（`official.custom-pages`）

接管 ShortURL 的默认页、403、404 和 503 页面，支持自定义标题与 HTML 模板。

## 配置

| 字段 | 说明 |
| --- | --- |
| `home_enabled` / `home_title` / `home_html` | 根路径 `/` 自定义页面；默认关闭，避免与其他主页插件冲突 |
| `forbidden_enabled` / `forbidden_title` / `forbidden_html` | 短链停用、过期或规则拒绝时的 403 页面 |
| `not_found_enabled` / `not_found_title` / `not_found_html` | 未知短链或页面的 404 页面 |
| `error_enabled` / `error_title` / `error_html` | 目标解析失败时的 503 页面 |

`*_html` 留空时使用内置响应式亮/暗色模板。自定义 HTML 支持 `{{status}}`、`{{title}}`、`{{code}}`、`{{path}}`、`{{message}}` 占位符，占位符内容会被 HTML 转义。

## 行为

- 声明 `page.render` 扩展；根路径无插件处理时返回 404，不会自动跳转到管理后台。
- 启用主页时请确保只启用一个页面插件，插件按安装顺序匹配。
- 不申请任何额外权限，不访问网络。

## 构建

```bash
./scripts/build.sh
./scripts/package.sh
```
