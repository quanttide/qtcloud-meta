# qtcloud-meta-site

量潮元云的产品站。React + TypeScript + Vite，骨架照 qtconsult 的 `src/site`。

这是什么站：量潮元云是**事实准入层**——它决定什么可以成为事实、事实以什么符号与语义存在，不替任何人做判断；主数据（黄金记录、映射、倒排索引、隔离）配一份本体，实体按 slug 分片，元云自己的三份核心本体是范畴、本体、黄金记录。站点只讲定位、能力与边界，具体方案与流程留在仓库文档里，不在这里复制。

域名：`meta.cloud.quanttide.com`

## 开发

```bash
npm install
npm run dev     # vite --host 0.0.0.0
npm run build   # tsc -b && vite build
npm run lint    # eslint
npm test        # vitest
```

## 结构

```
src/
├── App.tsx                 # 路由装配（/，未知回首页）
├── routes.ts               # 路由路径与站外链接（github）
├── main.tsx                # 入口文件
├── App.css / index.css     # 样式（站内 token，无额外 CSS 框架）
├── content.ts              # 全站文案与命令（页面唯一内容源）
├── components/
│   ├── Layout.tsx          # 站点外框（导航 + 内容区 + 页脚）
│   └── TierStack.tsx       # 三层架构（L3 / L2 / L1）的展示
└── pages/
    └── Home.tsx            # 首页（首屏 / 痛点 / 能力 / 三层 / 现状 / 三端 / 安装）
```

## 内容出处

页面文案只搬不编，逐条出处写在 `src/content.ts` 注释与能力卡上：

- 本仓 `README.md`：元云定位与端位导航（cli / lite / studio）
- `docs/index.md`：三层极简架构（L1 主数据 / L2 本体 / L3 范式）与现状
- `docs/user-guide/index.md`、`docs/dev-guide/studio.md`：写入流程与工作台设计
- `src/cli/README.md`、`src/cli/docs/`：真实命令与用法
- `src/lite/README.md`：网页版只读展示

尚未实现的东西照实标注：检索与复杂查询、并发条件写、关系推理、实时同步都在路线图的「下一版」里；studio 只读工作台已建成，构建产物未上线。

## 数据源

页面不请求任何后端接口，也没有构建期注入——这一版是纯静态站。

## 发布

推送 `site/*` tag 触发 [deploy-site.yml](../../.github/workflows/deploy-site.yml)：`npm ci` → `npm run lint` → `npm run build` → 上传 OSS 桶 `qtcloud-meta-site` → 刷新 CDN。发版流水线不含 terraform。

站点资源由 [`manifests/terraform/main.tf`](../../manifests/terraform/main.tf) 里的工具仓模块 `aliyun-static-site` 建（桶 + CDN + DNS + 私有回源 + SPA 回退 + `https_force`），起站与改动都在本地 `terraform apply -target=module.site`。`meta.cloud.quanttide.com` 是主站裸域（一层子域），证书复用 `*.cloud.quanttide.com` 泛域名，免单签。

tag 形如 `site/v0.1.0-rc.1`，版本号写在 `package.json` 与 `CHANGELOG.md`，两处一致。

## 许可

随仓库 CC BY 4.0，见 [LICENSE](../../../../LICENSE)。
