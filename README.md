# ShortURL Plugins

ShortURL 官方插件仓库，提供遵循 ShortURL 插件 ABI 的受控 WASM 插件源码与发布包。

## 官方插件

| 插件 | 插件 ID | 状态 | 说明 |
| --- | --- | --- | --- |
| [OpenList](plugins/openlist/README.md) | `official.openlist` | 已实现 | 通过 OpenList HTTP API 将文件路径解析为下载直链，供 ShortURL 短链跳转 |

OpenList 插件仅通过公开 HTTP API 对接，不链接、复制或内嵌 OpenList 源码。

## OpenList 插件发布包

在 `plugins/openlist` 目录构建并打包：

```bash
cd plugins/openlist
./scripts/build.sh
./scripts/package.sh
```

构建会先运行 OpenList 逻辑测试，再生成 `plugin.wasm`。打包脚本在仓库根目录生成：

- `dist/official.openlist-<version>.zip`：包含 `manifest.json` 与 `plugin.wasm`
- `dist/official.openlist-<version>.zip.sha256`：发布包 SHA-256 校验值

在 ShortURL 管理后台的“插件管理”中上传 ZIP 包，完成配置并测试通过后即可启用。OpenList 服务账号、允许内网访问和缓存策略见 [插件说明](plugins/openlist/README.md)。

## 插件契约

- 插件包为 ZIP，根目录必须包含 `manifest.json` 与 `manifest.json` 指定的 `.wasm` 入口。
- 插件运行时为 WASM（Extism），通过宿主导出 `target_resolve` 与 `test_connection`。
- 同步目标解析只允许返回 `http` / `https` 目标地址；网络、密钥和请求上下文均需在 Manifest 中声明并由管理员启用确认。
- 插件密码等密钥字段由宿主加密保存，插件源码和发布包不得包含真实密钥。

## 相关文档

- [ShortURL](https://github.com/lyimoexiao/shorturl)
- [ShortURL 插件生态与动态目标说明](https://github.com/lyimoexiao/shorturl/blob/main/docs/plugin-roadmap.md)
- [ShortURL 开发文档](https://github.com/lyimoexiao/shorturl/blob/main/docs/development.md)

## 许可证

本项目采用 MIT 许可证，见 [LICENSE](LICENSE)。OpenList 插件使用的 Extism Go PDK 采用 BSD-3-Clause，许可证见 [licenses/extism-go-pdk-BSD-3-Clause.txt](licenses/extism-go-pdk-BSD-3-Clause.txt)。
