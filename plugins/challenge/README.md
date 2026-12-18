# 验证挑战插件（`official.challenge`）

在短链跳转前按条件插入人机验证页面，支持 Cloudflare Turnstile 与 Google reCAPTCHA v2。

## 配置

| 字段 | 说明 |
| --- | --- |
| `provider` | `turnstile` 或 `recaptcha` |
| `site_key` / `secret_key` | 验证服务站点密钥与密钥；Secret Key 加密保存 |
| `page_title` / `page_message` | 验证页文案 |
| `link_codes` | 仅对这些短码生效；留空表示所有短链 |
| `ua_contains` / `referer_contains` / `country_codes` | 触发验证的条件组，组间为 AND，组内逗号分隔为 OR |
| `exclude_ua_contains` | 命中任一关键字时跳过验证 |
| `clearance_minutes` | 验证通过后的免验证时长（1–1440 分钟） |

## 行为

- 声明 `request.guard` 与 `challenge.verify` 扩展，申请 `http.request`、`secrets.read`、`request.read` 权限。
- 验证页通过宿主 `POST /__shorturl/challenge/verify` 提交 token，由宿主向验证服务发起校验并签发 HttpOnly 验证通过 Cookie。
- 修改插件配置或版本后，已有验证通过状态自动失效。
- 出站域名白名单仅包含 `https://challenges.cloudflare.com` 与 `https://www.google.com`。

## 构建

```bash
./scripts/build.sh
./scripts/package.sh
```
