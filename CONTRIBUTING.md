# 贡献指南

qtcloud-meta 是量潮元云的应用仓，五个端位并列在 `src/` 下。提交前先对照本文件的三条数据纪律。

## 数据纪律（提交前逐条对照）

1. **必须用 OSS**：生产持久化只走 `internal/store` 的对象存储驱动（`QTCLOUD_META_STORE_DRIVER=oss`，`STORE_PATH` 是桶名 `qtcloud-meta-provider`）；`file` 只给本地与 CI。内容进桶，改内容 = 传对象，不发镜像版本。
2. **禁止 `tmp/`**：store 路径、seed 落盘、日志一律不进 `tmp/`——FC 容器只有 `/tmp` 可写，实例回收即清空，那里不是持久化。
3. **禁止依赖 profile 等其它仓当事实源**：事实只活在本仓与本仓的 OSS 桶；不写「事实源在 profile 仓」「改内容去别的仓改」这类约定。

## 端位与发布

| 端位 | 目录 | 标签 | 出口 |
|---|---|---|---|
| site | `src/site` | `site/v*` | `https://meta.cloud.quanttide.com` |
| lite | `src/lite` | `lite/v*` | `https://lite.meta.cloud.quanttide.com`（网页版只读展示） |
| studio | `src/studio` | `studio/v*` | Flutter Web 工作台 |
| cli | `src/cli` | `cli/v*` | 命令行 |
| provider | `src/provider` | `provider/v*` | `https://api.quanttide.com/qtcloud-meta` |

- 每个端位一份 CHANGELOG，版本小节与标签同号；发版前把 `[Unreleased]` 收口成 `## [<端位>/v<版本>] - <日期>`，顶部留空的 `[Unreleased]`。
- 发版是验收之后的独立一步：代码验收完 → 流水线在 main 上 → 再打标签。
- GitHub Actions 对一次 `git push` 超过 3 个标签不触发 workflow；同轮多端位标签（如五个 `v0.1.1-rc.1`）要逐个或分次 push，推完逐个看流水线是否起。
- provider 的 `internal/version/version.go`、CHANGELOG 小节、标签三处必须逐字一致（`deploy-provider.yml` 的 version-gate 会卡）。
- 配套技能（`assets/skills/`）按 `skills/v*` 打标签；版本小节记在 `assets/skills/CHANGELOG.md`，带 `skills/` 前缀、与标签同号；技能只覆盖命令行用户面，口径跟 CLI 当前版本走。

## 云资源与网关

- 云资源清单在 `manifests/terraform`，站点由工具仓 `quanttide-terraform-toolkit//modules/aliyun-static-site` 模块建；起站与改动都在本地 `terraform apply`，发版流水线只构建上传。
- 对外暴露一律走标准 API 网关 `https://api.quanttide.com/qtcloud-meta`；路由登记表的正本在范畴仓 `categories/quanttide-platform/scripts/api-gateway/deploy.sh`，本仓 CI 管不到。

## 密钥

密钥只经环境变量注入（`QTCLOUD_META_*`、`QTCLOUD_OSS_*`），不入库、不写进 `terraform.tfvars`（照 `terraform.tfvars.example` 填，该文件不提交）。

## 提交

Conventional Commits，中文描述，scope 用端位名（`feat(provider): …`、`docs(site): …`）。
