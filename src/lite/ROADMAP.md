# ROADMAP — qtcloud-meta lite

当前版本 `lite/v0.1.1`（领域隔离）：量潮元元的网页版只读展示站（Vite + React + TS），已切到网关接口——首页与标准范畴（两个九宫格 18 格 + Context、Archive）全部从 `GET /qtcloud-meta/categories` 取数，带加载态、错误态（可重试）与空数据态。`0.1.1-beta.1` 补一句域说明：范畴端点是元云元数据、不属任何域，读面路径不动。

版本取号规则：没有破坏性变更一律走 patch 号——在 `0.1.0` 预发布线上就是预发布号递增（`alpha.N` → `beta.N` → `rc.N`），不跳 minor；只有页面路由、数据结构与旧版不兼容时才升 minor。

## 本版：`lite/v0.1.1`（领域隔离，正式版）

- [x] 正式版发布：`package.json` / `package-lock.json` → `0.1.1`；CHANGELOG 新增 `lite/v0.1.1`（与 tag `lite/v0.1.1` 三处同号）
- [x] 发布验证：`lite/v0.1.1` 推 tag 后 `Deploy Lite` 成功、线上 `https://lite.meta.cloud.quanttide.com` 200
- [x] 文档状态标注同步到 `0.1.1`
- [x] 观察期无阻塞缺陷（用户拍板不等观察期，直接发正式版）

## 已完成（`lite/v0.1.1-rc.1`：领域隔离，rc 段）

- [x] 接口形状冻结：域路径、字段、错误码不新增变更；本版无代码改动（读面 `/categories*` 不变）
- [x] 版本与文档：`package.json` / `package-lock.json` → `0.1.1-rc.1`；CHANGELOG 新增 `lite/v0.1.1-rc.1`；文档状态标注同步

## 已完成（`lite/v0.1.1-beta.1`：领域隔离）

- [x] 读面仍走 `/categories` 与 `/categories/{name}`（元云元数据、不属任何域），路径不动；README 与 `docs/api-references/lite.md`、`docs/dev-guide/lite.md` 补一句域说明
- [x] 本版无代码改动；`package.json` 版本 `0.1.0` → `0.1.1-beta.1`，CHANGELOG 新增 `## [lite/v0.1.1-beta.1] - 2026-12-24`

## 上版：`lite/v0.1.0`（正式版）

- 正式版交付：网页版只读站接入标准 API 网关，读标准范畴（`GET /qtcloud-meta/categories`）；数据面的本体与黄金记录读面（`/ontology`、`/golden/{slug}`）已随接口冻结就绪，站点侧当前只消费范畴；加载 / 错误（可重试）/ 空数据三态齐。
- 接口形状冻结：黄金记录与本体路径按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/*`），核心本体为三份——范畴（`category`）、本体（`ontology`）、黄金记录（`golden`）；此后只接受缺陷修复与文档改动。
- 本应用不新增功能；现行 `/categories` 读面与页面不变，本版无代码改动；版本线与其余四个端位同号。
- [x] `npm run build`、`npm run lint`、`npm test` 三绿；CHANGELOG 新增 `lite/v0.1.0` 小节，`package.json` 同号。

## 已完成：`lite/v0.1.0-rc.1`（接口形状冻结，版本收口）

- 接口形状冻结：黄金记录与本体路径按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/*`），核心本体为三份——范畴（`category`）、本体（`ontology`）、黄金记录（`golden`）。
- 本应用不新增功能，只跟冻结后的接口对齐与缺陷修复；现行 `/categories` 读面与页面不变，本版无代码改动；版本线与其余四个端位同号。
- [x] `npm run build`、`npm run lint`、`npm test` 三绿；CHANGELOG 新增 `lite/v0.1.0-rc.1` 小节，`package.json` 同号。

## 已完成：`lite/v0.1.0-beta.1`（随整仓进入 beta）

- [x] 首屏副标题与 `<title>`/description 对齐形式化智能口径（不再写「系统的元认知工具」）。
- [x] 版本线由 alpha 提到 `0.1.0-beta.1`。

## 已完成：`lite/v0.1.0-alpha.2`（切到网关接口 + 改建网页版）

- [x] 工程从 Taro 微信小程序重建为 Vite + React + TypeScript 网页站，骨架与工具链照同仓 `src/site`；补齐 `dev` / `build` / `lint` / `test` / `preview` 脚本与 vitest + RTL 测试。
- [x] 新增接口入口 `src/categories.ts`（请求基址 `https://api.quanttide.com/qtcloud-meta`），页面只经它取数；基址走构建期注入 `QTCLOUD_META_PROVIDER_URL`（不带 `VITE_` 前缀），本地缺省回落到线上网关。形态与字段照 [接口参考](../../docs/api-references/lite.md)。
- [x] 加载态、错误态（含 404/500）与空数据态分开呈现，错误时可重试；404 只有带 `error.code = "not_found"` 才算「暂无数据」。
- [x] 删除内置 `src/data/category.ts` 与整个 Taro 工程；页面不硬编码 18 格的名称与中文名。
- [x] 发布链路：`lite/*` tag → `.github/workflows/deploy-lite.yml`，域名 `https://lite.meta.cloud.quanttide.com`。

## 本线剩余（lite/v0.1.1 其余项）

- 版本线：`0.1.1-alpha.1` → `0.1.1-beta.1` → `0.1.1-rc.1` → `0.1.1`（已发正式版）
- 本线其余项：
  - 若主数据读面（黄金记录、映射、索引）与只读工作台定稿，评估「实例只读查询」页是否入站；不在页面里做写操作。
  - 按需接 `GET /categories/{name}` 做单格详情或校验；当前展示页一次取整份，不逐格请求。

## 不做的事

- 不做微信小程序：lite 只以网页站形态发布，不维护小程序端。
- 不写任何东西：不投递 `inbox/`、不改本体、不做登录与个人中心。
- 不接 provider 的写面与身份接口（`/me` 不需要）。
- 不把 provider 直连地址（`fcapp.run`）写进页面，一律走标准 API 网关。
- 不本地判数据对错：直接渲染服务端给的 `name` / `label` / `role`，不在页面里校验格数或补格。

## 验收判据

- `npm run build`、`npm run lint`、`npm test` 三绿；浏览器里两个页面能开；断网或接口 5xx 时有明确错误态与重试。
- 请求只出现网关基址一处；页面代码里没有硬编码的 `fcapp.run`，也没有硬编码的 18 格范畴名。
- CHANGELOG 新增 `## [<版本>]` 小节，`package.json` 版本同号，tag `lite/v*`。
