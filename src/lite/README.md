# qtcloud-meta-lite

量潮元云的网页版只读展示站（Vite + React + TypeScript）。定位是**只读展示**——范畴的维护在 studio（见 [`docs/dev-guide/studio.md`](../../docs/dev-guide/studio.md)），这里不写任何东西。不做微信小程序：lite 只以网页站形态发布，数据从标准 API 网关读取。

域名：`https://lite.meta.cloud.quanttide.com`

## 页面与路由

单页应用，用 hash 路由（静态托管无需服务端回退）：

- `/`（首页）：标题「量潮元云」、一句定位、入口到标准范畴；
- `/category`（`/#/category`）：标准范畴页——两个九宫格 18 格 + Context、Archive 两种不占格资产，数据全部来自接口。

## 开发

```bash
npm install
npm run dev      # vite --host 0.0.0.0
npm run build    # tsc -b && vite build，产物进 dist/
npm run lint     # eslint
npm test         # vitest run（jsdom + RTL，mock fetch，不连真实网络）
npm run preview  # vite preview --host 0.0.0.0
```

## 接口与构建期变量

- 数据面：`GET https://api.quanttide.com/qtcloud-meta/categories`（整份标准范畴），公开只读、免鉴权；契约见 [`docs/api-references/lite.md`](../../docs/api-references/lite.md)，字段以 `src/provider/testdata/categories.json` 为准。
- 域：范畴端点 `/categories*` 是元云自己的元数据，不属任何域（`0.1.1` 起读取路径不变）；若后续要读某域的黄金记录或本体，路径按 `/domains/{domain}/…` 走。
- 基址不在页面里硬编码：构建期变量 `QTCLOUD_META_PROVIDER_URL`（不带 `VITE_` 前缀，仓库约定）由 workflow 注入，`vite.config.ts` 的 `injectEnv` 经 `define` 映射进 `import.meta.env`；本地未设时默认指向 `https://api.quanttide.com/qtcloud-meta`。
- 页面按接口给的数据渲染，不硬编码 18 格的名称与中文名；加载中、错误（含 404/500）、空数据三态分开呈现，错误态可点「重试」重取。

## 结构

```
src/
├── main.tsx                 # 入口文件
├── App.tsx                  # HashRouter 与路由装配（AppRoutes 供测试）
├── routes.ts                # 站内路由路径
├── models.ts                # 接口响应类型（字段名与接口同形）
├── categories.ts            # 取数入口、校验与错误分类、构建期基址
├── components/GridTable.tsx # 九宫格渲染（按 rows / cols 长度渲染，不写死 3×3）
├── pages/Home.tsx           # 首屏
├── pages/Category.tsx       # 标准范畴页：三态与两格 + 不占格
├── App.css / index.css      # 样式
└── App.test.tsx             # 加载 / 200 / 失败重试 / 空数据断言
```

## 发布

推送 `lite/*` tag 触发 `.github/workflows/deploy-lite.yml`：`npm ci` → `npm run build` → 上传静态产物到 OSS 桶并刷新 CDN。`package.json` 版本与 [`CHANGELOG.md`](CHANGELOG.md) 小节同号，tag 形如 `lite/v0.1.0-alpha.2`。

## 许可

随仓库 CC BY 4.0，见 [LICENSE](../../../../LICENSE)。
