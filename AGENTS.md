# AGENTS.md

## 仓库是什么

qtcloud-meta 是量潮元云的应用仓：元云以主数据加配套本体为中心——主数据存事实（黄金记录、源 ID 映射、倒排索引），配套本体存「什么算一致」（实体概念、识别规则、属性约束），存储基座是对象存储。仓下五个端位：`src/site` 对外介绍页、`src/lite` 微信小程序（只读展示）、`src/studio` 工作台（Flutter Web）、`src/cli` 命令行（范式内 / 范式间 / 属性校准，已上线）、`src/provider` 服务端（Go，现行只有骨架与身份回查）。

## 关键文件

| 文件 | 管什么 |
|---|---|
| `README.md` | 端位导航与出口 |
| `CONTRIBUTING.md` | 数据纪律、发布、提交——**提交前必读** |
| `CHANGELOG.md` | 仓库级变更；各端位版本在各自 `src/<端>/CHANGELOG.md` |
| `docs/` | 三层极简架构方案、用户指南、开发指南 |
| `manifests/terraform/` | 云资源清单（FC、数据桶、站点模块） |
| `.github/workflows/` | `deploy-provider.yml`、`deploy-site.yml`、`release-cli.yml` |

## 工作纪律

- provider：`cd src/provider && go build ./... && go vet ./... && go test ./...`；`gofmt -l .` 空。
- site：`cd src/site && npm run build && npm run lint && npm test`。
- 发布按端位打标签（`provider/v*`、`site/v*`、`cli/v*`、`lite/v*`、`studio/v*`）；标签只在发版时打，平时不凭空打。
- 每次更新以后提交到云端：一轮更新做完（代码、文档、版本与 CHANGELOG 同步、验证通过）即 commit 并 push，不把改动留在本地；子模块指针逐层更新到父仓与根仓。
- 密钥只经环境变量（`QTCLOUD_META_*`、`QTCLOUD_OSS_*`）；`terraform.tfvars` 不入库。
- `api.quanttide.com/qtcloud-meta/*` 的路由登记表在范畴仓，改本仓代码不会让它出现在网关。

## 提交纪律

Conventional Commits，中文描述，scope 用端位名；CHANGELOG 随发版同步；子模块指针改动只 `git add` 自己那条路径。
