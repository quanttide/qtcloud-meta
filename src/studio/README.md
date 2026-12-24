# studio

量潮元数据工作台（Flutter Web，只读）。界面设计正本见 [`docs/api-references/studio.md`](../../docs/api-references/studio.md)，分栏与样式约定见 [`docs/dev-guide/studio.md`](../../docs/dev-guide/studio.md)。

页头可选域：默认 `meta`（元云自己），可选 `pay`（支付云）；三页读面按域段 `{domain}/…` 取对象（`0.1.1` 起领域隔离）。

## 跑法与构建

Flutter 工具在本机 `~/flutter/bin/flutter`（不在默认 PATH）：

```bash
cd src/studio
~/flutter/bin/flutter pub get
~/flutter/bin/flutter run -d chrome        # 本地运行（默认内置样例）
~/flutter/bin/flutter analyze
~/flutter/bin/flutter test
~/flutter/bin/flutter build web --release  # 产物在 build/web/
```

## 三页（全部只读，无写操作、无登录）

| 页 | 内容 |
|:--|:--|
| 概览 | 四个计数卡片（黄金记录、映射对象、Inbox 待处理、隔离区）与最近对象列表；计数来自 `ListObjects` 列举，**非实时**（页面有标注）；点「查看」只读打开对象原文。 |
| 实例 | 三种精确查询：`mdm_id`（`MDM-PG-000001`）、识别字段值（经 `{domain}/golden/{slug}/index.json`，如 `course-ai-programming → MDM-PG-000001`）、`source_sys:source_id`（经 `{domain}/mapping/{sys}/{id}.json`）；未命中显示「未找到」；下方列举 `{domain}/golden/{slug}/`（排除 `index.json`）。 |
| 本体 | 只读展示 `{domain}/ontology/{slug}.yaml` 原文；文件不存在时显示「本体文件缺失」。 |

每域默认看的实体 slug：`meta` 看 `category`（范畴），`pay` 看 `product`（商品）。`inbox/` 是根下待消费区，不属任何域，概览的 Inbox 计数按 `inbox/` 列举。

不进一级菜单：`inbox/`、`quarantine/`、`mapping/`（从概览与实例页进入）。顶栏「刷新」重读列举与对象。

## 数据源

provider 规格明确不提供同步查询 API，工作台只走文件级读面（`ListObjects`、`GET object`）。数据层是一个抽象 `StudioRepo` + 两个实现：

1. **内置样例**（`lib/sample_data.dart`，默认）：不联网，按域分组——`meta` 三份核心本体（范畴 `ontology/category.yaml`、本体 `ontology/ontology.yaml`、黄金记录 `ontology/golden.yaml`）与 5 条范畴记录（`meta/golden/category/`）；`pay` 九份本体（`pay/ontology/{account,channel,coupon,order,pricing-rule,product,term,transaction,voucher}.yaml`）与 3 条商品记录、3 条术语记录；另有 `meta` 的映射、隔离样例与根下 `inbox/` 样例；路径口径照 `0.1.1` 领域隔离后的 `docs/dev-guide/provider.md`。供 Web 构建、无凭据演示与测试使用。
2. **对象存储（OSS/S3 兼容）**（`lib/oss_repo.dart`）：SigV4 签名的 `ListObjectsV2` 与 `GET object`。桶名与凭据走构建期 `--dart-define`（桌面/本地同法注入），变量名沿用 provider：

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

## 边界

只读：不写对象、不触发处理、不重放隔离对象、不编辑本体；不新增服务端接口；不做登录与实时计数。

版本与发布按子包惯例：tag `studio/vX.Y.Z`，版本见 [CHANGELOG.md](CHANGELOG.md)。
