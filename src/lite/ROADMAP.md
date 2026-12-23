# ROADMAP — qtcloud-meta lite

当前版本 `lite/v0.1.0-alpha.1`：微信小程序（Taro 4 + React + TS），只读展示——首页与标准范畴（两个九宫格 18 格 + Context、Archive）。数据仍是内置文件 `src/lite/src/data/category.ts`，不请求任何接口。

版本取号规则：没有破坏性变更一律走 patch 号——在 `0.1.0` 预发布线上就是 `alpha.N` 递增，不跳 minor；只有页面路由、数据结构与旧版不兼容时才升 minor。

## 下一版：`lite/v0.1.0-alpha.2`（切到网关接口）

标准范畴已上云（桶 `qtcloud-meta-provider` 的 `categories.json`），provider 已开 `GET /categories` 与 `GET /categories/{name}`（`provider/v0.1.0-alpha.2` 起）。本版把页面从内置数据切到接口，形态与字段照 [接口参考](../../docs/api-references/lite.md)。

- 新增一层接口入口（请求基址 `https://api.quanttide.com/qtcloud-meta`），两层页面只经它取数，不在页面里散写 URL。
- 加载态、错误态与 404 分开呈现；请求失败可回落内置数据并在页面明示「离线内置数据」，或直接报错——二选一在本版定，别两处各写一套。
- 切完把内置 `category.ts` 删掉或降为离线占位（不可两处都当正本）。
- 前置（需要人工）：微信公众平台配 request 合法域名 `api.quanttide.com`；`project.config.json` 的 appid 仍是占位 `touristappid`，真机验收要用真实 AppID 上传体验版。

## 之后：`lite/v0.1.0-alpha.3`

- 若主数据读面（黄金记录、映射、索引）与只读工作台定稿，评估「实例只读查询」页是否入小程序；不在小程序里做写操作。
- 上架：选定服务类目、填《用户隐私保护指引》、提交审核；CI 配置三项 miniprogram-ci 密钥后走 `lite/v*` 自动上传体验版。

## 不做的事

- 不写任何东西：不投递 `inbox/`、不改本体、不做登录与个人中心。
- 不接 provider 的写面与身份接口（`/me` 不需要）。
- 不把 provider 直连地址（`fcapp.run`）写进小程序，一律走标准 API 网关。
- 不为通过审核而临时删功能。

## 验收判据

- `npm run build:weapp` 通过；开发者工具里两个页面能开；切到接口后断网时有明确错误态（或明示的离线数据）。
- 请求只出现网关基址一处；页面代码里没有硬编码的 `fcapp.run`。
- CHANGELOG 新增 `## [<版本>]` 小节，`package.json` 版本同号，tag `lite/v*`。
