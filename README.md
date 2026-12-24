# qtcloud-meta

量潮元云。以**主数据加配套本体**为中心：主数据存事实（黄金记录、源 ID 映射、倒排索引、隔离区），配套本体存「什么算一致」（实体概念、识别规则、属性约束）；两者以对象存储的文件为存储基座。`0.1.1` 起按**域（domain）**隔离：域是对象键与接口路径的首段，`slug` 只在域内唯一，同一套事实准入层承接多朵云——已入 `meta`（元云自己）与 `pay`（支付云）两域。

- 方案与流程：[主数据与配套本体：现行方案](docs/index.md)
- 引论：[它、我、AI](docs/intro/index.md)
- 用户指南：[事实基础视角](docs/user-guide/index.md)
- 开发指南：[仓库现状、对象布局与规格](docs/dev-guide/index.md)
- 命令行：[CLI 文档](src/cli/docs/index.md)
- 用户技能：[assets/skills/qtcloud-meta](assets/skills/qtcloud-meta/SKILL.md)（`qtcloud-meta` 命令行配套技能：查、校、改本体与黄金记录，出分析报告）
- 对外介绍页：[site](src/site/)（`https://meta.cloud.quanttide.com`）
- 网页版只读展示：[lite](src/lite/)（`https://lite.meta.cloud.quanttide.com`，数据读 `/categories` 接口；元云元数据、不属任何域）
- 只读工作台：[studio](src/studio/)（Flutter Web 三页，按域选择 `meta` / `pay`；构建产物未上线）
- 服务端：[provider](src/provider/)（Go 单二进制 + FC 3.0；读面公开、写面两条要身份云令牌；`https://api.quanttide.com/qtcloud-meta`）

## 端位

| 端位 | 目录 | 发布 | 出口 |
|---|---|---|---|
| site | `src/site` | `site/v*` | `https://meta.cloud.quanttide.com` |
| lite | `src/lite` | `lite/v*` | `https://lite.meta.cloud.quanttide.com`（网页版只读展示） |
| studio | `src/studio` | `studio/v*` | Flutter Web 工作台（构建产物未上线） |
| cli | `src/cli` | `cli/v*` | 命令行 |
| provider | `src/provider` | `provider/v*` | `https://api.quanttide.com/qtcloud-meta` |

云资源清单见 [`manifests/terraform`](manifests/terraform/README.md)；发布流水线在 `.github/workflows/`（`deploy-site.yml`、`deploy-provider.yml`、`deploy-lite.yml`、`release-cli.yml`、`release-main.yml`）。
