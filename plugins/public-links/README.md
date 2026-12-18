# 公共短链插件（`official.public-links`）

在根路径 `/` 展示公共短链创建页，并通过插件专属接口创建短链，无需登录管理后台。

## 配置

| 字段 | 说明 |
| --- | --- |
| `title` / `description` | 公共创建页标题与说明 |
| `scope_to_host` | 默认开启，创建的短链绑定当前访问域名；可与多域名短链插件配合 |
| `allow_custom_code` | 是否允许访客填写自定义短码 |
| `code_length` | 自动生成短码长度，4–32 |

## 接口

插件声明 `page.render`、`http.handle` 扩展与 `links.write` 权限：

- `GET /`：渲染公共创建页（插件声明 `home` 页面）。
- `POST /__shorturl/plugins/official.public-links/api/links`：请求体 `{ "destination_url": "https://...", "code": "可选" }`。
- 创建成功返回 `201` 与 `{ "ok": true, "code": "...", "domain": "...", "short_url": "..." }`。
- 目标地址使用宿主校验；短码冲突返回 `409`；域名未在多域名插件中配置时返回 `403`。
- 如启用了多域名插件，公共短链按当前域名创建时会自动校验域名白名单。

## 构建

```bash
./scripts/build.sh
./scripts/package.sh
```
