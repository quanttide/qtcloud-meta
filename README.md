# qtcloud-meta

量潮元云。系统的元认知工具：写资料的 AI 没有连续的记忆，写下的资料容易概念不一致；本仓把「什么算一致」立成概念体系（范式、范畴、属性……），用命令行拿它照系统写下的资料。

- 方案与流程：[三层极简架构方案](docs/index.md)
- 命令与用法：[CLI 文档](src/cli/docs/index.md)
- 对外介绍页：[site](src/site/)（`meta.cloud.quanttide.com`）
- 微信小程序：[lite](src/lite/)（只读展示：首页 + 标准范畴）
- 工作台设计：[studio 交互设计](docs/dev-guide/studio.md)（范畴维护页、侧边导航壳）
- 服务端：[provider](src/provider/)（骨架与身份回查：`/healthz`、`/version`、`/me`；接入 `api.quanttide.com/qtcloud-meta`）

## 端位

| 端位 | 目录 | 发布 | 出口 |
|---|---|---|---|
| site | `src/site` | `site/v*` | `https://meta.cloud.quanttide.com` |
| lite | `src/lite` | `lite/v*` | 微信小程序（只读展示） |
| studio | `src/studio` | `studio/v*` | Flutter Web 工作台 |
| cli | `src/cli` | `cli/v*` | 命令行 |
| provider | `src/provider` | `provider/v*` | `https://api.quanttide.com/qtcloud-meta` |

云资源清单见 [`manifests/terraform`](manifests/terraform/README.md)；两条发布流水线在 `.github/workflows/`（`deploy-site.yml`、`deploy-provider.yml`）。
