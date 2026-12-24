# Changelog

> 组件版本记录在各组件 CHANGELOG：`src/site/CHANGELOG.md`、`src/cli/CHANGELOG.md`、`src/lite/CHANGELOG.md`、`src/studio/CHANGELOG.md`、`src/provider/CHANGELOG.md`、`assets/skills/CHANGELOG.md`。

## [Unreleased]

### Added

- 用户技能 `assets/skills/qtcloud-meta` 刷新到 CLI `0.1.1-rc.1` 口径：补 `--version`、`golden validate --pending` 与 `--domain/--entity`、`golden list/get/index` / `mapping get` / `quarantine list/get` 只读回读、`ontology update` 本地完整校验与 `--dry-run`、`--examples-dir`；发布 `skills/v0.1.0-alpha.2`
- provider 与 cli 发布 `0.1.1` 正式版（领域隔离）：`provider/v0.1.1`、`cli/v0.1.1`；线上 `/version` = `0.1.1`、crates.io `qtcloud-meta-cli 0.1.1` 与 GitHub Release 资产齐
- site、lite、studio 发布 `0.1.1` 正式版：`site/v0.1.1`、`lite/v0.1.1`、`studio/v0.1.1`；站点与 lite 部署成功、线上 200；studio 构建产物未上线（只以 tag 记版本）
- 主仓正式 tag `v0.1.1` 与 GitHub Release
- 用户技能随 CLI 正式版晋级 `skills/v0.1.0-beta.1`（口径同 CLI `0.1.1`）

### 说明

- 五端位与主仓均已同号 `0.1.1`；studio 构建产物上线仍未做（站点桶与发版流水线待建，见 TODO）
- 文档补充：多端位同号标签需逐个或分次 push（一次 push 超过 3 个标签 GitHub Actions 不触发 workflow，记入 `CONTRIBUTING.md` 与 `docs/dev-guide/cli.md`）；`0.1.1-rc.1` 发布验证回读记录补入 `TODO.md` 与 provider / cli 端位 `ROADMAP.md`

## [0.1.0] - 2026-12-24

首个正式版。五个端位同批收口（`provider`、`cli`、`site`、`lite`、`studio` 均为 `0.1.0`），接口形状自此冻结。

### Added

- 元云自己的三份核心本体入库并自举：**范畴**（标准范畴体系，两套九宫格 18 格 + 未入格 2 个）、**本体**（声明实体、识别字段、冲突策略、锚点前缀、属性与约束）、**黄金记录**（锚点、所属实体、来源、更新时间）；20 条范畴作为首批黄金记录走通提交链路
- provider 按实体 slug 分片：本体 `ontology/{slug}.yaml`、黄金记录 `golden/{slug}/`、计数器 `counter/{slug}_seq.txt`、锚点前缀按本体自述（`^MDM-[A-Z]{1,2}-\d{6}$`）；本体子集扩 `slug`、`id_prefix`、`list` 类型与两类通用约束语法
- REST 面：读公开（`/ontology`、`/ontology/{slug}`、`/golden/{slug}`、`/golden/{slug}/index`、`/golden/{slug}/{mdm_id}`、`/mapping/{source_sys}/{source_id}`、`/quarantine*`、`/healthz`、`/version`、`/me`、`/categories*`）；写两条要身份云 Bearer（`POST /golden/{slug}`、`PUT /ontology/{slug}`）
- 命令行：`ontology validate/list/get/update`、`golden validate/create`、`whoami`、`paradigm`、`property`；凭据取共享凭据文件里身份云 origin + `/qtcloud-auth` 那节
- studio 只读工作台三页与站点「形式化智能」主题；工作台构建产物上线归 `0.1.1`
- 云资源清单 `manifests/terraform`（FC 函数 `qtcloud-meta-prod`、数据桶 `qtcloud-meta-provider`、站点桶 `qtcloud-meta-site`、工作台桶 `qtcloud-meta-lite` 与 CDN / DNS）与发布流水线 `deploy-site.yml`、`deploy-provider.yml`、`deploy-lite.yml`、`release-cli.yml`

### Removed

- 示例客户口径（`ontology/customer.yaml`、`credit_code`、`cust_type`、`MDM-C-` 与旧 `record`/`inbox` 资源名）：仓内、文档与桶里都不再出现

### Changed

- 网关登记改为按 slug 分片的新名（已发布 API 不支持改路径，六个旧名回收重建）
- `release-cli` 流水线与二进制产物解耦：macOS runner 允许失败，crates.io 发布只等质量门

### 说明

- 各端位细目见各自 CHANGELOG；阻塞缺陷口径与 0.1.1 边界见 [TODO](TODO.md)
