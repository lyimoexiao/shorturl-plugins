# OpenList 插件（`official.openlist`）

通过一个或多个 OpenList 实例的公开 HTTP API，把文件路径解析为下载直链，并提供供 ShortURL 管理后台 Explorer 使用的目录浏览能力。

## 接口契约

插件实现 ShortURL 插件 ABI `api_version = 1` 的导出：

- `target_resolve`：输入 `target_config.path`（文件路径）与可选 `target_config.instance`（实例标识），返回 OpenList `data.raw_url`（经过相对地址补全和协议校验）及缓存 TTL。
- `browse_list`：输入 `{source, path, page, page_size}`，返回实例列表、目录项与分页信息。
- `test_connection`：依次对每个实例执行 `GET /ping`、`POST /api/auth/login`；提供目标路径时再执行 `GET /api/fs/get?path=...`。

## 配置

| 字段 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `instances` | list | 必填 | OpenList 实例列表，1–8 项；每项包含 `id`、`name`、`base_url`、`username`、`password` |
| `request_timeout_ms` | integer | `2000` | 单次 OpenList API 请求超时，范围 100–3000ms |
| `cache_ttl_seconds` | integer | `60` | 解析缓存时间，范围 0–3600 秒 |
| `allow_private_networks` | boolean | `false` | 是否允许访问受信内网/本机 OpenList；云元数据与 link-local 始终被拒绝 |

目标字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `instance` | string | 实例标识，留空使用第一个实例 |
| `path` | string | 以 `/` 开头的 OpenList 文件路径，支持中文和空格 |

## 多实例与多文件目标

- 每个实例独立保存登录 token（位于插件运行时变量），遇到 401/403 时自动重新登录并最多重试一次。
- 短链可配置多个插件目标（不同实例、不同文件路径），与静态目标混合使用，并统一走负载均衡、主备探测与健康探测。
- 在 ShortURL 管理后台的短链 Drawer 中，插件目标提供“浏览选择”，打开 OpenList Explorer 选择实例、目录与文件；多目标模式下可一次添加多个文件。

## 安全与行为

- 仅通过宿主 `shorturl_http` 能力发起 HTTP 请求；域名白名单来自 `instances.base_url`。
- 只返回 `data.raw_url`，不会把 `/api/fs/get` 地址作为跳转目标。
- 目录、空 `raw_url`、非 `http(s)` 地址和带凭据的 URL 均视为失败。
- 上游错误仅返回通用诊断，不含密码、token 或签名下载地址。
- 密码等密钥由宿主加密保存，不会回显。

## 升级说明

`0.2.0` 将单实例配置字段 `base_url` / `username` / `password` 升级为 `instances` 列表。从 `0.1.0` 升级后需要重新配置实例列表并保存，再启用插件。

## 开发与打包

```bash
./scripts/build.sh
go test ./internal/openlist
./scripts/package.sh
```

`package.sh` 在仓库根目录 `dist/` 下生成 `official.openlist-<version>.zip` 及 SHA-256 校验文件。

## 许可证

OpenList 插件以 MIT + NO CLAUDE License (MITNC-1.0) 发布；WASM 包内使用的 `github.com/extism/go-pdk` 采用 BSD-3-Clause，许可证文本见仓库 `licenses/extism-go-pdk-BSD-3-Clause.txt`。
