lite 开发指南（微信小程序）

项 内容
端位 lite（包名 `qtcloud-meta-lite`，微信小程序）
状态 已发版 0.1.0-alpha.1；Taro 4 + React + TS；只读展示：首页 + 标准范畴；数据仍是内置文件，尚未请求接口
工程位置 `src/lite/`
事实源 `src/lite/src/` 源码、`src/lite/package.json`、`src/lite/project.config.json`；包内 [README.md](../../src/lite/README.md) 与 [CHANGELOG.md](../../src/lite/CHANGELOG.md)
对应接口参考 [api-references/lite.md](../api-references/lite.md)

本文按同目录 `provider.md`、`cli.md` 的形状写：给要改 qtcloud-meta 微信小程序的人看。包内 README 讲上架步骤，本文件讲工程、页面、数据源改造点与验收。

—

1. 定位与边界

1.1 定位

· 量潮元云的微信小程序：Taro 4 + React + TypeScript，编译成 weapp，构建产物进 `dist/`。
· 只读展示两页：首页（入口清单，现只有「标准范畴」一项）、标准范畴页（两个九宫格 18 格 + Context、Archive 两种不占格资产）。
· 只消费、只展示：范畴的维护在 studio（见 [studio 交互设计](studio.md)），小程序不写任何东西。

1.2 边界

· 不写入：没有表单、保存、提交，也不调用任何写接口。
· 不做登录：不接微信登录、不取用户信息、不带 `Authorization`；它要消费的范畴读接口免鉴权。
· 不接 provider 写面：接入后也只请求只读 GET 端点。
· 现行实现不请求任何接口：数据在 `src/lite/src/data/category.ts` 内置，运行时纯本地，`src/lite/src/` 里没有任何 request / fetch 调用。包内 README 的上架步骤也按「当前页面本地数据、无请求，真机不需合法域名」写；接接口后要改这条（见 4.7）。
· 不新增服务端接口、不改网关路由：小程序只是消费方，路由登记表的正本在范畴仓。

—

2. 工程结构

2.1 目录

```text
src/lite/
├── package.json / package-lock.json     脚本与依赖（Taro 4.3.0、React 18、TS 5.4）
├── project.config.json                  微信开发者工具项目配置（miniprogramRoot 指 dist/）
├── tsconfig.json                        TS 配置（jsx: react-jsx，paths `@/*` → `./src/*`）
├── babel.config.js                      babel-preset-taro（react / ts / webpack5）
├── .gitignore                           dist/、node_modules/ 等不入库
├── README.md / CHANGELOG.md             包内说明与版本；发布 tag `lite/vX.Y.Z`
├── config/
│   ├── index.ts                         Taro 主配置，按 NODE_ENV 合并 dev / prod
│   ├── dev.ts                           开发构建（logger 打开、mini/h5 空扩展）
│   └── prod.ts                          生产构建（mini/h5 空扩展）
├── types/global.d.ts                    @tarojs/taro 类型、静态资源声明、环境变量声明
└── src/
    ├── app.ts                           应用入口：useLaunch 日志，透传 children
    ├── app.config.ts                    页面注册与全局窗口样式
    ├── app.scss                         全局 page 背景
    ├── index.html                       Taro 模板页
    ├── data/
    │   └── category.ts                  标准范畴内置数据（只读摘录）
    └── pages/
        ├── index/
        │   ├── index.tsx                首页：入口清单
        │   ├── index.scss
        │   └── index.config.ts          页面标题「量潮元云」
        └── category/
            ├── category.tsx             标准范畴页：GridTable 与不占格渲染
            ├── category.scss
            └── category.config.ts       页面标题「标准范畴」
```

2.2 Taro 配置

· `config/index.ts`：`projectName: 'qtcloud-meta-lite'`、`designWidth: 750`、`sourceRoot: 'src'`、`outputRoot: 'dist'`、`framework: 'react'`、`compiler: 'webpack5'`；`cache.enable: false`；插件 `@tarojs/plugin-generator`；`mini.postcss.pxtransform` 开、`cssModules` 关；`webpackChain` 挂 `tsconfig-paths-webpack-plugin`（配合 tsconfig 的 `@/*` 别名）。按 `process.env.NODE_ENV` 合并 `config/dev.ts`（development）或 `config/prod.ts`（production）。`defineConstants` 当前为空——要注入网关基址就放这里。
· `babel.config.js`：`presets: [['taro', { framework: 'react', ts: true, compiler: 'webpack5' }]]`。类型剥离走 Babel，**构建不保证做全量类型检查**，改完建议另跑 `npx tsc --noEmit` 自查。
· `tsconfig.json`：`target: es2017`、`module: commonjs`、`jsx: react-jsx`、`strictNullChecks: true`、`noUnusedLocals` / `noUnusedParameters: true`、`noImplicitAny: false`；`resolveJsonModule: true`；`paths: { "@/*": ["./src/*"] }`。
· `project.config.json`：`miniprogramRoot: "./dist"`、`projectname: "qtcloud-meta-lite"`、`compileType: "miniprogram"`、`setting.urlCheck: true`、`appid: "touristappid"`（仍是占位值，见 4.7、6）。
· `types/global.d.ts`：引用 `@tarojs/taro` 类型，声明图片 / 样式模块，声明 `NODE_ENV`、`TARO_ENV`、`TARO_APP_ID`。

2.3 页面与路由

· 页面注册在 `src/app.config.ts` 的 `pages`：`pages/index/index`、`pages/category/category`；列表首个即启动页——首页。全局窗口 `navigationBarTitleText: '量潮元云'`、导航栏白底黑字（`#fff` / `black`）、`backgroundTextStyle: 'light'`。
· 每页一个目录三件套：`<name>.tsx`（页面组件）、`<name>.scss`、`<name>.config.ts`（页面标题：首页「量潮元云」、范畴页「标准范畴」）。
· 跳转只有一处：首页卡片的 `navigateTo({ url: '/pages/category/category' })`；生命周期钩子 `useLoad` 与 `navigateTo` 均来自 `@tarojs/taro`。
· `app.ts` 的 `useLaunch` 只打一行日志并原样返回 `children`，不设全局状态与请求拦截。

2.4 数据文件

· 数据在 `src/lite/src/data/category.ts`，导出两个接口与三份数据：
  - `Cell { name: string; label: string }`（英文名进报告与文件名，中文名给展示）；
  - `Grid { title; rowDim; colDim; rows; cols; cells: Cell[][] }`（`cells` 与 `rows` 同序，每行与 `cols` 同序）；
  - `statement`（陈述型记忆，行维度「时间」× 列维度「类型」）、`procedural`（程序型记忆，行维度「约束力」× 列维度「消费对象」）、`ungridded`（两项：`{ cell: Cell, role: string }`，Context 与 Archive）。
· 文件头注明口径：正本是元工程案例集的《量潮标准范畴》，这里是它的**只读摘录**，正本改了随改。
· 与服务端 `categories.json` 同形但少两项：本地 `Grid` 没有 `name`，顶层没有 `source` 与 `updatedAt`（服务端有）；`cells` 与 `ungridded` 的结构一致。切接口时补模型即可，见 4.3。

—

3. 页面构成

3.1 首页（`pages/index/index.tsx`）

· 页头：标题「量潮元云」、副标题「系统的元认知工具 · 只读展示」。
· 入口清单是一个 `entries` 数组，现仅一项：`{ title: '标准范畴', desc: '两个九宫格 18 格 + Context、Archive', url: '/pages/category/category' }`；每项渲染成一张卡片，`onClick` 调 `navigateTo`。
· 加新入口 = 往 `entries` 加一项 + 在 `src/app.config.ts` 注册对应页面 + 新建页面目录三件套。

3.2 标准范畴页（`pages/category/category.tsx`）

· 直接从 `@/data/category` 导入 `statement`、`procedural`、`ungridded`（以及类型 `Grid`）。
· 页首一句说明：「标准范畴 = 两个九宫格 18 格 + Context、Archive 两种不占格资产。正本：《量潮标准范畴》。」
· 两格按 `statement` → `procedural` 顺序各渲染一个 `GridTable`。
· 末尾「不占格」区块遍历 `ungridded`：每项一张卡，左边是 `cell.name` / `cell.label`，右边是 `role`。

3.3 GridTable 渲染

· `GridTable` 定义在 `category.tsx` 内部（未抽公共目录），只吃 `{ grid: Grid }` 一个参数：
  1. 头部：`grid.title` 在左，`${grid.rowDim} × ${grid.colDim}` 在右；
  2. 列头行：空角 + 按 `grid.cols` 逐列渲染列标签；
  3. 行体：按 `grid.rows` 逐行，行名角放 `rows[r]`，随后渲染 `grid.cells[r]` 逐格；格内上行 `cell.name`、下行 `cell.label`。
· 单元格以 `cell.name` 作 key（要求格内英文名不重复）；行列位置靠数组下标对应，不靠坐标字段。
· 18 格 = 2 格 × 3 行 × 3 列；不占格 2 项。组件不写死 3×3，行列按 `rows` / `cols` 长度渲染——格数变了不用改组件，改数据。
· 样式全在 `category.scss`（BEM `cat__*`，按 750 设计稿写 px，经 pxtransform 转换）。

—

4. 数据源与改造点（从内置文件切到网关接口）

4.1 现状与目标

· 现状：`category.tsx` 直接 `import` 内置数据，无状态、无请求、无错误态。
· 目标：改为请求标准 API 网关 `https://api.quanttide.com/qtcloud-meta` 的 `GET /categories` 读整份范畴（两格 + 不占格）。数据正本在 OSS 桶 `qtcloud-meta-provider` 的对象 `categories.json`，口径同 [src/provider/testdata/categories.json](../../src/provider/testdata/categories.json)；接口契约与字段表见 [api-references/lite.md](../api-references/lite.md)。

4.2 改哪个文件

· `src/lite/src/pages/category/category.tsx`：把三份 import 换成组件内状态（`useState` + `useLoad` / `useEffect` 里发请求），`GridTable` 入参沿用 `Grid` 形状，把 `statement` / `procedural` 换成响应 `grids` 里的两项（按 `name` 或顺序取），`ungridded` 换成响应里的 `ungridded`。
· 新增一个入口层（建议 `src/lite/src/api/categories.ts`）：放网关基址、`Taro.request` 调用函数与响应 TS 模型；页面只拿数据。基址可以放进 `config/index.ts` 的 `defineConstants`，改环境只动一处。
· `src/lite/src/data/category.ts`：切到接口并验收一致后删掉，或降为离线占位（见 4.6）。
· 不用改：`config/index.ts` 的构建配置、页面路由、`GridTable` 的渲染逻辑、样式。

4.3 接口字段与 TS 模型同形

`GET /categories` 的 200 响应（整份）：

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
      "cells": [[{ "name": "Report", "label": "报告" }]]
    }
  ],
  "ungridded": [
    { "cell": { "name": "Context", "label": "上下文" }, "role": "九宫格的默认入口：观察与约束从这里进入" }
  ]
}
```

（字段含义见接口参考第 4 节；示例取了 testdata 的真实内容并裁掉其余格与项。）

· 本地 `Grid` 只需补 `name: string`；再定义整份响应的类型：`CategoriesResponse { source: string; updatedAt: string; grids: Grid[]; ungridded: { cell: Cell; role: string }[] }`。补齐后 `GridTable` 无需改动（它只读 `title` / `rowDim` / `colDim` / `rows` / `cols` / `cells`）。
· 字段名逐字照抄服务端：`rowDim`、`colDim`、`updatedAt`（大小写敏感），不要改写成下划线。
· `source`、`updatedAt` 是字符串，透传即可；不要按时间戳解析（样本里 `updatedAt` 是 `2026-12-24`）。
· 单格端点 `GET /categories/{name}`（`name` 大小写不敏感，格内回 `{name,label,grid,gridTitle,row,col}`，不占格回 `{name,label,ungridded:true,role}`）本轮展示页用不上；整份一次取完即可。

4.4 请求与缓存

· 用 `Taro.request({ url, method: 'GET' })`；不带 `Authorization`、不加自定义鉴权头（端点免鉴权）。
· 一个页面一个请求（整份 `/categories`）；不逐格发请求。
· 缓存：先用页面状态——`useLoad` 进页取一次。如需减少重复请求，可加会话级内存缓存（同一运行期不重复请求）；**不做**持久化本地缓存（数据正本在服务端，改内容 = 传对象，没有通知机制）。不加下拉刷新、不做轮询。
· 加载中显示占位文案或骨架，不要直接渲染空页。

4.5 错误态

· 网络失败 / 非 200 / 非 404：页面显示错误文案 + 「重试」按钮（重新请求），区分于「暂无数据」。
· 404 且响应体是 `{"error":{"code":"not_found",...}}`：桶里还没上传 `categories.json`，显示「暂无数据」占位，不算异常。
· 拿不到 provider 错误形状的 404：网关层（路由未登记或路径写错），按故障排障，不要显示成「暂无数据」；区分办法与错误表见 [接口参考第 7 节](../api-references/lite.md)。
· 若把内置 `category.ts` 留作离线占位，请求失败时可回落到内置数据，并在页面明示「离线内置数据」。

4.6 与内置数据的过渡

· 两处一份数据：正本是 OSS 桶 `qtcloud-meta-provider` 的 `categories.json`（业务默认值由「元工程案例集《量潮标准范畴》」给出）；`category.ts` 是它的只读摘录。
· 切换顺序：服务端上传 `categories.json` → 网关 `GET /categories` 200 → lite 改请求 → 构建并逐格比对与内置摘录一致 → 删 `category.ts` 或降为离线占位。
· 两边不一致时以服务端为准；切到接口后不要再手改内置文件当数据源。

4.7 微信域名前置（接入接口前必须做）

1. 微信公众平台 →「开发者工具 / 服务器域名」把 `api.quanttide.com` 加进 request 合法域名。
2. `project.config.json` 的 `setting.urlCheck` 为 `true`，开发者工具本地调试同样校域名；不配就请求失败。
3. `project.config.json` 的 `appid` 仍是占位 `touristappid`，要换成正式 AppID 才能上传与真机预览。
4. 真机校验必须在**体验版**上做（开发者工具通过不等于真机通过）；接口走 HTTPS。

—

5. 本地构建与验收

5.1 命令（逐字取自 `src/lite/package.json` 的 `scripts`）

```bash
cd src/lite
npm ci
npm run dev:weapp     # 即 taro build --type weapp --watch：监听构建
npm run build:weapp   # 即 taro build --type weapp：产物进 dist/
```

· `package.json` 只有三个脚本：`new`（`taro new`）、`build:weapp`（`taro build --type weapp`）、`dev:weapp`（`npm run build:weapp -- --watch`）。
· **没有测试脚本，也没有 lint / typecheck 脚本**：验收不靠测试框架，靠构建 + 工具预览 + 真机体验版。
· 类型自查（可选，不属于脚本门禁）：`npx tsc --noEmit`。

5.2 验收靠什么

1. `npm run build:weapp` 退出码 0、`dist/` 生成。
2. 微信开发者工具导入 `src/lite`（按 `project.config.json` 的 `miniprogramRoot` 打开 `dist/`），逐页自看：
   - 首页：入口清单只有「标准范畴」一项，点击进范畴页；
   - 范畴页：两格依次为陈述型记忆（3×3）、程序型记忆（3×3），共 18 格，行列标签与每格 name / label 正确；
   - 不占格：Context、Archive 两项，name / label 与 role 齐全。
3. 接入接口后加看：开发者工具网络面板 `GET /categories` 200、数据与内置摘录一致；断网与 404 两种错误态的文案与重试；配好域名后在体验版真机复看一遍。

—

6. 发布

· 按子包惯例打 tag `lite/vX.Y.Z`；版本号在 `src/lite/package.json` 的 `version` 与 `src/lite/CHANGELOG.md` 小节同号；构建产物 `dist/` 不入库。
· CI 待配：`.github/workflows/` 现有 `deploy-site.yml`、`deploy-provider.yml`、`release-cli.yml`，没有 lite 流水线；首次发版时配 `npm ci` → `npm run build:weapp` → miniprogram-ci 上传体验版。
· 上传需要三项密钥（环境变量注入，不入库）：`MINIPROGRAM_PRIVATE_KEY` / `MINIPROGRAM_APPID` / `MINIPROGRAM_ROBOT`。
· 上架准备（注册 AppID 替换 `touristappid`、开发者工具导入、服务器域名、服务类目与隐私指引、体验版验收后提审）照包内 [README.md](../../src/lite/README.md)；其中「当前页面纯本地无请求、真机不需合法域名」一条，在接入接口并配好域名后要同步改掉。

—

7. 不做的事

· 不写入：不写、不改范畴；范畴维护在 studio（[studio 交互设计](studio.md)）。
· 不做登录：不接微信登录、不取用户信息、不带 `Authorization`；消费的读端点免鉴权。
· 不接 provider 写面：只 GET 读端点，不调任何写接口。
· 不本地判数据对错：直接渲染服务端给的 `name` / `label` / `role`，不在小程序里校验格数或补格。
· 不新增服务端接口、不改网关路由（路由登记表在范畴仓，改本仓不会让路由出现在网关）。

—

8. 文档分工

· 接口列表、字段表、错误码与示例：[api-references/lite.md](../api-references/lite.md)。
· 包内说明与上架步骤：[src/lite/README.md](../../src/lite/README.md)；版本记录：[src/lite/CHANGELOG.md](../../src/lite/CHANGELOG.md)。
· 端位表与发布口径：仓根 `README.md`、`CONTRIBUTING.md`；目录结构：`docs/dev-guide/index.md`。
