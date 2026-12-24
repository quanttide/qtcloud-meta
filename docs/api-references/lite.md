lite 接口参考（只消费的只读接口）

项 内容
端位 lite（包名 `qtcloud-meta-lite`，网页版只读站）
接口类型 只消费；本身不提供任何服务端接口
消费对象 provider 只读端点，经标准 API 网关 `https://api.quanttide.com/qtcloud-meta`
现状 lite 从 `GET /qtcloud-meta/categories` 取整份标准范畴渲染；不读内置数据、不调用写接口；当前版本 `lite/v0.1.1-beta.1`
事实源 接口形状取自 `src/provider/internal/api/{categories,cors,response}.go` 与 [src/provider/README.md](../../src/provider/README.md)；样本内容取自 [src/provider/testdata/categories.json](../../src/provider/testdata/categories.json)；消费侧代码在 `src/lite/src/{models.ts,categories.ts}`
对应开发指南 [dev-guide/lite.md](../dev-guide/lite.md)

本文按同目录 `cli.md`、`provider.md` 的形状写：定位、接口总览、基础约定、字段表、状态码与错误态、构建期基址、示例与边界。

—

1. 定位与范围

· lite 只消费，不提供任何服务端接口：没有 `/lite/*` 路由，也不为它新增服务端端点。
· 消费面是只读 GET：`GET /qtcloud-meta/categories`（整份标准范畴，必需）；另有可选自检端点 `GET /qtcloud-meta/version`、`GET /qtcloud-meta/healthz`；provider 还提供 `GET /qtcloud-meta/categories/{name}`（单条范畴），现行展示页不调用。
· 免鉴权：范畴端点公开，不要求也不读取 `Authorization`；lite 不做登录。
· 域：`/categories` 与 `/categories/{name}` 是元云自己的元数据，不属任何域（`0.1.1` 起读取路径不变）；若后续要读某域黄金记录或本体，路径按 `/domains/{domain}/…` 走。
· 数据正本：provider 存储桶 `qtcloud-meta-provider` 的对象 `categories.json`；provider 启动时把该对象加载一次并缓存，请求时不再回源对象存储；对象尚未上传时进程照常启动，`/categories` 与 `/categories/{name}` 回 404 `not_found`。样本与口径参照 [categories.json](../../src/provider/testdata/categories.json)。
· lite 不直连 OSS（无 OSS 凭证），也不直连 FC，只通过网关请求 provider。

—

2. 消费的接口与基础约定

2.1 Base URL

```text
https://api.quanttide.com/qtcloud-meta
```

完整地址 = base 拼路径，无 `/api/v1` 前缀；`/categories` 为小写固定，`{name}` 大小写不敏感。

2.2 接口总览

| 方法 | 路径（相对 base） | 用途 | 状态码 | lite 是否必需 |
|:--|:--|:--|:--|:--|
| GET | `/categories` | 整份范畴：两格 18 格 + 不占格 | 200 / 404 | 是（展示页只调它） |
| GET | `/categories/{name}` | 单个范畴：格内或不占格 | 200 / 404 | 否（现行展示页不逐格请求） |
| GET | `/version` | 线上 provider 版本号 `{"version":"…"}` | 200 | 可选（自检 / 排障） |
| GET | `/healthz` | 存活检查，200 纯文本 `ok\n` | 200 | 可选（自检 / 排障） |

· provider 另有 `GET /me`（需 `Authorization`，回查身份云），不属于 lite 消费面，lite 不调用。
· 两个范畴端点都是公开只读，不接受写方法；lite 也不调 provider 任何写面。

2.3 请求与鉴权

· 方法一律 `GET`，无请求体；`/categories` 无路径参数、无查询参数、无必填请求头；单格接口用路径参数 `{name}`。
· 免鉴权：不带 `Authorization` 也能取；lite 的 `fetchCategories` 只传 `{ signal }`，不带 `credentials`。
· 传输一律 HTTPS：网关基址是 `https://api.quanttide.com`。
· 跨域：lite（`https://lite.meta.cloud.quanttide.com`）与网关不同源，provider 用 `WithCORS` 中间件包住全部路由，响应头为 `Access-Control-Allow-Origin: *`、`Access-Control-Allow-Methods: GET, HEAD, OPTIONS`、`Access-Control-Allow-Headers: Content-Type, Authorization`；预检 `OPTIONS` 直接回 204（无响应体），不放行凭据。
· 响应体 `Content-Type: application/json; charset=utf-8`；字段名大小写敏感：`rowDim`、`colDim`、`updatedAt`、`gridTitle`。
· `source`、`updatedAt` 是不透明字符串，客户端透传 / 展示即可，不按时间戳解析（样本 `updatedAt` 为 `2026-12-24`）。
· `/healthz` 成功体是纯文本 `ok\n`，不是 JSON；`/version` 是 JSON。两者解析方式不同。

—

3. GET /categories

3.1 请求

```http
GET /qtcloud-meta/categories HTTP/1.1
Host: api.quanttide.com
```

3.2 200 响应形状

整份标准范畴：两个九宫格 + 不占格资产；响应体即 `categories.json` 对象内容原样，不添不改字段。

```json
{
  "source": "string",
  "updatedAt": "string",
  "grids": [ /* 2 个九宫格 */ ],
  "ungridded": [ /* 2 个不占格资产 */ ]
}
```

3.3 字段表

| 字段 | 类型 | 说明 |
|:--|:--|:--|
| `source` | string | 数据口径来源说明（样本为「元工程案例集《量潮标准范畴》（docs/gallery/metaphysics/category/index.md）」） |
| `updatedAt` | string | 数据更新标记（样本为 `2026-12-24`），不解析格式，按字符串透传或展示 |
| `grids` | array | 九宫格数组；现行两个：`statement`（陈述型记忆）在前、`procedural`（程序型记忆）在后 |
| `grids[].name` | string | 格的英文机器名：`statement` / `procedural`；也是 `/categories/{name}` 的路径参数 |
| `grids[].title` | string | 格的中文标题：陈述型记忆 / 程序型记忆 |
| `grids[].rowDim` | string | 行维度名：时间 / 约束力 |
| `grids[].colDim` | string | 列维度名：类型 / 消费对象 |
| `grids[].rows` | string[] | 行标签，现行 3 项：过去 / 现在 / 未来；宪法 / 法律 / 法理 |
| `grids[].cols` | string[] | 列标签，现行 3 项：事件类 / 语义类 / 自我类；规则 / 建模 / 应用 |
| `grids[].cells` | Cell[][] | 二维数组，外层与 `rows` 同序，每行内层与 `cols` 同序；`cells[r][c]` 是第 r 行第 c 列的范畴 |
| `cells[][].name` | string | 范畴英文名，进报告与文件名（如 `Report`） |
| `cells[][].label` | string | 范畴中文名（如 `报告`） |
| `ungridded` | array | 不占格资产数组；现行两项：`Context`（上下文）、`Archive`（归档） |
| `ungridded[].cell` | object | 与 `cells[][]` 同形的 `{ name, label }` |
| `ungridded[].cell.name` | string | 范畴英文名（`Context` / `Archive`） |
| `ungridded[].cell.label` | string | 范畴中文名（`上下文` / `归档`） |
| `ungridded[].role` | string | 该不占格资产在体系里的角色说明 |

· 现行 18 格 = 2 格 × 3 行 × 3 列；客户端按 `rows` / `cols` 长度渲染，不写死 3×3。
· 渲染一一对应：`grids[].title` 作标题、`rowDim × colDim` 作副标题、`cols` 作列头、`rows` 作行头、`cells[r][c]` 落格、`cell.name` / `cell.label` 作格内两行；`ungridded[].cell` 作名字、`role` 作说明。
· 单次请求返回整份，无分页字段、无搜索参数。

3.4 错误

无数据或桶里未上传 `categories.json` 时回 404 `not_found`（见第 5 节）。

—

4. 其他端点（现行展示页不调用）

4.1 GET /categories/{name}

| 参数 | 位置 | 必填 | 说明 |
|:--|:--|:--|:--|
| `name` | 路径 | 是 | 范畴英文名（`Report`、`Context` 等）；大小写不敏感（`strings.EqualFold`） |

格内范畴 200 响应形状：

| 字段 | 类型 | 说明 |
|:--|:--|:--|
| `name` | string | 范畴英文名 |
| `label` | string | 范畴中文名 |
| `grid` | string | 所在格的 `name`（`statement` / `procedural`） |
| `gridTitle` | string | 所在格中文标题 |
| `row` | string | 所在行标签（如 `过去`） |
| `col` | string | 所在列标签（如 `事件类`） |

不占格范畴 200 响应形状：

| 字段 | 类型 | 说明 |
|:--|:--|:--|
| `name` | string | 范畴英文名 |
| `label` | string | 范畴中文名 |
| `ungridded` | boolean | 固定 `true`，标示这是不占格资产 |
| `role` | string | 角色说明 |

· 判别形状：有 `ungridded: true` 即不占格形状（带 `role`，无 `grid` / `gridTitle` / `row` / `col`）；否则是格内形状。
· 查不到（name 不在两格与两个不占格资产里）回 404 `not_found`，message 为「范畴不存在：{name}」。
· lite 现行展示页一次取整份 `/categories`，不逐格请求，此端点不在消费面里。

4.2 可选端点

| 端点 | 200 响应体 | 用途 |
|:--|:--|:--|
| `GET /version` | `{"version":"<版本号>"}` | 读线上 provider 版本号，排障时核对部署版本 |
| `GET /healthz` | 纯文本 `ok\n` | 存活检查，确认网关到 provider 链路通 |

两者都免鉴权；lite 页面不展示这两个端点，只在联调 / 排障时用（如判断 404 是网关路由问题还是数据未上传）。

—

5. 状态码与错误态

5.1 provider 的统一错误形状

```json
{ "error": { "code": "not_found", "message": "…" } }
```

5.2 状态码表

| HTTP | 来源 | 场景 | 响应体 | lite 应对 |
|:--|:--|:--|:--|:--|
| 200 | provider | 取到数据 | 正常 JSON | 校验结构后渲染；`grids` 与 `ungridded` 都为空时落空数据态 |
| 404 | provider | 整份数据未上传 / 单格 name 查不到 | `{"error":{"code":"not_found","message":…}}` | 整份：显示「数据面上还没有标准范畴。」占位，不算故障、不出重试；单格：当未命中 |
| 404 | 网关层 | 路由未登记或路径拼错 | 不是 provider 的 `not_found` 形状（网关头 `I404NF` 表示没建映射；`404 page not found` 表示到了服务但路由表里没有） | 按故障处理：错误态 + 「重试」，文案点明网关路由或路径有误 |
| 其他非 200 / 5xx | 网关 / provider / 网络 | 服务异常、断网、跨域被拒 | — | 错误态 + 「重试」 |

5.3 lite 客户端怎么分（`src/categories.ts`）

· 只有解析到 `body.error.code === "not_found"` 的 404 才归 `CategoriesNotFoundError` → 页面 `empty` 态，文案「数据面上还没有标准范畴。」；其余 404 归 `CategoriesError`，文案「取标准范畴失败：接口返回 404（网关路由或路径有误）」。
· `!res.ok` 的其他状态 → 「取标准范畴失败：接口返回 {status}」（如 500）。
· `fetch` 抛错（网络 / 跨域）→ 「取标准范畴失败：{消息}」；响应体不能解析为 JSON → 「取标准范畴失败：接口没回 JSON」；结构不符合 `CategoriesResponse` → 「取标准范畴失败：响应不符合标准范畴结构」。
· `error` 态统一渲染为 `<section role="alert">` 文案 + 「重试」按钮；`empty` 态是 `<p role="status">`，无 `alert`、无重试按钮。
· 区分口径：provider 的 404 必带 JSON 形状的 `not_found`，语义是「数据还没有或这个范畴不存在」；网关层 404 发生在请求路径不在网关路由里——路由登记表正本在范畴仓（`categories/quanttide-platform/scripts/api-gateway/deploy.sh`），改本仓代码不会让路由出现在网关；拿不到 `not_found` 形状时先查路径拼写与网关是否已登记路由。

—

6. 构建期基址变量与默认值

· 变量名 `QTCLOUD_META_PROVIDER_URL`，不带 `VITE_` 前缀（仓库约定）；`src/lite/src/vite-env.d.ts` 声明 `ImportMetaEnv.QTCLOUD_META_PROVIDER_URL`。
· `src/lite/vite.config.ts` 的 `injectEnv()` 插件在构建期读 `process.env.QTCLOUD_META_PROVIDER_URL?.trim()`，未设则回落 `DEFAULT_PROVIDER_URL = 'https://api.quanttide.com/qtcloud-meta'`，用 `define` 写入 `import.meta.env.QTCLOUD_META_PROVIDER_URL`。
· 消费侧 `src/lite/src/categories.ts` 的 `providerUrl()` 再读 `import.meta.env.QTCLOUD_META_PROVIDER_URL`：`trim()` 为空或未注入时回落同一个默认值，并去掉末尾斜杠；请求地址为 `${providerUrl()}/categories`。
· 本地开发与 `deploy-lite.yml` 均未注入该变量时，线上构建指向默认网关；要切网关在构建环境注入即可，页面与代码不用改。
· 测试用 `vi.stubEnv('QTCLOUD_META_PROVIDER_URL', 'https://api.example.com/qtcloud-meta')` 验证基址拼接，不连真实网络。

—

7. 示例

7.1 整份（节选，取自 testdata 真实内容）

`GET /qtcloud-meta/categories` → 200：

```json
{
  "source": "元工程案例集《量潮标准范畴》（docs/gallery/metaphysics/category/index.md）",
  "updatedAt": "2026-12-24",
  "grids": [
    {
      "name": "statement",
      "title": "陈述型记忆",
      "rowDim": "时间",
      "colDim": "类型",
      "rows": ["过去", "现在", "未来"],
      "cols": ["事件类", "语义类", "自我类"],
      "cells": [
        [
          { "name": "Report", "label": "报告" },
          { "name": "Library", "label": "图书馆" },
          { "name": "History", "label": "历史" }
        ],
        [
          { "name": "Journal", "label": "日志" },
          { "name": "Profile", "label": "档案" },
          { "name": "Brochure", "label": "宣传册" }
        ],
        [
          { "name": "Roadmap", "label": "路线图" },
          { "name": "Insight", "label": "洞察" },
          { "name": "Intention", "label": "愿景" }
        ]
      ]
    }
  ],
  "ungridded": [
    {
      "cell": { "name": "Context", "label": "上下文" },
      "role": "九宫格的默认入口：观察与约束从这里进入"
    }
  ]
}
```

（节选：省去 `procedural` 格与 `Archive` 项；完整内容见 [src/provider/testdata/categories.json](../../src/provider/testdata/categories.json)。）

7.2 单格与不占格（现行展示页不调用）

`GET /qtcloud-meta/categories/Report` → 200：

```json
{ "name": "Report", "label": "报告", "grid": "statement", "gridTitle": "陈述型记忆", "row": "过去", "col": "事件类" }
```

`GET /qtcloud-meta/categories/Context` → 200：

```json
{ "name": "Context", "label": "上下文", "ungridded": true, "role": "九宫格的默认入口：观察与约束从这里进入" }
```

7.3 404

`GET /qtcloud-meta/categories` → 404（桶里未上传对象）：

```json
{ "error": { "code": "not_found", "message": "…" } }
```

—

8. 边界

· 不做搜索：接口无搜索参数，页面也没有搜索框与本地过滤。
· 不做分页：一次请求返回整份 `/categories`，无分页字段、不逐格拉取。
· 不做写：只发 GET、不带 `Authorization`，不投递 inbox、不改本体、不调 provider 写面。
· 不直连 OSS / FC：没有 OSS 凭证，也不请求 `fcapp.run`，只走网关。
· 不本地判数据对错：直接渲染服务端给的 `name` / `label` / `role`，不在页面里校验格数或补格，不内置数据兜底。
· 不新增服务端接口、不改网关路由；不提供 `/lite/*` 任何端点。
