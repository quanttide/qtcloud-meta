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
- [ ] 观察期无阻塞缺陷

**升正式版的判据**：rc 观察期内没有阻塞缺陷，文档无「草案 / 未实现」字样挂在 0.1.0 范围的能力上。

## 正式版 `0.1.0`

- [ ] 四个端位各打正式 tag：`provider/v0.1.0`、`site/v0.1.0`、`cli/v0.1.0`、`studio/v0.1.0`（lite 视上架进度）
- [ ] 线上回读三处：`/version` 与 tag 同号、站点 200、网关端点通
- [ ] 平台仓应用表与根 CHANGELOG 收口
