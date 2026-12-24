# ROADMAP — qtcloud-meta site

当前版本 `site/v0.1.1`（领域隔离，已上线 `https://meta.cloud.quanttide.com`）：介绍页骨架、首屏、痛点、能力卡、三层结构、现状与安装用法块。`0.1.0` 正式版的主题是形式化智能，定位为事实准入层；`0.1.1-beta.1` 把现状块改到两域现状（`meta` 元云自己 / `pay` 支付云），能力卡补「域」一格（域是对象键与接口路径首段，`slug` 只在域内唯一），页面结构不变。

版本取号规则：没有破坏性变更一律走 patch 号——在 `0.1.0` 预发布线上就是预发布号递增（`alpha.N` → `beta.N` → `rc.N`），不跳 minor、不为了「有新功能」升版；只有站点语义与既有 URL/结构不兼容时才升 minor。

## 本版：`site/v0.1.1`（领域隔离，正式版）

- [x] 正式版发布：`package.json` / `package-lock.json` → `0.1.1`；CHANGELOG 新增 `site/v0.1.1`（与 tag `site/v0.1.1` 三处同号）
- [x] 发布验证：`site/v0.1.1` 推 tag 后 `Deploy Site` 成功、线上 `https://meta.cloud.quanttide.com` 200
- [x] 文档状态标注同步到 `0.1.1`
- [x] 观察期无阻塞缺陷（用户拍板不等观察期，直接发正式版）

## 已完成（`site/v0.1.1-rc.1`：领域隔离，rc 段）

- [x] 接口形状冻结：域路径、字段、错误码不新增变更；本站无页面改动（线上构建与 beta.1 一致）
- [x] 版本与文档：`package.json` / `package-lock.json` → `0.1.1-rc.1`；CHANGELOG 新增 `site/v0.1.1-rc.1`；文档状态标注同步

## 已完成（`site/v0.1.1-beta.1`：领域隔离）

- [x] 现状块改为两域现状（`meta` / `pay`），能力卡补「域」一格；页面结构不变
- [x] `npm run build`、`npm run lint`、`npm test` 三绿（测试 7 条）；`package.json` 版本 `0.1.0` → `0.1.1-beta.1`，CHANGELOG 新增 `## [site/v0.1.1-beta.1] - 2026-12-24`

## 上版：`site/v0.1.0`（正式版）

- 正式版交付：介绍站主主题为形式化智能，定位为事实准入层（投递成功≠事实成立，进隔离区就是没过关）；现状与端位块按实况列出。
- 接口形状冻结：黄金记录与本体路径按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/*`），核心本体为三份——范畴（`category`）、本体（`ontology`）、黄金记录（`golden`）；此后只接受缺陷修复与文档改动。
- 本版无页面改动，线上构建与 `0.1.0-rc.1` 一致；版本线与其余四个端位同号。
- [x] `npm run build`、`npm run lint`、`npm test` 三绿；CHANGELOG 新增 `site/v0.1.0` 小节，`package.json` 同号。

## 已完成：`site/v0.1.0-rc.1`（接口形状冻结，版本收口）

- 接口形状冻结：黄金记录与本体路径按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/*`），核心本体为三份——范畴（`category`）、本体（`ontology`）、黄金记录（`golden`）。
- 站点不新增功能，只跟冻结后的接口与文档口径对齐；本版无页面改动，线上构建与 `beta.1` 一致；版本线与其余四个端位同号。
- [x] `npm run build`、`npm run lint`、`npm test` 三绿；CHANGELOG 新增 `site/v0.1.0-rc.1` 小节，`package.json` 同号。

## 已完成：`site/v0.1.0-beta.1`（随整仓进入 beta）

- [x] 版本线由 alpha 提到 `0.1.0-beta.1`；本版无页面改动，线上构建与 `0.1.0-alpha.3` 一致。

## 已完成：`site/v0.1.0-alpha.3`（主题改为形式化智能）

- [x] 首屏、痛点、能力卡、三层、现状与端位表整份重写为形式化智能口径；现状块按实况重列（已上线 / 草案未实现分开标）；`<title>` 与 description 同步。

## 本线剩余（site/v0.1.1 其余项）

- 版本线：`0.1.1-alpha.1` → `0.1.1-beta.1` → `0.1.1-rc.1` → `0.1.1`（已发正式版）
- 本线其余项：
  - 接入 provider 的真实读面（若届时 `/categories` 或主数据读面需要展示）：仍只做静态构建期注入，不在页面运行时请求接口。
  - 未定：是否加文档入口页，等文档站（docs）上线后定。
  - 发版前 `npm run build && npm run lint && npm test` 三绿。

## 不做的事

- 不把具体方案与规格搬进介绍页（留在仓库文档里）。
- 不在站点里放登录、表单或任何写入口。
- 不改域名、不加二级域名（主站裸域 `meta.cloud.quanttide.com` 就是唯一出口）。
- 不新增 CSS 框架与跟踪脚本。

## 验收判据

- `npm run build`、`npm run lint`、`npm test` 三绿；`dist` 产物与线上文件名一致。
- 线上 `https://meta.cloud.quanttide.com/` 200、`<title>` 是现行定位、HTTP 301 到 HTTPS、未知路径回首页。
- CHANGELOG 新增 `## [<版本>]` 小节，`package.json` 版本与之同号，tag 打在发版提交上（`site/v*`）。
