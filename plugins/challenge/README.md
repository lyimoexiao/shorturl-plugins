# 验证挑战插件（`official.challenge`）

在短链跳转前按条件插入人机验证页面，支持 Cloudflare Turnstile 与 Google reCAPTCHA v2；可作为全局请求守卫，也可作为短链规则引擎中的插件规则使用。

## 配置

| 字段 | 说明 |
| --- | --- |
| `provider` | `turnstile` 或 `recaptcha` |
| `site_key` / `secret_key` | 验证服务站点密钥与密钥；Secret Key 加密保存 |
| `page_title` / `page_message` | 验证页文案 |
| `link_codes` | 全局守卫模式下仅对这些短码生效；留空表示所有短链 |
| `ua_contains` / `referer_contains` / `country_codes` | 全局守卫模式下的触发条件组，组间为 AND，组内逗号分隔为 OR |
| `exclude_ua_contains` | 全局守卫模式下命中任一关键字时跳过验证 |
| `clearance_minutes` | 验证通过后的免验证时长（1–1440 分钟） |

## 行为

- 声明 `request.guard`、`challenge.verify` 与 `rule.evaluate` 扩展，申请 `http.request`、`secrets.read`、`request.read` 权限。
- 全局守卫模式使用插件配置中的短码、UA、Referer 与国家地区条件。
- 规则模式在短链规则的“规则插件”中选择本插件，并通过 `rule_fields` 可视化配置 UA、排除 UA、Referer、国家地区条件；规则条件完全独立于全局守卫条件，留空表示不限制。
- 同一短链配置了本插件规则后，该短链不再重复执行本插件的全局守卫，由规则本身决定是否展示验证页。
- 规则条件命中、尚未通过验证时返回 `page`；已持有有效清除 Cookie 或条件未命中时返回 `allow`；插件配置异常时返回 `error`。
- 验证页通过宿主 `POST /__shorturl/challenge/verify` 提交 token，由宿主向验证服务发起校验并签发 HttpOnly 验证通过 Cookie。
- 修改插件配置或版本后，已有验证通过状态自动失效。
- 出站域名白名单仅包含 `https://challenges.cloudflare.com` 与 `https://www.google.com`。

## 构建

```bash
./scripts/build.sh
./scripts/package.sh
```
