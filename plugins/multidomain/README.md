# 多域名短链插件（`official.multidomain`）

配置多个访问域名，让不同域名拥有独立的短码空间，并可在后台“多域名短链”菜单中直接创建和管理。

## 配置

| 字段 | 说明 |
| --- | --- |
| `domains` | 域名列表（1–32 项），每项包含必填的 `domain` 和可选 `label`；短码唯一性按 `(域名, 短码)` 计算 |
| `allow_custom_code` | 是否允许填写自定义短码 |
| `code_length` | 自动生成短码长度，4–32 |
| `page_title` / `page_description` | 浏览器页标题与页面说明（页面大标题由宿主 `.page-heading` 显示） |

## 行为

- 声明 `http.handle` 与 `domain.registry` 扩展，申请 `links.write` 权限。
- 通过 `admin_pages` 在后台左侧注册“多域名短链”菜单，主内容区以 iframe 嵌入插件页面。
- 插件页面跟随宿主亮暗主题；所有接口只接受管理员上下文（`context.admin = true`），公开插件路由访问返回 403。
- 插件页面通过宿主 `/api/links` 读取短链列表，通过自身 `/api/links` 接口调用宿主创建短链。
- 启用本插件后，宿主会校验所有绑定域名的短链（包括管理 API、公共短链插件创建的短链）必须属于已配置域名。
- 与公共短链插件兼容：公共短链开启“按当前访问域名创建”后，在已配置域名上创建的短链会绑定该域名，并可在此页面查看和管理。
- 不同域名下允许使用相同的短码，例如 `a.example.com/demo` 与 `b.example.com/demo` 指向不同目标。

## 构建

```bash
./scripts/build.sh
./scripts/package.sh
```
