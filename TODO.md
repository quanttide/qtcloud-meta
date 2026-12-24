# TODO — 0.1.0 线的预发布晋级

最近一个 patch 是 `0.1.0`。这条线的版本序列按四段走：`0.1.0-alpha.N` → `0.1.0-beta.1` → `0.1.0-rc.1` → `0.1.0` 正式版。每段的判据达到了才升下一段；同段内没有破坏性变更一律走 patch（`alpha.N` 递增），不跳号、不升 minor。各端位的下一版内容见 `src/<端位>/ROADMAP.md`。

## alpha 段（进行中）

主线以主数据加配套本体为中心，各端位把 alpha 收齐：

- [x] provider：`0.1.0-alpha.2` —— 骨架、身份回查、标准范畴读面（`/categories`、`/categories/{name}`）；`alpha.3` 补 CORS 跨域读
- [x] provider：主数据 + 配套本体 MVP 已实现（`provider/v0.1.0-beta.1`）——本体解析校验、`process` / `rebuild-index` 子命令、store 多对象读写，规格第 11 节验收逐条复核
- [x] lite：重建为网页版只读站并接网关接口（`lite/v0.1.0-alpha.2`，已上线 `lite.meta.cloud.quanttide.com`，内置数据已删）
- [x] site：主题改为形式化智能并重发（`site/v0.1.0-alpha.3`）
- [x] cli：本体校验命令 `ontology validate` + 标准表同步（`cli/v0.1.0-beta.1`）
- [x] studio：只读工作台开工——概览 / 实例 / 本体 三页 Flutter Web（`studio/v0.1.0-beta.1`）

**升 beta 的判据**：各端位 ROADMAP 的下一版已交付；文档里不再有「草案」标注的接口被前端或用户指南当作现值引用；provider 主线接口在线上经 `https://api.quanttide.com/qtcloud-meta` 实测通、网关登记表与实现同批。

## beta 段

- [x] 端到端链跑通：本地 file 驱动真跑一遍（投递 → process → 黄金记录/映射/索引/counter → 违规进隔离区 → 重投幂等 → rebuild-index）
- [x] lite 线上真浏览器验过：范畴来自接口，加载/错误/重试三态齐
- [x] studio 三页只读零写操作，`flutter build web` 通过；**构建产物未上线**（未建站点桶与流水线，留待 beta 后定）
- [x] 网关登记、证书与续期重绑、CI 前置写进 `manifests/terraform/README.md` 与各端位 README

**升 rc 的判据**：beta 段四项完成；接口形状冻结（此后只允许缺陷修复与文档改动）。

## rc 段

- [x] 只改缺陷与文档；接口路径、字段、错误码全部冻结（`provider/v0.1.0-rc.1`、`cli/v0.1.0-rc.1` 起宣布冻结）
- [x] 各端位 CHANGELOG 收口到 `0.1.0-rc.1`，版本号与 tag 三处同号（provider / cli / site / lite / studio）
- [x] 平台仓应用表的版本列同步（`cli/v0.1.0-rc.1`）
- [x] 观察期无阻塞缺陷（用户拍板不等观察期，直接发正式版）

**阻塞缺陷的口径（这四条任一即阻塞，出现就修，修完重新起算）**：

1. 端位线上不可用——站点或 lite 打不开、网关或函数 5xx。
2. `/version` 与 tag 不同号，或 crates.io 上的版本与本仓 tag 不一致。
3. 写口鉴权漏——无令牌或无身份云令牌也能写入；或写成功（201/200）但读回对不上（黄金记录、映射、倒排索引任一缺）。
4. 文档把「没做」写成「已做」——写在 0.1.0 范围里的能力有「草案 / 未实现」字样。

非阻塞（文案、样式、内部命名、注释）不进 0.1.0——它们随 `0.1.1` 线一并处理（`0.1.1` 线承载领域隔离，见下）。

**观察期**：从 `0.1.0-rc.1` 上线起满七天，且期间四条阻塞缺陷为零、并真跑一遍自举（`ontology update` 写一份本体 → `golden create` 提交记录 → 读口回读对得上）。两条都满足即可置 `0.1.0`，不再无限观察。

**studio 的去向（已定）**：0.1.0 只随版本号对齐、**不**包含构建产物上线——上线要建站点桶与发版流水线，属新交付不属缺陷修复，rc 段不许。studio 上线并入 `0.1.1` 线（该线同时承载领域隔离）。

**升正式版的判据**：上述观察期满足，文档无「草案 / 未实现」字样挂在 0.1.0 范围的能力上。

## 正式版 `0.1.0`

- [x] 各端位正式 tag：`provider/v0.1.0`、`site/v0.1.0`、`cli/v0.1.0`、`lite/v0.1.0`、`studio/v0.1.0` 与主仓 `v0.1.0`（studio 只打 tag，上线归 `0.1.1`）
- [x] 线上回读三处：`/version` 为 `0.1.0` 与 tag 同号、站点与 lite 均 200、网关端点通；crates.io `qtcloud-meta-cli 0.1.0`
- [x] 平台仓应用表（`cli/v0.1.0`）与根 CHANGELOG（`[Unreleased]` 记一条）收口


## 0.1.1 线的预发布晋级（领域隔离）

下一版是 `0.1.1`：给元云加**领域（domain）隔离**，让同一套事实准入层承接多朵云而不撞名。0.1.0 线已收口，这条线按同样的四段走：`0.1.1-alpha.N` → `0.1.1-beta.1` → `0.1.1-rc.1` → `0.1.1` 正式版。

### 要解决的问题

slug 现在全域唯一：支付云建了 `order` 本体，课堂云、众包云再建「订单」就得改路径，连本体、黄金记录、映射一起迁。加一层域，`slug` 只在域内唯一。

### 形状（已定）

- 本体文件顶层新增 `domain`（`[a-z][a-z0-9-]*`，必填）——`domain` 与 `slug` 一起唯一定位一份本体。
- 对象键加域段：`{domain}/ontology/{slug}.yaml`、`{domain}/golden/{slug}/…`、`{domain}/mapping/{source_sys}/{source_id}.json`、`{domain}/counter/{slug}_seq.txt`、`{domain}/quarantine/…`。
- REST 路径加域段：`/domains/{domain}/ontology`（列举）、`/domains/{domain}/ontology/{slug}`（读、`PUT` 写）、`/domains/{domain}/golden/{slug}`（列举、`POST` 提交）、`/domains/{domain}/golden/{slug}/{mdm_id}`、`/domains/{domain}/golden/{slug}/index`、`/domains/{domain}/mapping/{source_sys}/{source_id}`、`/domains/{domain}/quarantine`、`/domains/{domain}/quarantine/{name}`；另加 `GET /domains` 列已存在的域。元云自己的 `/healthz`、`/version`、`/me`、`/categories*` 不动——它们是元云的元数据，不属任何域。
- 两个域先行：`meta`（元云自己的范畴、本体、黄金记录）与 `pay`（支付云的九份本体）。
- **硬切不保兼容**（0.x 允许破坏性）：旧路径不并存；迁移由 provider 的 `migrate-domain` 子命令一次做完，CHANGELOG 写清迁移步骤。
- 不新增数据库、不引入第二套存储、不加租户鉴权：域只是键与路径上的一层；谁能写仍由身份云判。

### alpha 段（provider 与 cli 先行）

- [x] provider `0.1.1-alpha.1`：本体子集收 `domain`（必填、格式校验）；对象键与路由加域段；`GET /domains`；`migrate-domain` 子命令（按本体 `domain` 把根下旧对象搬进 `{domain}/`，重建各域索引与计数器）；测试与文档同步
- [x] cli `0.1.1-alpha.1`：`ontology validate` 校 `domain`；`ontology list` / `ontology get` / `ontology update` 与 `golden create` 加 `--domain`（写命令必填，读命令可省）；`ontology update` 以文件内 `domain` + `slug` 定目标；测试与文档同步

**升 beta 的判据**：provider 与 cli 的域形状落地、测试全绿；桶里 `meta` 与 `pay` 两域迁移完成且读回与迁移前一致；网关新路由登记生效。

### beta 段

- [x] site：介绍页与文档说明域隔离与两域现状（不改页面结构）（`site/v0.1.1-beta.1`）
- [x] lite：读面仍走 `/categories*`（元云元数据、域外），路径不动；文档补一句域说明（`lite/v0.1.1-beta.1`）
- [ ] studio：三页加域选择（默认 `meta`，可选 `pay`），读面路径改 `/domains/{domain}/…`；构建产物上线并入本线（建站点桶与发版流水线）
  - [x] 域选择、读面路径按域段与样件分域已落（`studio/v0.1.1-beta.1`）
  - [ ] 构建产物上线（站点桶与发版流水线）待做
- [x] 文档全线同步：规格的对象布局与路径、api-references 路径表、dev-guide、user-guide、两份 README、支付云规格仓本体索引里的路径示例
- [x] 数据：`meta` 域三份本体 + 20 条范畴记录；`pay` 域九份本体 + 38 条术语 + 3 条商品记录，全部读回核对（已迁移：`migrate-domain` 搬完 meta 45 个对象与 pay 95 个对象，网关新路由已登记生效）
- [x] provider 与 cli 随段晋级 `0.1.1-beta.1`，并在 beta 段补齐用户技能反推的缺陷（五端位版本号同号；详下「已知缺陷」）
- [x] beta 验证一轮：`provider/v0.1.1-beta.1` 部署、`cli/v0.1.1-beta.1` 发 crates.io 与 GitHub Release；线上 `/version` 同号、两域读口与 CLI 只读命令（含 `limit`）回读通过、待判校验用服务端本体通过、crates.io `0.1.1-beta.1` 实际安装可用；期间发现并修两处：网关丢 `limit` query（`categories/quanttide-platform` eae78d1，已重新部署并回读）与 `release-cli` macOS runner 取消致资产上传跳过（改为 linux/windows 两平台矩阵 + 上传 `if: always() && check 成功`，本轮 linux/windows 资产已手动补传）

**升 rc 的判据**：两域与三中心口径一致；五端位与主仓版本同号；仓内与文档无旧路径残留。

### rc 段

- [x] 只改缺陷与文档；域路径、字段、错误码冻结（`provider/v0.1.1-rc.1`、`cli/v0.1.1-rc.1` 起宣布冻结）
- [x] 各端位 CHANGELOG 收口到 `0.1.1-rc.1`，版本号与 tag 三处同号（provider / cli / site / lite / studio）
- [x] rc.1 发布验证：五个端位 tag 逐个 push 后流水线起；provider `/version` = `0.1.1-rc.1`、`/domains` 两域与网关 `golden?limit=2` 回读通过、`Deploy Site` / `Deploy Lite` 成功；`release-cli` 绿、crates.io `0.1.1-rc.1` 200、GitHub Release `cli/v0.1.1-rc.1`（prerelease）含 linux/windows 资产
- [x] 观察期无阻塞缺陷（用户拍板不等观察期，各端位直接发正式版；口径同 0.1.0 rc 段：线上不可用、版本不同号、写口鉴权漏或写成功读不回、文档把没做写成已做）
- [x] 用户技能反推的缺陷已录两端位 ROADMAP（`src/provider/ROADMAP.md`、`src/cli/ROADMAP.md`「已知缺陷」）并分流；rc 段可修项已在 `0.1.1-beta.1` 补齐：
  - [x] rc 段可修（不改服务端路径/字段/错误码、不破既有命令语义）：cli `--version`；`golden validate --pending` 待判模式与外壳/属性/约束校验；`golden validate --domain/--entity` 只读取本体与缺省本体提示；补齐 cli 只读命令（`golden list/get/index`、`mapping get`、`quarantine list/get`，解决写成功读不回与隔离不可见）；`--examples-dir` 显式表目录；provider/cli 共享 `fixtures/conformance/` 一致性夹具（拓出并修掉 `list` 属性带 `values`/`pattern` 的判据缺口）
  - [x] 边界已定：`ontology update` 提交前本地完整校验与 `--dry-run` 已落（服务端仍同口径再验）；`golden create` 保持默认不自动本地校验（服务端验收不变），提交前预检由 `golden validate --pending --domain/--entity` 提供
  - [ ] 排下一版（改字段/路由/模型，rc 段不做）：本体版本历史/回滚/ETag、本体变更后旧数据重算与影响预览、类型系统（number/boolean/date/对象/typed list）、约束语言扩展、复合识别与冲突策略、`source_sys`/`source_id` 字符集放宽、错误逐条明细、服务端 dry-run/validate-only、批量事务、隔离重放/处置、关系解析、黄金记录列表分页

### 正式版 `0.1.1`

- [x] provider 与 cli 正式 tag `provider/v0.1.1`、`cli/v0.1.1`；线上回读（provider `/version` = `0.1.1`、`/domains` 与两域读口通；crates.io `qtcloud-meta-cli 0.1.1` 与 GitHub Release 资产齐）
- [x] site / lite / studio 正式 tag `site/v0.1.1`、`lite/v0.1.1`、`studio/v0.1.1` 与主仓 `v0.1.1`；线上回读（`https://meta.cloud.quanttide.com` 与 `https://lite.meta.cloud.quanttide.com` 200；studio 构建产物未上线、仅 tag 记版本）
- [x] 平台仓应用表（`cli/v0.1.1`）与根 CHANGELOG 收口
