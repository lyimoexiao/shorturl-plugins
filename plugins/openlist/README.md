# OpenList 插件（`official.openlist`）

OpenList 插件通过 OpenList HTTP API 解析文件路径，并返回可直接跳转的下载直链。

## 接口契约

插件实现 ShortURL 插件 ABI `api_version = 1` 的 `target.resolve` 和 `test_connection` 导出：

- 输入：`target_config.path` 为以 `/` 开头的 OpenList 文件路径。
- 输出：`target_url` 为 OpenList `data.raw_url`（经过相对地址补全和协议校验），并返回缓存 TTL。
- 连接测试：依次执行 `GET /ping`、`POST /api/auth/login`，提供路径时再执行 `GET /api/fs/get?path=...`。

## 配置

| 字段 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `base_url` | URL | 必填 | OpenList 地址，可带部署路径前缀 |
| `username` | string | 必填 | 专用 OpenList 服务账号 |
| `password` | secret | 必填 | 加密保存，保存后不回显 |
| `request_timeout_ms` | integer | `2000` | 单次 OpenList API 请求超时，范围 100–3000ms |
| `cache_ttl_seconds` | integer | `60` | 解析缓存时间，范围 0–3600 秒 |
| `allow_private_networks` | boolean | `false` | 是否允许访问受信内网/本机 OpenList；云元数据与 link-local 始终被拒绝 |

目标字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `path` | string | 以 `/` 开头的 OpenList 文件路径，支持中文和空格 |

## 安全与行为

- 仅通过宿主提供的 `shorturl_http` 能力发起 HTTP 请求；域名白名单来自 `base_url`。
- 登录 token 只保存在插件运行时的受控变量中，不写入日志或访问记录；遇到 401/403 时重新登录并最多重试一次。
- 只返回 `data.raw_url`，不会把 `/api/fs/get` 地址作为跳转目标。
- 目录、空 `raw_url`、非 `http(s)` 地址和带凭据的 URL 均视为失败。
- 上游错误仅返回通用诊断，不含密码、token 或签名下载地址。

## 开发与打包

```bash
./scripts/build.sh
go test ./internal/openlist
./scripts/package.sh
```

`package.sh` 会在仓库根目录 `dist/` 下生成 `official.openlist-<version>.zip` 及 SHA-256 校验文件。

## 许可证

OpenList 插件以 MIT 许可证发布；WASM 包内使用的 `github.com/extism/go-pdk` 采用 BSD-3-Clause，许可证文本见仓库 `licenses/extism-go-pdk-BSD-3-Clause.txt`。
