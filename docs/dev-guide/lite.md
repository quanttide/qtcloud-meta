lite 开发指南（网页版只读站）

项 内容
端位 lite（包名 `qtcloud-meta-lite`，Vite + React + TypeScript 网页版只读站）
状态 已上线 `https://lite.meta.cloud.quanttide.com`（静态站，数据从网关 `GET /qtcloud-meta/categories` 读取；元云元数据、不属域），当前版本 `lite/v0.1.1-beta.1`
工程位置 `src/lite/`
事实源 `src/lite/src/` 源码、`src/lite/package.json`、`src/lite/vite.config.ts`、`src/lite/vitest.config.ts`、`src/lite/eslint.config.js`；包内 [README.md](../../src/lite/README.md)、[CHANGELOG.md](../../src/lite/CHANGELOG.md)、[ROADMAP.md](../../src/lite/ROADMAP.md)
对应接口参考 [api-references/lite.md](../api-references/lite.md)

本文按同目录 `provider.md`、`cli.md` 的形状写：给要改 qtcloud-meta lite 的人看。包内 README 讲入口与开发命令，本文件讲定位、工程结构、页面与数据层、本地验收与发布链路。

—

1. 定位与边界

1.1 定位

· 量潮元云的网页版只读展示站：Vite + React + TypeScript 单页应用，产物进 `dist/`，静态托管在 `https://lite.meta.cloud.quanttide.com`。
· 只读展示两页：首页（一句定位 + 「标准范畴」入口）、标准范畴页（两个九宫格 18 格 + Context、Archive 两种不占格资产）。
· 只消费、只展示：范畴的维护在 studio（见 [studio 交互设计](studio.md)），lite 不写任何东西。
- 数据全部来自标准 API 网关 `GET https://api.quanttide.com/qtcloud-meta/categories`；页面不内置数据、不硬编码 18 格的名称与中文名。
- 域：`/categories*` 是元云自己的元数据，不属任何域（`0.1.1` 起读面路径不变）；若后续要读某域的黄金记录或本体，路径按 `/domains/{domain}/…` 走。

1.2 边界

· 不写入：没有表单、保存、提交，也不调用任何写接口。
· 不做登录：不接登录、不取用户信息、不带 `Authorization`；消费的范畴读接口免鉴权。
· 不接 provider 写面：只请求只读 GET 端点 `/categories`。
· 不直连 FC：页面只认网关基址，一律走 `https://api.quanttide.com/qtcloud-meta`，请求只出现 `src/categories.ts` 一处。
· 不新增服务端接口、不改网关路由：lite 只是消费方，路由登记表的正本在范畴仓（`categories/quanttide-platform/scripts/api-gateway/deploy.sh`）。

—

2. 技术栈与工程结构

2.1 技术栈与工具链

· 运行时依赖：`react` `^19.2.6`、`react-dom` `^19.2.6`、`react-router-dom` `^7.18.2`（照 `src/lite/package.json`）。
· 构建与开发：`vite` `^8.0.12`、`@vitejs/plugin-react` `^6.0.1`、`typescript` `~6.0.2`。
· 测试：`vitest` `^5.0.0`、`jsdom` `^30.0.1`、`@testing-library/react` `^16.3.3`、`@testing-library/jest-dom` `^7.0.1`；`vitest.config.ts` 用 `jsdom` 环境与 `globals: true`。
· 静态检查：`eslint` `^10.3.0`、`typescript-eslint` `^8.59.2`、`@eslint/js` `^10.0.1`、`eslint-plugin-react-hooks` `^7.1.1`、`eslint-plugin-react-refresh` `^0.5.2`；`eslint.config.js` 是 flat config，忽略 `dist`，只检查 `**/*.{ts,tsx}`，`globals.browser`。
· 包元数据：`private: true`、`type: "module"`；工具链与脚本骨架照同仓 `src/site`。
· 类型配置：`tsconfig.json` 是引用壳，指向 `tsconfig.app.json`（`target` `ES2020`、`jsx` `react-jsx`、`strict`、`noUnusedLocals` / `noUnusedParameters`、`moduleResolution` `bundler`、`noEmit`，只含 `src`）与 `tsconfig.node.json`（含 `vite.config.ts`、`vitest.config.ts`）。

2.2 目录

```text
src/lite/
├── package.json / package-lock.json     脚本与依赖；`npm` 命令的唯一来源
├── vite.config.ts                       构建配置：react 插件与 injectEnv 基址注入
├── vitest.config.ts                     测试配置：jsdom + globals，react 插件
├── eslint.config.js                     eslint flat config
├── tsconfig.json / tsconfig.app.json / tsconfig.node.json
├── index.html                           页面外壳：lang zh-CN、标题「量潮元云 Lite｜标准范畴只读展示」
├── public/favicon.svg                   站点图标
├── README.md / CHANGELOG.md / ROADMAP.md 包内说明、版本记录与版本规划
├── .gitignore                           dist/、node_modules/、.DS_Store、*.local 不入库
└── src/
    ├── main.tsx                         入口：`createRoot` + `StrictMode`，挂载 `App`
    ├── App.tsx                          外壳（页头 / 内容 / 页脚）与 `HashRouter`；导出 `AppRoutes` 供测试
    ├── routes.ts                        站内路由路径唯一来源：`/` 与 `/category`
    ├── models.ts                        接口响应类型（字段名与接口同形）
    ├── categories.ts                    取数入口：基址、校验、错误分类、`fetchCategories`
    ├── vite-env.d.ts                    声明构建期注入的 `QTCLOUD_META_PROVIDER_URL`
    ├── components/GridTable.tsx         九宫格渲染（按 `rows` / `cols` 长度渲染，不写死 3×3）
    ├── pages/Home.tsx                   首屏：标题、定位、到标准范畴的入口
    ├── pages/Category.tsx               标准范畴页：加载 / 空数据 / 故障 / 就绪四态与两格 + 不占格
    ├── App.css / index.css              样式（BEM `lite*` / `index__*` / `cat__*`）
    └── App.test.tsx                     测试：加载、取数 URL、200 渲染、500 重试、404 两种语义
```

2.3 路由与外壳

· `App.tsx` 用 `HashRouter`：路由路径为 hash（首页 `/`，标准范畴页 `/#/category`）；改选 hash 而非 history 是为了静态托管无需服务端回退，任何字节站都能直接打开。
· `AppRoutes` 路由表单独导出（测试用 `MemoryRouter` 包它）：`/` 渲染 `Home`，`/category` 渲染 `Category`，其余 `*` 用 `Navigate` 重定向回首页（`replace`）。
· 外壳：页头左边 `Link`「量潮元云 Lite」回首页，`<main>` 放 `AppRoutes`，页脚一行 `lite.meta.cloud.quanttide.com`。
· `routes.ts` 只导出 `ROUTE_PATHS = { home: '/', category: '/category' }`，页面与外壳都从这里取路径，不各写一份字符串。
· `index.html` 的 `<title>` 与 `meta name="description"` 写站点定位，`<div id="root">` 挂 `src/main.tsx`。

—

3. 页面与渲染

3.1 首页（`src/pages/Home.tsx`）

· 页头：`<h1>`「量潮元云」、一句副标题「系统的元认知工具 · 只读展示」。
· 入口只有一张卡：`Link` 到 `ROUTE_PATHS.category`，标题「标准范畴」、说明「两个九宫格 18 格 + Context、Archive」。
· 首页不取数、不请求接口；加新入口 = 在 `routes.ts` 加路径 + 在 `AppRoutes` 注册路由 + 新建页面文件。

3.2 标准范畴页（`src/pages/Category.tsx`）

· 页首固定说明：「标准范畴 = 两个九宫格 18 格 + Context、Archive 两种不占格资产。正本：《量潮标准范畴》。」
· 组件内 `useState` 持 `LoadState`：`loading` / `ready`（带 `CategoriesResponse`）/ `empty`（带文案）/ `error`（带文案）；另用一个 `nonce` 计数触发重试。
· 进页 `useEffect` 建 `AbortController`，调 `fetchCategories(controller.signal)`；卸载或依赖变化时 `abort()`，回调里先看 `controller.signal.aborted` 再落状态。
· 200 但 `grids.length === 0 && ungridded.length === 0` 也算空数据，落 `empty`，文案「数据面上还没有标准范畴。」。
· `CategoriesNotFoundError` 落 `empty`；其余 `CategoriesError` 与未知错误落 `error`。
· 重试按钮 `reload()`：先把状态置回 `loading`，再 `nonce + 1` 触发 effect 重新取数（`fetch` 的 `AbortController` 会随 effect 清理重建）。

3.3 四态呈现

| 状态 | 界面 | 语义 |
|:--|:--|:--|
| `loading` | `<p role="status">`「标准范畴加载中…」 | 进页与重试中，不渲染空页 |
| `ready` | 两个 `GridTable` + 「不占格」区块 + 数据口径行 | 正常渲染 |
| `empty` | `<p role="status">` 显示「数据面上还没有标准范畴。」 | 404 `not_found` 或整份无数据，不算故障、不出 `alert`、不给重试按钮 |
| `error` | `<section role="alert">` 显示错误文案 + 「重试」按钮 | 网络失败、非 200、非 `not_found` 的 404、非 JSON、结构不符；点「重试」重新请求 |

3.4 GridTable 与不占格

· `src/components/GridTable.tsx` 只吃 `{ grid: Grid }` 一个参数，输出 `<section aria-label={grid.title}>`：
  1. 头部：`<h2>` 放 `grid.title`，右端 `{grid.rowDim} × {grid.colDim}`；
  2. 列头行：空角 + 按 `grid.cols` 逐列渲染列标签；
  3. 行体：按 `grid.rows` 逐行，行名角放 `rows[r]`，随后渲染 `grid.cells[r]` 逐格；格内上行 `cell.name`、下行 `cell.label`。
· 单元格以 `cell.name` 作 key；行列位置靠数组下标对应，不靠坐标字段；行列数跟 `rows` / `cols` 长度走，现行 18 格 = 2 格 × 3 行 × 3 列。
· 标准范畴页按响应 `grids` 顺序渲染每个 `GridTable`（key 用 `grid.name`），现行依次是陈述型记忆（3×3）、程序型记忆（3×3）。
· 末尾 `<section aria-label="不占格">` 带 `<h2>`「不占格」，遍历响应 `ungridded`：每项一张卡，左边 `cell.name` / `cell.label`，右边 `role`（现行两项：Context、Archive）。
· 就绪态末尾一行「数据口径：{source} · 更新：{updatedAt}」，原样展示响应里的两个字符串。
· 页面与组件都不判断数据对错（不校验格数、不补格），只按响应渲染。

—

4. 数据层

4.1 模型（`src/models.ts`）

· `Cell { name: string; label: string }`；`Grid { name; title; rowDim; colDim; rows: string[]; cols: string[]; cells: Cell[][] }`；`UngriddedItem { cell: Cell; role: string }`；`CategoriesResponse { source: string; updatedAt: string; grids: Grid[]; ungridded: UngriddedItem[] }`。
· 字段名逐字照抄服务端：`rowDim`、`colDim`、`updatedAt`（大小写敏感），不转 camelCase、不改下划线。
· `source`、`updatedAt` 是不透明字符串，透传/展示即可，不按时间戳解析（样本里 `updatedAt` 为 `2026-12-24`）。

4.2 取数入口（`src/categories.ts`）

· `DEFAULT_PROVIDER_URL = 'https://api.quanttide.com/qtcloud-meta'`；`providerUrl()` 读 `import.meta.env.QTCLOUD_META_PROVIDER_URL`，`trim()` 后为空或未注入则回落默认值，并去掉末尾斜杠。
· 两个错误类：`CategoriesError extends Error`（取数失败：网络、非 200、结构不符）、`CategoriesNotFoundError extends CategoriesError`（数据面尚未上传，归「暂无数据」）。
· `fetchCategories(signal?)`：`fetch(`${providerUrl()}/categories`, { signal })`——只发一次 GET，不带 `Authorization`、不带查询参数、不带自定义头。
· 结构校验：`isCategoriesResponse` 逐层查 `source` / `updatedAt` 为字符串、`grids` 每项 `name` / `title` / `rowDim` / `colDim` 为字符串、`rows` / `cols` 为字符串数组、`cells` 为二维 `{name,label}` 数组、`ungridded` 每项 `{cell:{name,label}, role:string}`。
· 错误分类顺序：
  1. `fetch` 抛错（断网、跨域被拒等）→ `CategoriesError`「取标准范畴失败：{消息}」；
  2. `404`：解析响应体取 `body.error.code`，等于 `not_found` 则抛 `CategoriesNotFoundError`「数据面上还没有标准范畴。」；拿不到该形状（含非 JSON 的 404）则抛 `CategoriesError`「取标准范畴失败：接口返回 404（网关路由或路径有误）」；
  3. 其他 `!res.ok` → `CategoriesError`「取标准范畴失败：接口返回 {status}」；
  4. 响应体不是 JSON → 「取标准范畴失败：接口没回 JSON」；
  5. 结构不符 → 「取标准范畴失败：响应不符合标准范畴结构」。

4.3 构建期基址变量与注入

· 变量名 `QTCLOUD_META_PROVIDER_URL`，**不带 `VITE_` 前缀**（仓库约定）；`src/vite-env.d.ts` 声明 `ImportMetaEnv.QTCLOUD_META_PROVIDER_URL`。
· `vite.config.ts` 的 `injectEnv()` 插件在 `config()` 里读 `process.env.QTCLOUD_META_PROVIDER_URL?.trim()`，未设则用 `DEFAULT_PROVIDER_URL`，经 `define` 写入 `import.meta.env.QTCLOUD_META_PROVIDER_URL`；插件与 `react()` 一起挂在 `plugins`。
· 本地未设变量时客户端回落到 `https://api.quanttide.com/qtcloud-meta`；`deploy-lite.yml` 现未设该变量，线上构建走默认值；改指向别的网关时在构建环境注入即可，不用改页面。
· 测试用 `vi.stubEnv('QTCLOUD_META_PROVIDER_URL', 'https://api.example.com/qtcloud-meta')` 验证请求拼的是注入基址 + `/categories`，不连真实网络。
· 整个 `src/` 只有 `categories.ts` 一处拼请求地址；没有 `fcapp.run`、没有第二个基址。

4.4 请求节奏

· 一页一次请求（整份 `/categories`），不逐格请求、不轮询、不做下拉刷新。
· 不做持久化缓存（无 localStorage / sessionStorage），也不做全局状态缓存；状态只活在标准范畴页组件里，重试即重新取数。
· 请求可取消：effect 清理时 `AbortController.abort()`，避免卸载后落状态。

—

5. 本地开发与验收

5.1 命令（逐字取自 `src/lite/package.json` 的 `scripts`）

```bash
cd src/lite
npm install
npm run dev      # vite --host 0.0.0.0
npm run build    # tsc -b && vite build，产物进 dist/
npm run lint     # eslint .
npm test         # vitest run（jsdom + RTL，mock fetch，不连真实网络）
npm run preview  # vite preview --host 0.0.0.0
```

· `build` 先跑 `tsc -b` 再做 `vite build`，类型检查在构建门内；`dist/` 与 `node_modules/` 不入库。
· 本地起 dev / preview 都把 host 设成 `0.0.0.0`，便于容器或局域网访问。

5.2 测试如何 mock fetch（`src/App.test.tsx`）

· 夹具 `categories` 是与 provider testdata 同形的整份响应（两格 18 格 + Context、Archive），测试不读真实网络也不读磁盘。
· `mockFetch(status = 200, body = categories)`：用 `vi.fn` 建一个返回 `new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })` 的假 `fetch`，再 `vi.stubGlobal('fetch', fn)`，并把 mock 返回给断言用。
· 加载态测试改用永不 resolve 的 `vi.fn(() => new Promise(() => {}))` 停在 `loading`。
· `renderPage(path)` 用 `MemoryRouter initialEntries={[path]}` 包 `AppRoutes`，不依赖浏览器地址栏；`beforeEach` 用 `vi.stubEnv` 注入测试基址，`afterEach` 做 `cleanup()`、`vi.unstubAllGlobals()`、`vi.unstubAllEnvs()`。
· 七条用例（`npm test` 实跑 7 passed）：首屏标题 / 定位 / 入口 href 为 `/category`；加载态文案；请求只发一次且 URL 为 `https://api.example.com/qtcloud-meta/categories`；200 后两个九宫格标题、每格 9 个英文名、抽查 `Report` / `报告` / `Laboratory` / `实验室`、不占格 `Context` / `上下文` / `Archive` / `归档` 与 `role`；500 出 `alert` 文案「取标准范畴失败：接口返回 500」、点「重试」后渲染成功且 `alert` 消失；404 `not_found` 走空数据文案且不出 `alert`、不渲染九宫格；404 非 `not_found` 形状（响应体 `Not Found`）出 `alert` 文案「接口返回 404（网关路由或路径有误）」并带「重试」。

5.3 手工验收

1. `npm run build`、`npm run lint`、`npm test` 三绿（发布门禁同这三条）。
2. `npm run dev` 开首屏：标题、定位、标准范畴卡片；点进 `/#/category`，浏览器网络面板应只有一次 `GET .../categories`。
3. 正常 200：两格依次陈述型记忆（3×3）、程序型记忆（3×3），18 格的 name / label 与行列标签齐；不占格 Context、Archive 的 name / label 与 role 齐；底部有数据口径与更新行。
4. 用 DevTools 把接口改成 500 或断网：出红色错误区 + 「重试」；恢复后点「重试」能渲染。
5. 把响应改成 404 `{"error":{"code":"not_found","message":"…"}}`：出「数据面上还没有标准范畴。」且无重试；把响应改成非 JSON 的 404：出网关/路径错误文案并可重试。
6. 刷新 `/#/category` 深链能直接打开（hash 路由不依赖服务端回退）。

—

6. 发布

6.1 tag 与流水线

· 推 tag `lite/*`（形如 `lite/vX.Y.Z`）触发 `.github/workflows/deploy-lite.yml`；`concurrency.group` 为 `deploy-qtcloud-meta-lite`、`cancel-in-progress: false`。
· 作业单个 `deploy`，`runs-on: ubuntu-latest`、`actions/setup-node@v4` 指定 `node-version: '24'`。
· 步骤顺序：`checkout` → `Lint & Test & Build`（在 `working-directory: src/lite` 跑 `npm ci && npm run lint && npm test && npm run build`，测试在构建前，红即不发）→ `Setup ossutil`（`manyuanrong/setup-ossutil@v3.0`，endpoint `oss-cn-hangzhou.aliyuncs.com`）→ 上传产物 → `Refresh CDN`。
· 版本三处同号：`src/lite/package.json` 的 `version`、`src/lite/CHANGELOG.md` 的 `## [<版本>]` 小节、tag；`dist/` 不入库。
· 流水线只用两个组织级 GitHub secrets：`ALIYUN_ACCESS_KEY_ID`、`ALIYUN_ACCESS_KEY_SECRET`（注入 ossutil 与 CDN 刷新）；workflow 不做 terraform apply。

6.2 上传与缓存

· 桶：`OSS_BUCKET = qtcloud-meta-lite`；上传用 `ossutil cp src/lite/dist/ oss://$OSS_BUCKET/ -r -f`。
· 带指纹的静态资源（除 `index.html`）打长缓存：`--exclude "index.html" --meta=Cache-Control:public,max-age=31536000`。
· 入口文件 `index.html` 单独上传并打 `Cache-Control:no-cache`，保证新版本入口不被长缓存钉住。
· 刷 CDN：用阿里云 CDN SDK 建 `RefreshObjectCaches` 请求，对 `https://lite.meta.cloud.quanttide.com/` 做 `Directory` 刷新。

6.3 IaC 与证书

· 站点资源清单在 `manifests/terraform/lite.tf`：模块 `git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-static-site?ref=aliyun-static-site/v0.3.0`，参数 `name = "lite"`、`domain = "lite.meta.cloud.quanttide.com"`、`bucket = "qtcloud-meta-lite"`、`project = "qtcloud-meta"`、`enable_https = true`。
· 模块一次建好：OSS 桶、CDN 域名、DNS、私有回源、SPA 回退与强制 HTTPS；起站与改动都在本地 `terraform apply -target=module.lite`（照 `manifests/terraform/README.md` 的 auth 与远程状态约定，状态键 `qtcloud-meta/terraform.tfstate`）。
· 证书：`lite.meta.cloud.quanttide.com` 是四层子域，`*.cloud.quanttide.com` 泛域名盖不到；须用 `acme.sh` 对 `*.meta.cloud.quanttide.com` 单域名签发并绑定到本 CDN 域名，首次部署只建桶 / CDN / DNS，证书就位后再开 `https_force`（即 `enable_https`）；装续期重绑钩子，证书续期后重绑到 CDN 域名，避免到期回退成 HTTP。
· 产出物在 `manifests/terraform/outputs.tf`：`lite_bucket`、`lite_cdn_domain`、`lite_cdn_cname`，核对 DNS 与桶名时从这里取。

—

7. 不做的事

· 不写：不写、不改范畴；范畴维护在 studio（[studio 交互设计](studio.md)）。
· 不做登录：不接登录、不取用户信息、不带 `Authorization`；消费的读端点免鉴权。
· 不做小程序：lite 只以网页站形态发布，不再维护任何小程序端。
· 不直连 FC：不把 provider 的 FC 直连地址（`fcapp.run`）写进页面，一律走标准 API 网关。
· 不本地判数据对错：直接渲染服务端给的 `name` / `label` / `role`，不在页面里校验格数或补格；不内置 18 格数据当兜底。
· 不新增服务端接口、不改网关路由（路由登记表在范畴仓，改本仓不会让路由出现在网关）。

—

8. 文档分工

· 接口端点、字段表、错误态与示例：[api-references/lite.md](../api-references/lite.md)。
· 包内说明与开发命令：[src/lite/README.md](../../src/lite/README.md)；版本记录：[src/lite/CHANGELOG.md](../../src/lite/CHANGELOG.md)；版本规划：[src/lite/ROADMAP.md](../../src/lite/ROADMAP.md)。
· 站点资源与证书说明：[manifests/terraform/lite.tf](../../manifests/terraform/lite.tf)、[manifests/terraform/README.md](../../manifests/terraform/README.md)。
· 发布流水线：[.github/workflows/deploy-lite.yml](../../.github/workflows/deploy-lite.yml)。
· 端位表与发布口径：仓根 `README.md`、`CONTRIBUTING.md`；目录结构：`docs/dev-guide/index.md`。

历史：lite 曾以 Taro 微信小程序形式存在（旧版数据内置、需配微信合法域名与 AppID），现已重建为网页版只读站，上述旧口径不再适用。
