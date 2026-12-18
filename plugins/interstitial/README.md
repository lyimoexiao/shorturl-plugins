# 中间页插件（`official.interstitial`）

在命中条件的短链跳转前展示中转提示页，支持倒计时自动跳转或手动确认。

## 配置

| 字段 | 说明 |
| --- | --- |
| `link_codes` | 仅匹配指定短码；留空表示所有短链 |
| `ua_contains` / `referer_contains` / `country_codes` | 匹配条件，组间 AND，组内逗号分隔 OR |
| `exclude_ua_contains` | 命中任一关键字时跳过中间页 |
| `delay_seconds` | 自动跳转倒计时秒数，0–60；0 表示仅手动点击按钮 |
| `title` / `message` / `button_text` | 页面文案 |
| `show_target_url` | 是否显示完整目标地址，目标主机始终显示 |

## 行为

- 声明 `request.guard` 扩展与 `request.read` 权限；不访问网络、不申请密钥权限。
- 页面中的目标地址和配置文本均经过 HTML 转义，跳转按钮使用 `rel="noopener noreferrer"`。
- 自动跳转使用 `location.replace`，不会将中间页留在浏览器历史中。

## 构建

```bash
./scripts/build.sh
./scripts/package.sh
```
