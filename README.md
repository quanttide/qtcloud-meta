# qtcloud-meta

量潮元云。以**主数据加配套本体**为中心：主数据存事实（黄金记录、源 ID 映射、倒排索引），配套本体存「什么算一致」（实体概念、识别规则、属性约束）；两者都以对象存储的文件为存储基座。现行的主数据 + 本体 MVP 是草案（单一主数据域·客户，规格见 [provider 开发指南](docs/dev-guide/provider.md)）；已上线的是命令行三条分析命令与 provider 骨架。

- 方案与流程：[主数据与配套本体：现行方案](docs/index.md)
- 命令与用法：[CLI 文档](src/cli/docs/index.md)
- 对外介绍页：[site](src/site/)（`meta.cloud.quanttide.com`）
- 网页版只读展示：[lite](src/lite/)（`https://lite.meta.cloud.quanttide.com`，首页 + 标准范畴，数据读 `/categories` 接口）
- 工作台设计：[studio 交互设计](docs/dev-guide/studio.md)（范畴维护页、侧边导航壳）
- 服务端：[provider](src/provider/)（骨架与身份回查：`/healthz`、`/version`、`/me`；接入 `api.quanttide.com/qtcloud-meta`）

## 端位

| 端位 | 目录 | 发布 | 出口 |
|---|---|---|---|
| site | `src/site` | `site/v*` | `https://meta.cloud.quanttide.com` |
| lite | `src/lite` | `lite/v*` | `https://lite.meta.cloud.quanttide.com`（网页版只读展示） |
| studio | `src/studio` | `studio/v*` | Flutter Web 工作台 |
| cli | `src/cli` | `cli/v*` | 命令行 |
| provider | `src/provider` | `provider/v*` | `https://api.quanttide.com/qtcloud-meta` |

云资源清单见 [`manifests/terraform`](manifests/terraform/README.md)；两条发布流水线在 `.github/workflows/`（`deploy-site.yml`、`deploy-provider.yml`）。
