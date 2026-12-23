lite 接口参考（只消费的只读接口）

项 内容
端位 lite（包名 `qtcloud-meta-lite`，微信小程序）
接口类型 只消费；本身不提供任何服务端接口
消费对象 provider 两个只读公开端点（`provider/v0.1.0-alpha.2` 起），经标准 API 网关 `https://api.quanttide.com/qtcloud-meta`
现状 lite 现行实现仍读内置 `src/lite/src/data/category.ts`，未请求任何接口（接入前置见第 10 节）
事实源 接口形状取自 provider 契约与 [src/provider/testdata/categories.json](../../src/provider/testdata/categories.json)；消费侧代码在 `src/lite/`
对应开发指南 [dev-guide/lite.md](../dev-guide/lite.md)

本文按同目录 `cli.md`、`provider.md` 的形状写：定位、接口总览、字段表、错误表、示例与过渡关系。

—

1. 定位与范围

· lite 只消费，不提供任何服务端接口：没有 `/lite/*` 路由，也不为它新增服务端端点。
· 消费面只有只读 GET：`GET /qtcloud-meta/categories`（整份标准范畴）与 `GET /qtcloud-meta/categories/{name}`（单个格内范畴或单个不占格范畴）；另有可选 `GET /version`、`GET /healthz` 供运行期自检。
· 免鉴权：两个范畴端点公开，不要求也不读取 `Authorization`；lite 不做登录。
· 数据正本：OSS 桶 `qtcloud-meta-provider` 的对象 `categories.json`，业务默认值由「元工程案例集《量潮标准范畴》」给出；样本与口径参照 [categories.json](../../src/provider/testdata/categories.json)。
· 端点返回的是 provider 启动时从桶里加载一次并缓存的 `categories.json`（请求时不再回源对象存储）；对象尚未上传时进程照常启动，两个范畴端点回 404 `not_found`。
· lite 不直连 OSS（无 OSS 凭证），只通过网关请求 provider。

—

2. 基础约定

2.1 Base URL

```text
https://api.quanttide.com/qtcloud-meta
```

完整地址 = base 拼路径，无 `/api/v1` 前缀；路径大小写：`/categories` 为小写固定，`{name}` 大小写不敏感。

2.2 请求与响应

· 方法一律 `GET`，无请求体；整份接口无查询参数，单格接口用路径参数 `{name}`。
· 成功响应体 `Content-Type: application/json; charset=utf-8`。
· 字段名大小写敏感：`rowDim`、`colDim`、`updatedAt`、`gridTitle`。
· `source`、`updatedAt` 是不透明字符串，客户端透传/展示即可，不按时间戳解析（样本 `updatedAt` 为 `2026-12-24`）。
· `/healthz` 成功体是纯文本 `ok\n`，不是 JSON。

2.3 鉴权

| 端点 | 鉴权 | 说明 |
|:--|:--|:--|
| `/categories`、`/categories/{name}` | 免鉴权 | 不带 `Authorization` 也能取 |
| `/healthz`、`/version` | 免鉴权 | 可选自检 |
| `/me` | 需 `Authorization` | 回查身份云身份信息，**不属于 lite 消费面**，lite 不调用 |

2.4 请求环境前置（微信小程序）

· HTTPS：接口基址是 `https://api.quanttide.com`。
· 合法域名：微信公众平台「开发者工具 / 服务器域名」里把 `api.quanttide.com` 配进 request 合法域名；不配则请求被小程序拦截。
· 开发期：`project.config.json` 的 `setting.urlCheck` 为 `true`，开发者工具同样校域名。
· 真机：必须在体验版上验请求；`project.config.json` 的 `appid` 仍是占位 `touristappid`，需换正式 AppID。

—

3. 接口总览

| 方法 | 路径（相对 base） | 用途 | 状态码 | lite 是否必需 |
|:--|:--|:--|:--|:--|
| GET | `/categories` | 整份范畴：两格 18 格 + 不占格 | 200 / 404 | 是（接入后展示页用它） |
| GET | `/categories/{name}` | 单个范畴：格内或占格 | 200 / 404 | 可选（按名查单格/单个） |
| GET | `/version` | 线上 provider 版本号，与 tag 同号 | 200 | 可选（自检/排障） |
| GET | `/healthz` | 存活检查，200 纯文本 `ok` | 200 | 可选（自检/排障） |

· provider 另已上线 `GET /me`（需 `Authorization`，回查身份云）；lite 不消费。
· 两个范畴端点都是公开只读，不接受写方法；lite 也不调 provider 任何写面。

—

4. GET /categories

4.1 请求

```http
GET /qtcloud-meta/categories HTTP/1.1
Host: api.quanttide.com
```

无路径参数、无查询参数、无请求头要求。

4.2 200 响应

整份标准范畴：两个九宫格 + 不占格资产。

```json
{
  "source": "string",
  "updatedAt": "string",
  "grids": [ /* 2 个九宫格 */ ],
  "ungridded": [ /* 2 个不占格资产 */ ]
}
```

4.3 字段表

| 字段 | 类型 | 说明 |
|:--|:--|:--|
| `source` | string | 数据口径来源说明（样本为「元工程案例集《量潮标准范畴》（docs/gallery/metaphysics/category/index.md）」） |
| `updatedAt` | string | 数据更新标记（样本为 `2026-12-24`），不解析格式，按字符串透传或展示 |
| `grids` | array | 九宫格数组；现行两个：`statement`（陈述型记忆）在前、`procedural`（程序型记忆）在后 |
| `grids[].name` | string | 格的英文机器名：`statement` / `procedural`；也是 `/categories/{name}` 的路径参数 |
| `grids[].title` | string | 格的中文标题：陈述型记忆 / 程序型记忆 |
| `grids[].rowDim` | string | 行维度名：时间 / 约束力 |
| `grids[].colDim` | string | 列维度名：类型 / 消费对象 |
| `grids[].rows` | string[] | 行标签，现行 3 项：过去/现在/未来；宪法/法律/法理 |
| `grids[].cols` | string[] | 列标签，现行 3 项：事件类/语义类/自我类；规则/建模/应用 |
| `grids[].cells` | Cell[][] | 二维数组，外层与 `rows` 同序，每行内层与 `cols` 同序；`cells[r][c]` 是第 r 行第 c 列的范畴 |
| `cells[][].name` | string | 范畴英文名，进报告与文件名（如 `Report`） |
| `cells[][].label` | string | 范畴中文名（如 `报告`） |
| `ungridded` | array | 不占格资产数组；现行两项：`Context`（上下文）、`Archive`（归档） |
| `ungridded[].cell` | object | 与 `cells[][]` 同形的 `{ name, label }` |
| `ungridded[].cell.name` | string | 范畴英文名（`Context` / `Archive`） |
| `ungridded[].cell.label` | string | 范畴中文名（`上下文` / `归档`） |
| `ungridded[].role` | string | 该不占格资产在体系里的角色说明 |

· 现行 18 格 = 2 格 × 3 行 × 3 列；客户端按 `rows` / `cols` 长度渲染，不要写死 3×3。
· 渲染一一对应：`grids[].title` 作标题、`rowDim × colDim` 作副标题、`cols` 作列头、`rows` 作行头、`cells[r][c]` 落格；`ungridded[].cell` 作名字、`role` 作说明。

4.4 错误

无数据或桶里未上传 `categories.json` 时回 404（见第 7 节）。单次请求返回整份，无分页字段。

—

5. GET /categories/{name}

5.1 请求

```http
GET /qtcloud-meta/categories/Report HTTP/1.1
Host: api.quanttide.com
```

| 参数 | 位置 | 必填 | 说明 |
|:--|:--|:--|:--|
| `name` | 路径 | 是 | 范畴英文名（`Report`、`Context` 等）；大小写不敏感 |

5.2 200 响应：两种形状

格内范畴（如 `Report`）：

| 字段 | 类型 | 说明 |
|:--|:--|:--|
| `name` | string | 范畴英文名 |
| `label` | string | 范畴中文名 |
| `grid` | string | 所在格的 `name`（`statement` / `procedural`） |
| `gridTitle` | string | 所在格中文标题 |
| `row` | string | 所在行标签（如 `过去`） |
| `col` | string | 所在列标签（如 `事件类`） |

不占格范畴（如 `Context`）：

| 字段 | 类型 | 说明 |
|:--|:--|:--|
| `name` | string | 范畴英文名 |
| `label` | string | 范畴中文名 |
| `ungridded` | boolean | 固定 `true`，标示这是不占格资产 |
| `role` | string | 角色说明 |

· 判别形状：有 `ungridded: true` 即不占格形状（带 `role`，无 `grid` / `gridTitle` / `row` / `col`）；否则是格内形状。
· `name` 大小写不敏感（`report` 与 `Report` 同命中）；查不到（含 name 不在两格与两个不占格资产里）回 404。
· lite 现行展示页不需要逐格请求；此端点留给按名查单个范畴（后续详情或校验）的场景。

—

6. 可选端点（自检与排障）

| 端点 | 200 响应体 | 用途 |
|:--|:--|:--|
| `GET /version` | `{"version":"<版本号>"}` | 读线上 provider 版本号（与 tag 同号），排障时核对部署版本 |
| `GET /healthz` | 纯文本 `ok\n` | 存活检查，确认网关到 provider 链路通 |

· 两者都免鉴权；lite 不需要在页面展示这两个端点，只在联调/排障时用（如判断 404 是网关路由问题而非数据未上传）。
· 依赖（`/version` 返回 JSON、`/healthz` 返回纯文本）不同，不要用同一种解析方式。

—

7. 错误与 HTTP 状态码

provider 的统一错误形状：

```json
{ "error": { "code": "not_found", "message": "…" } }
```

| HTTP | 来源 | 场景 | 响应体 | lite 应对 |
|:--|:--|:--|:--|:--|
| 200 | provider | 取到数据 | 正常 JSON | 渲染 |
| 404 | provider | 整份无数据/未上传；单格 name 查不到 | `{"error":{"code":"not_found","message":…}}` | 整份：显示「暂无数据」占位；单格：当未命中，不报错 |
| 404 | 网关层 | 路由未登记或路径拼错 | 不是 provider 的 `not_found` 形状 | 按故障排障（查路径与网关路由登记），不要显示成「暂无数据」 |
| 其他非 200 | 网关 / 网络 | 网络失败、服务异常等 | — | 显示错误态 + 重试 |

· 区分 200 / 404 与网关层 404：
  - provider 的 404 一定带 JSON 形状的 `error.code = "not_found"`，语义是「这份数据还没有或这个范畴不存在」；
  - 网关层 404 发生在请求路径不在网关路由里——路由登记表的正本是范畴仓（`scripts/api-gateway/deploy.sh`），改本仓代码不会让路由出现在网关；拿不到 `not_found` 形状时一律先查路径拼写与网关是否已登记路由。
  - 判断口径：只有解析到 `error.code === "not_found"` 才归为「暂无数据」；其余 404 归为路径/网关故障。
· 单格 404 与整份 404 语义分开：单格查不到是「未命中」，有数据表时不应把整页判成故障。

—

8. 示例

8.1 整份（节选，取自 testdata 真实内容）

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

8.2 单格与不占格

`GET /qtcloud-meta/categories/Report` → 200：

```json
{ "name": "Report", "label": "报告", "grid": "statement", "gridTitle": "陈述型记忆", "row": "过去", "col": "事件类" }
```

`GET /qtcloud-meta/categories/Context` → 200：

```json
{ "name": "Context", "label": "上下文", "ungridded": true, "role": "九宫格的默认入口：观察与约束从这里进入" }
```

8.3 404

`GET /qtcloud-meta/categories` → 404（桶里未上传对象）：

```json
{ "error": { "code": "not_found", "message": "…" } }
```

—

9. 与内置数据的过渡关系

· 两处一份数据，正本唯一：正本是 OSS 桶 `qtcloud-meta-provider` 的对象 `categories.json`（业务默认值由「元工程案例集《量潮标准范畴》」给出）；lite 内置的 `src/lite/src/data/category.ts` 是它的只读摘录，文件头也照此注明。
· 正本改了：改的是桶里的对象（改内容 = 传对象，不发小程序版本）；内置那份要随正本手改，否则两边分叉。
· 切到接口后：内置那份应**删除**，或**降为离线占位**（仅请求失败/未上传时兜底，并在界面明示「离线内置数据」）；不要再当主数据源。
· 口径差异：内置 `Grid` 少 `name`，整份少 `source` 与 `updatedAt`；接入时按第 4 节补全 TS 模型，`GridTable` 渲染不用改。
· 改造点与页面现状见 [dev-guide/lite.md](../dev-guide/lite.md)。

—

10. 接入待办（前置条件）

1. 微信公众平台「开发者工具 / 服务器域名」配 request 合法域名 `api.quanttide.com`。
2. `src/lite/project.config.json` 的 `appid` 从占位 `touristappid` 换成正式 AppID。
3. 服务端确认 `categories.json` 已上传 OSS 桶（否则整份接口回 404 `not_found`），网关上 `GET /qtcloud-meta/categories` 可通（路由登记在范畴仓）。
4. 上传体验版，在真机上校验请求通过（开发者工具本地通过不等于真机通过）。
5. lite 代码改为请求 `/categories`，验收与内置摘录一致后，按第 9 节处理内置数据文件。
