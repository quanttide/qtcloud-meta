# 只读工作台数据读面（studio）

项 内容

端位 studio（包名 `qtcloud_meta_studio`，Flutter Web 只读工作台）

接口类型 只消费；不新增任何服务端接口

消费对象 对象存储文件级读面：`ListObjectsV2` 与 `GET object`（OSS/S3 兼容）；路径按域取 `{domain}/…`

现状 三页只读（概览 / 实例 / 本体），页头可切域（默认 `meta`，可选 `pay`）；内置样例与对象存储两套数据源可切；当前版本 `studio/v0.1.1-beta.1`，构建产物未上线

事实源 `src/studio/lib/{repo.dart,oss_repo.dart,sample_data.dart,pages/*.dart}`、[src/studio/README.md](../../src/studio/README.md)、`docs/dev-guide/provider.md`（对象布局）

对应开发指南 [dev-guide/studio.md](../dev-guide/studio.md)

—

1. 定位与范围

· 工作台只做三件事：看概况、查实例、看本体；全部**只读**，不写对象、不触发处理、不重放隔离对象、不编辑本体。

· 数据面按**域（domain）**隔离：对象键首段是域（`0.1.1` 起），页头选择域后三页读 `{domain}/…`；默认 `meta`（元云自己）。

· 每域默认看的实体 slug：`meta` 看 `category`（范畴），`pay` 看 `product`（商品）；路径按实体 slug 分片。

· `inbox/` 是根下的待消费区，不属任何域，概览页的「Inbox 待处理」计数按 `inbox/` 列举。

· 域与路径对应关系：对象键 `{domain}/ontology/{slug}.yaml` 即 provider 的 `GET /domains/{domain}/ontology/{slug}`；`{domain}/golden/{slug}/…` 即 `GET /domains/{domain}/golden/{slug}/…`。工作台直接读对象，不经过 provider 端点。

—

2. 读面路径与对象

| 对象键（相对桶） | 用途 | 读法 |
|:--|:--|:--|
| `{domain}/ontology/{slug}.yaml` | 本体原文 | `GET object` |
| `{domain}/golden/{slug}/` | 该实体黄金记录（排除 `index.json`） | `ListObjects` |
| `{domain}/golden/{slug}/index.json` | 识别字段值 → MDM_ID | `GET object` |
| `{domain}/golden/{slug}/{mdm_id}.json` | 单条黄金记录 | `GET object` |
| `{domain}/mapping/{source_sys}/{source_id}.json` | 源 ID 反查 MDM_ID | `GET object` |
| `{domain}/quarantine/` 与 `.error.json` | 隔离对象与原因 | `ListObjects` / `GET object` |
| `inbox/*.json` | 待处理对象（根下，不属域） | `ListObjects` / `GET object` |

· 列举前缀 = `{domain}/` + 上述路径；对象存储配置了可选根前缀 `STUDIO_OBJECT_PREFIX` 时，物理键为 `{root}{逻辑键}`，返回时去掉根前缀。

· 计数与「最近对象」来自列举并排序，**非实时**；页面已标出。

—

3. 三页读法

3.1 概览

· 四个计数卡片：黄金记录（`{domain}/golden/{slug}/` 排除 `index.json`）、映射对象（`{domain}/mapping/`）、Inbox 待处理（`inbox/`）、隔离区（`{domain}/quarantine/` 排除 `.error.json`）。

· 最近黄金记录取 `{domain}/golden/{slug}/` 前 5 条；待处理 Inbox 与隔离区各取前 5 条，读对象里的 `source_sys` / `source_id` / `synced_at` 与 `.error.json` 的 `rule` / `reason`；点「查看」打开只读原文对话框。

3.2 实例

· 查询输入三种：`mdm_id`（`MDM-` 开头，直取 `{domain}/golden/{slug}/{mdm_id}.json`）、识别字段值（查 `{domain}/golden/{slug}/index.json` 得 `mdm_id`）、`source_sys:source_id`（查 `{domain}/mapping/{source_sys}/{source_id}.json` 得 `mdm_id`）。

· 未命中显示「未找到」；下方列举 `{domain}/golden/{slug}/`（排除 `index.json`），按最后修改时间倒序，每次显示 10 条、可加载更多。

3.3 本体

· 只读展示 `{domain}/ontology/{slug}.yaml` 原文；对象不存在显示「本体文件缺失」。

—

4. 数据源

1. **内置样例**（`lib/sample_data.dart`，默认）：不联网，按域分组——`meta` 三份核心本体（范畴、本体、黄金记录）与 5 条范畴记录；`pay` 九份本体（account / channel / coupon / order / pricing-rule / product / term / transaction / voucher）与 3 条商品记录、3 条术语记录；另有 `meta` 的映射、隔离样例与根下 `inbox/` 样例。

2. **对象存储（OSS/S3 兼容）**（`lib/oss_repo.dart`）：SigV4 签名的 `ListObjectsV2` 与 `GET object`。桶名与凭据走构建期 `--dart-define`（变量名沿用 provider）：

   ```bash
   ~/flutter/bin/flutter build web --release \
     --dart-define=QTCLOUD_OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com \
     --dart-define=QTCLOUD_META_STORE_PATH=<bucket> \
     --dart-define=QTCLOUD_OSS_ACCESS_KEY_ID=<id> \
     --dart-define=QTCLOUD_OSS_ACCESS_KEY_SECRET=<secret> \
     --dart-define=QTCLOUD_OSS_REGION=cn-hangzhou \
     --dart-define=STUDIO_OBJECT_PREFIX=
   ```

   配置了凭据即走对象存储，否则自动用内置样例；页头「数据源」标明当前来源。

—

5. 边界

· 只读：不写对象、不触发处理、不重放隔离对象、不编辑本体；不新增服务端接口。

· 不做登录与用户管理；不把 provider 直连地址写进工作台，一律走对象存储文件级读面（或内置样例）。

· 不做实时计数与推送；计数来自列举。

· 不做在线重放或重建索引；范围与 `docs/dev-guide/provider.md` 一致。
