# ShortURL Plugins

[![License: MITNC-1.0](https://img.shields.io/badge/License-MITNC--1.0-red.svg)](LICENSE)

ShortURL 插件仓库，提供遵循 ShortURL 插件 ABI 的受控 WASM 插件源码、构建脚本与发布包。

## 插件目录

每个插件独立存放在 `plugins/<plugin-id>/` 下，通常包含：

- `manifest.json`：插件 ID、版本、权限、配置/目标/规则字段 Schema、资源限制。
- `cmd/` 与 `internal/`：插件入口和业务逻辑。
- `scripts/build.sh` 与 `scripts/package.sh`：测试、构建 WASM 和生成发布包。
- `README.md`：该插件的配置、行为、构建与许可证说明。

当前默认插件保留在 `plugins/` 中，请以各插件目录内的 README 为准。

## 独立性与商标

本仓库中的插件均为独立实现，与任何上游服务提供方不存在隶属、合作、授权或背书关系。插件仅通过用户配置的服务地址和公开 HTTP API 工作；相关项目名称与商标归各自权利人所有。

## 插件契约

- 插件包为 ZIP，根目录必须包含 `manifest.json` 与 `manifest.json` 指定的 `.wasm` 入口。
- 插件运行时为 WASM（Extism），按 Manifest 声明的扩展导出 `target_resolve`、`rule_evaluate`、`page_render`、`request_guard`、`challenge_verify`、`http_handle`、`browse_list` 与 `test_connection`。
- 插件可作为短链规则引擎的规则使用：声明 `rule.evaluate` 与 `request.read` 权限，并通过 `rule_fields` 声明规则配置 Schema；宿主按 Schema 生成可视化表单并校验，规则输出 `allow`、`deny`、`page` 或 `error`。
- 同步目标解析只允许返回 `http` / `https` 目标地址；网络、密钥和请求上下文均需在 Manifest 中声明并由管理员启用确认。
- 插件密码等密钥字段由宿主加密保存，插件源码和发布包不得包含真实密钥。

## 构建与打包

在对应插件目录内构建并打包：

```bash
cd plugins/<plugin-id>
./scripts/build.sh
./scripts/package.sh
```

构建会先运行插件逻辑测试，再生成 `plugin.wasm`。打包脚本在仓库根目录的 `dist/` 下生成插件 ZIP 与 SHA-256 校验文件；`dist/`、`plugin.wasm` 和临时 ZIP 不提交 Git。

## 安装

在 ShortURL 管理后台的“插件管理”中上传 ZIP 包，按 Manifest 完成配置并测试通过后即可启用。

## 相关文档

- [ShortURL](https://github.com/lyimoexiao/shorturl)
- [ShortURL 插件生态与动态目标说明](https://github.com/lyimoexiao/shorturl/blob/main/docs/plugin-roadmap.md)
- [ShortURL 开发文档](https://github.com/lyimoexiao/shorturl/blob/main/docs/development.md)

## 许可证

本项目采用 [MIT + NO CLAUDE License (MITNC-1.0)](LICENSE)（SPDX：`LicenseRef-MITNC-1.0`）：基于 MIT 条款，但明确排除 Anthropic, PBC 及其关联方；完整定义与条款见 `LICENSE`。该许可证属于 source-available，并非 OSI 认可的开源许可证。插件依赖的 Extism Go PDK 采用 BSD-3-Clause，许可证见 [licenses/extism-go-pdk-BSD-3-Clause.txt](licenses/extism-go-pdk-BSD-3-Clause.txt)。
