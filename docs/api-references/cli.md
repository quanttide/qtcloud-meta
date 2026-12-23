命令行接口参考（cli）

项 内容
端位 cli（命令名 `qtcloud-meta`，包名 `qtcloud-meta-cli`）
状态 已实现并发布 0.1.0-beta.2；四条分析命令与 `record create` 记录提交命令可用
接口类型 本地命令行；分析命令纯本地计算，不请求 provider；`record create` 经网关 `/records` 提交记录
事实源 `src/cli/src/main.rs`、`src/cli/src/record.rs` 与 `src/cli/src/paradigm/` 代码；详细篇见 `src/cli/docs/`（现行细节篇，均标 `clarifying` 过程稿）
对应开发指南 [dev-guide/cli.md](../dev-guide/cli.md)

本文按同目录 `provider.md` 的形状写：基础约定、子命令表、输入格式、报告字段、开关语义与错误表。包内 `src/cli/docs/api-references/index.md` 与 `src/cli/docs/user-guide/` 是现行用法篇；两边不一致时以 `src/cli/src/` 代码为准。

—

1. 定位与边界

· 纯本地计算：分析命令只读本地 YAML 表（或编译进二进制的内置快照）与命令行列出的 YAML 文件，不请求 provider、不联网、不调 LLM。
· 只读、只出报告：分析命令不写任何表，不做裁决；判断由拿报告的一侧做。
· 记录提交：`record create` 走 REST——逐条 `POST <基址>/records`，客户端只做 JSON 可解析与必需字段（`source_sys` / `source_id` / `data`）存在性检查，本体与属性校验由服务端做；不直连对象存储、不在 CLI 里做签名。
· 已实现五条：`paradigm within`（范式内）、`paradigm between`（范式间）、`property calibrate`（属性校准）、`ontology validate`（本体校验）、`record create`（记录提交）。
· 未实现（照实注明）：本体文件写入命令（录入、审批、写回本体只有方案）；`between` 拆成 `unify` / `interface` 两个子命令的设计；对接型（函子校验）；`between` 的结构校验。
· 表装载：从当前目录向上最多 8 级找 `examples/paradigm/`、`examples/between/`、`examples/property/`，找到读文件，找不到回落内置快照；报告装载步注明来源（`文件 <路径>` 或 `内置快照（当前目录向上未找到表目录）`）。

—

2. 基础约定

2.1 安装与执行

```bash
cargo install qtcloud-meta-cli
```

装完得到 `qtcloud-meta` 二进制（`[[bin]] name = "qtcloud-meta"`，入口 `src/main.rs`）。

从源码运行（在 `src/cli` 目录）：

```bash
cargo run -- paradigm within qtcloud-work-cli
```

2.2 调用形式

```bash
qtcloud-meta paradigm within  <范式>                 [--format md|json] [--out <路径>] [--strict]
qtcloud-meta paradigm between <源范式> <目标范式>     [--format md|json] [--out <路径>]
qtcloud-meta property calibrate <YAML文件...>        [--format md|json] [--out <路径>] [--strict]
qtcloud-meta ontology validate <本体文件...>         [--format md|json] [--out <路径>] [--strict]
qtcloud-meta record create <文件...>
```

2.3 输出与退出码

· 标准输出：分析命令成功时把报告打印到 stdout（Markdown 或 JSON）；`--out` 给路径时写文件、不打 stdout。`record create` 逐条打印「已提交 …」或「失败 …」，最后打印「汇总：共 N 条，成功 S，失败 F」。
· 错误输出：运行错误向 stderr 打一行「错误：{message}」。
· 退出码：`0` 成功；`1` 运行错误（含未注册范式、格式未知、读写失败、`--strict` 命中失败、`record create` 任一条提交失败）；参数缺失或未知参数由 clap 自行报错退出（非 0）。
· JSON 出口是同一份报告数据的 `serde_json::to_string_pretty`，末尾补一个换行；与 Markdown 同源，不各算一遍。

2.4 输入与表位置

| 输入 | 文件名 / 位置 | 必填 | 说明 |
|:--|:--|:--|:--|
| 本体 | `examples/paradigm/<范式标识>.yaml` | 命令参数传标识 | 文件名取标识；标识未注册报错 |
| 映射表 | `examples/between/<源>--<目标>.yaml` | 否 | 键由源与目标拼出；没表不算错误，停在第 4 步 |
| 标准属性表 | `examples/property/standard.yaml` | 否 | 文件优先、快照保底；先自检再校准 |
| 校准目标 | 命令行列出的 YAML 文件（一个以上） | 是 | 逐键走查；标准表自身被跳过 |
| 本体子集 | 命令行列出的本体 YAML（如 `examples/ontology/customer.yaml`） | 是 | 按 provider 规格第 4 节逐项核 |
| 记录 | 命令行列出的 JSON 文件（对象或数组）或目录（读其中全部 `.json`） | 是 | `record create` 读入后逐条 POST 网关 `/records` |

内置快照：三份本体 `qtcloud-meta-cli-category`、`qtcloud-code-cli`、`qtcloud-work-cli`；三张映射表 `qtcloud-code-cli--qtcloud-work-cli`、`qtcloud-work-cli--qtcloud-meta-cli-category`、`qtcloud-meta-cli-category--qtcloud-code-cli`；一份标准表。

—

3. 子命令总览

| 命令 | 用途 | 必选参数 | 可选参数与默认 | 标准输出 | 退出码 |
|:--|:--|:--|:--|:--|:--|
| `paradigm within <范式>` | 范式内分析：装载 → 分析 → 报告 | 范式标识符 | `--format` 默认 `md`；`--out`；`--strict` | 范式内报告（md/json） | 0；错误或 strict 失败 1 |
| `paradigm between <源> <目标>` | 范式间五步：选定 → 映射 → 冲突 → 缺失 → 结论 | 源范式、目标范式 | `--format` 默认 `md`；`--out`；无 `--strict` | 范式间报告（md/json） | 0（含缺规则停机）；未注册或错误 1 |
| `property calibrate <FILE...>` | 属性校准：字段用法对标准属性表逐条核 | 至少一个 YAML 文件 | `--format` 默认 `md`；`--out`；`--strict` | 属性校准报告（md/json） | 0；错误或 strict 失败 1 |
| `ontology validate <FILE...>` | 本体校验：按 provider 规格第 4 节的本体子集逐项核 | 至少一个本体 YAML 文件 | `--format` 默认 `md`；`--out`；`--strict` | 本体校验报告（md/json） | 0；错误或 strict 失败 1 |
| `record create <FILE...>` | 记录提交：把本地 JSON 记录逐条 POST 到网关 `/records` | 至少一个 JSON 文件或目录 | 无（无 `--dry-run`、无 `--format`） | 逐条结果与汇总 | 0；任一条失败或运行错误 1 |

—

4. `paradigm within`

4.1 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
|:--|:--|:--|:--|:--|
| `paradigm` | 位置参数 | 是 | — | 范式标识符，读 `examples/paradigm/<标识>.yaml` |
| `--format` | 值 | 否 | `md` | 输出格式，只认 `md` 或 `json` |
| `--out` | 路径 | 否 | — | 输出文件路径，缺省打印到 stdout |
| `--strict` | 开关 | 否 | 关 | 严格模式：任一组公理有失败即非零退出 |

4.2 行为

· 装载本体：向上找文件，找不到查内置表；未注册按错误返回，范式内没有停机位。边的两端必须在 `concepts` 里，缺失报错。
· 跑三组校验加复合与派生：范式定律（恒等律、结合律）、结构公理（只对 `Subsumption`、`Parthood`、`Causation`、`Opposition` 四类）、领域公理（`axioms:`，目前只支持 `cardinality` 的 `min: N`）、复合与派生关系。
· `--strict` 在报告输出之后判定：三组 `failed` 之和大于 0 即返回错误「严格模式：有 N 条公理失败」，退出码 1；报告内容不变。

4.3 报告结构

```text
# 范式分析报告：<本体 name>

数据源：<本体 source>
方法：lau-category-theory 0.1.0 的范式构造、恒等、复合与公理校验
本体表来源：<文件 路径 | 内置快照（当前目录向上未找到表目录）>

## 装载
- 对象 N 个：名1、名2、…
  - 名 = 中文标签（若有 zh）
- 态射 M 条 = 恒等 I 条 + 声明 D 条

## 分析
- 范式定律：共 2 条，通过 P，失败 F
  - 失败：…
- 结构公理：共 N 条，通过 P，失败 F
  - 原因：…（为 0 或失败时）
- 领域公理：共 N 条，通过 P，失败 F
  - 失败：<公理 id> — <原因>
  - 原因：本体没有写 axioms: 子句——这是规则空白，等你填
- 可复合的态射对：K 对
- 派生关系（复合得出且未声明）：D 条
  - 原因：…

## 关系清单
<from> -[<kind>]-> <to>
<from> -[<kind>]-> <to>（派生）

## 给后续分析的结论
1. …
```

JSON 字段：`category`（本体 `name`）、`source`（本体 `source`）、`trace`（两步：`装载`、`分析`，均 `Done`，装载步 `note` 写本体表来源）、`results.loaded`（`objects[{name,label}]`、`morphisms[{kind,from,to}]`、`counts{objects,declared,identities,total_morphisms}`）、`results.analyzed`（`groups[{label,total,passed,failed,failures,reason?}]`、`composable_pairs`、`derived[{kind,from,to}]`、`derived_reason?`）、`relations[{from,kind,to,derived}]`、`conclusion`（三条固定句）、`pending` 不出现。

—

5. `paradigm between`

5.1 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
|:--|:--|:--|:--|:--|
| `from` | 位置参数 | 是 | — | 源范式标识符 |
| `to` | 位置参数 | 是 | — | 目标范式标识符 |
| `--format` | 值 | 否 | `md` | 输出格式，只认 `md` 或 `json` |
| `--out` | 路径 | 否 | — | 输出文件路径，缺省打印到 stdout |

无 `--strict`：缺规则是「等人补」的停机位，不算失败。

5.2 五步

1. 选定范式：装两端本体，取源端概念名作本体承诺（未声明写「未声明」）；任一端未注册则写「未注册，停」报告并以错误退出（退出码 1）。
2. 映射翻译：读 `examples/between/<源>--<目标>.yaml`；没有表、或某条 `from` 的 `to` 为空，转第 4 步。
3. 冲突检查：查 `conflicts`，只认 `true_conflict`；命中则写「命中 true_conflict，按既往裁决处理：<resolution>」，否则写「无 true_conflict 记录，按主文档继续」。
4. 规则缺失：生成 change_request，编号 `cr-map-<源本体 name>-<目标本体 name>`；`pending` 写编号，报告点名该补的映射表文件（`examples/between/<键>.yaml`）；返回成功。
5. 输出结论：翻译清单逐条 `from → to`。

5.3 报告

走通：

```text
# 范式间报告：<源 name> → <目标 name>
- 1 选定范式：<源 name>，本体承诺 <概念名、概念名、…>
- 2 映射翻译：查到 N 条规则
- 3 冲突检查：无 true_conflict 记录，按主文档继续
- 5 输出结论：N 条断言翻到「<目标 name>」
- 结论：A → B；C → D；…
```

停机（缺规则）：

```text
# 范式间报告：<源 name> → <目标 name>
- 1 选定范式：<源 name>，本体承诺 …
- 2 映射翻译：<源> → <目标> 没有映射规则（或：断言『X』没有对应规则）
- 4 规则缺失：生成 change_request cr-map-<源 name>-<目标 name>；<填表提示>
- 挂起：cr-map-<源 name>-<目标 name> 等人类定义规则
```

未注册（先输出这份报告再以错误退出）：

```text
# 范式间报告：<源> → <目标>
- 1 选定范式：<标识> 未注册，停；把本体放进 examples/paradigm/<标识>.yaml 后复跑
```

Markdown 跳过 `Skipped` 的步，序号保留原五步编号。JSON 字段：`category`（「源 → 目标」）、`from` / `to`、`trace`（固定五步；走到 `Done`、没走到 `Skipped`、停机位 `Pending`）、`results.translation`（走通时有，`[{from,to}]`）、`conclusion` 与 `pending` 二选一不同时出现。

—

6. `property calibrate`

6.1 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
|:--|:--|:--|:--|:--|
| `files` | 位置参数（一个或多个） | 是 | — | 要校准的 YAML 文件，值名 `FILE` |
| `--format` | 值 | 否 | `md` | 输出格式，只认 `md` 或 `json` |
| `--out` | 路径 | 否 | — | 输出文件路径，缺省打印到 stdout |
| `--strict` | 开关 | 否 | 关 | 严格模式：任一处属性校验失败即非零退出 |

6.2 四步

1. 装载：读标准属性表（文件优先、快照保底），来源写进报告。
2. 标准自检：不为空、属性名不重复、`category` 是英文机器名（`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`）、`type` 是 OpenAPI 数据类型（认 `string` / `number` / `integer` / `boolean` / `array` / `object`）、`pattern` 编译得过、`enum` 非空。自检不过拒绝校准。
3. 校准：逐文件逐键走查（嵌套键也走到，数组路径带 `[下标]`）；键名在标准属性表里即命中，按 `type` / `format` / `pattern` / `enum` 核值；标准外的键进待收录清单；标准表自身被跳过。
4. 结论与 `--strict`：失败逐条列出；`failed > 0` 时严格模式返回错误「严格模式：有 N 处属性校准失败」；待收录不转非零。

6.3 报告

```text
# 属性校准报告：<标准表 name>

- 装载：标准表来源：<文件 路径 | 内置快照（当前目录向上未找到表目录）>
- 标准自检：N 条属性：type 都是 OpenAPI 类型，pattern 编译得过，枚举非空
- 校准：N 个文件：命中 H 处，通过 P，失败 F，待收录 U 处

## 校准
- N 个文件，命中标准属性 H 处：通过 P，失败 F
  - 失败：<文件>::<路径>：<原因>
- 标准外字段 U 处（待收录）：
  - <文件>::<路径>
  …（最多列 50 条；超出写「……其余 N 处见 JSON 出口」）

## 结论
1. 命中标准属性 H 处：通过 P，失败 F；标准外字段 U 处。
2. 失败是目标与标准的偏差，逐条改目标或改标准，改哪边由标准的维护者定。
3. 标准外字段进待收录清单：要收进标准，补 examples/property/standard.yaml 后复跑即接上。
```

JSON 字段：`category`（标准表 `name`）、`source`（标准表 `version`）、`trace`（四步：`装载`、`标准自检`、`校准`、`结论`，均 `Done`）、`results.calibrated`（`files`、`hits`、`passed`、`failed`、`failures[{字符串}]`、`unknown[{file,path}]`）、`conclusion`。

—

7. `ontology validate`

7.1 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
|:--|:--|:--|:--|:--|
| `files` | 位置参数（一个或多个） | 是 | — | 要校验的本体 YAML 文件，值名 `FILE` |
| `--format` | 值 | 否 | `md` | 输出格式，只认 `md` 或 `json` |
| `--out` | 路径 | 否 | — | 输出文件路径，缺省打印到 stdout |
| `--strict` | 开关 | 否 | 关 | 严格模式：任一本体不合规即非零退出 |

7.2 校验规则（判据正本：`docs/dev-guide/provider.md` 第 4 节）

1. `entity`：本期必须为「客户」，缺失、非字符串或不等于客户都算不合规。
2. `identity.by`：必须存在且指向 `attributes` 中 `required: true` 且 `unique: true` 的字段；缺失、不在属性表、缺 required 或缺 unique 分别列项。
3. `identity.on_conflict`：本期仅支持 `quarantine`；缺失、非字符串或其它值都算不合规。
4. `attributes.*`：只支持 `type` 为 `string` / `enum`；属性定义键只认 `type`、`required`、`unique`、`pattern`、`values`；`required` / `unique` 须为布尔值，`pattern` 须编译得过，`enum` 须声明非空字符串 `values`。
5. `constraints`：只识别两条白名单——`cust_type=企业 时 credit_code 必填`、`name 不可为空`；其它项逐条报出。
6. `relations`：保留在 YAML 中，不解析、不参与判定。

· 不合规项逐条给规则、字段、原因；文件读不到或 YAML 解析失败算命令错误（退出码 1），不合规是报告事实，只有 `--strict` 才转非零。

7.3 报告

```text
# 本体校验报告：<文件路径 | N 个本体文件>

- 装载：读取 N 个本体文件
- 校验：逐项核实体、识别字段、on_conflict、属性子集与白名单约束

## 校验结果
- N 个文件：合规 P，不合规 F，不合规项 V 处

### <文件>：合规
- 实体：客户
- 识别字段：credit_code（on_conflict: quarantine）
- 属性（4）：credit_code（type=string，required，unique）；name（type=string，required）；cust_type（type=enum，values=企业、个人）；phone（type=string，pattern=^1[0-9]{10}$）
- 约束（2）：cust_type=企业 时 credit_code 必填；name 不可为空

### <文件>：不合规（1 处）
- …
- 不合规项：
  - [identity.by] identity.by：识别字段 credit_code 未声明 unique: true

## 结论
1. …
```

JSON 字段：`category`（单文件为文件路径，多文件为「N 个本体文件」）、`trace`（三步：`装载`、`校验`、`结论`，均 `Done`）、`results.validated`（`files`、`passed`、`failed`、`violations`、`validations[{file,valid,entity,identity{by,on_conflict},attributes[{name,type?,required?,unique?,pattern?,values?}],constraints[...],violations[{rule,field,reason}]}]`）、`conclusion`。

—

8. `record create`

8.1 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
|:--|:--|:--|:--|:--|
| `files` | 位置参数（一个或多个） | 是 | — | 记录 JSON 文件（对象或数组）或目录（读目录内全部 `.json`，按文件名排序），值名 `FILE` |

无 `--format`、`--out`、`--strict`、`--dry-run`：只此一个动作，不加多余开关。

8.2 行为

1. 读入：文件是 JSON 对象算一条记录；是数组则逐个元素拆成多条；目录读其中全部 `.json`（按文件名排序）。JSON 解析失败、空数组、非对象、缺必需字段都按本地失败项计入。
2. 预检（只做这些）：记录必须是对象，且 `source_sys` / `source_id` / `data` 三个必需字段存在。不做本体与属性校验——那是服务端的事。
3. 提交：逐条 `POST <基址>/records`，请求体是记录对象本身 `{source_sys, source_id, data}`，`Content-Type: application/json`。响应 `201` 视为成功，取返回的 `{"object":"inbox/<名>.json"}`；非 `201` 按 `{"error":{"code","message"}}` 取服务端错误；网络错误也记失败。一条失败不拦后续，继续逐条提交。
4. 输出与汇总：逐条打印「已提交 <来源> -> <object>」或「失败 <来源>：<原因>」，最后打印「汇总：共 N 条，成功 S，失败 F」。来源标签是文件路径（数组元素带 `[下标]`）。

8.3 环境变量与退出码

| 环境变量 | 默认 | 说明 |
|:--|:--|:--|
| `QTCLOUD_META_API_BASE_URL` | `https://api.quanttide.com/qtcloud-meta` | 网关基址（与 lite 同一口径）；去掉尾部斜杠后拼 `<基址>/records` |

| 退出码 | 含义 |
|:--|:--|
| `0` | 全部记录提交成功 |
| `1` | 任一条失败（本地预检不过、服务端 400、网络错误），或没有可提交的记录；stderr 打「错误：有 N 条记录提交失败」 |

8.4 示例

```bash
export QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787
qtcloud-meta record create ./records/one.json ./records/batch/
```

```text
已提交 ./records/one.json -> inbox/one.json
已提交 ./records/batch/a.json[0] -> inbox/a-0.json
失败 ./records/batch/b.json：HTTP 400：INVALID_RECORD：data 不合规
汇总：共 3 条，成功 2，失败 1
```

（退出码 1，stderr 打「错误：有 1 条记录提交失败」。）

—

9. 输入文件格式

9.1 本体（`examples/paradigm/<标识>.yaml`）

```yaml
name: QtcloudMetaCliCategory        # 必填，进报告标题
source: "…数据来源"                 # 可选
version: "2.0"                      # 可选

concepts:                           # 概念 → 对象
  - { name: Report, label: { zh: 报告 } }

edges:                              # 边 → 态射（from/to 必须是 concepts 里的 name）
  - { from: Report, to: Step, kind: HasTrace }

axioms:                             # 可选，领域公理
  - id: ax-report-has-trace
    description: "报告必须有过程轨迹"
    type: cardinality               # 目前只支持这一种
    target: Report
    relation: HasTrace
    constraint: "min: 1"            # 只认 min: N
```

· `axioms` 缺省为空；未知公理类型或 `constraint` 不是 `min: N` 按错误返回。
· 结构公理只对关系种类 `Subsumption`、`Parthood`、`Causation`、`Opposition` 发布，其它种类不发布。

9.2 映射表（`examples/between/<源>--<目标>.yaml`）

```yaml
mappings:
  - { from: CodeConfig, to: Criterion }   # to 留空 = 断言没有对应规则
conflicts:
  - { type: true_conflict, resolution: "既往裁决内容" }
```

· 文件只放 `mappings` 与 `conflicts` 两张表；哪一对范式由文件名键 `<源>--<目标>` 决定，表里不写。
· 只认 `conflicts[].type == true_conflict`，其它类型忽略、继续；`resolution` 可缺省。
· 表里没有这个键：视为「没有规则」（停机），不是错误；解析失败才是错误。

9.3 标准属性表（`examples/property/standard.yaml`）

```yaml
name: qtcloud-property-standard
version: "1.0"
properties:
  - name: name
    category: identity        # 英文机器名，且属二十条标准属性之一
    status: confirmed         # confirmed / suspected，缺省按 suspected
    type: string              # OpenAPI 数据类型
    pattern: '^[a-z][a-z0-9]*(-[a-z0-9]+)*$'
    description: …
```

字段：`name`（必填，唯一）、`category`（必填，英文机器名）、`status`（`confirmed` / `suspected`）、`type`（必填，六种 OpenAPI 类型之一）、`format`（目前值校验只识别 `uuid`）、`pattern`（正则）、`enum`（非空字符串列表）、`description`。

9.4 校准目标

· 任意 YAML 文档（映射与序列都会被走查）；TOML 契约不在靶内。
· 只有键名与标准属性同名才算命中；嵌套键也走查（如 `label.zh` 里的 `zh` 若不是标准属性也进待收录）。
· 值校验目前只对 `type: string` 的属性做 `enum`、`pattern`、`format: uuid` 与「必须是字符串」检查；标准里出现其它 `type` 时按未实现处理，不误报。

9.5 本体子集（`examples/ontology/customer.yaml`）

```yaml
entity: 客户
identity:
  by: credit_code
  on_conflict: quarantine
attributes:
  credit_code: {type: string, required: true, unique: true}
  name:         {type: string, required: true}
  cust_type:    {type: enum, values: [企业, 个人]}
  phone:        {type: string, pattern: "^1[0-9]{10}$"}
relations:
  - 隶属于: 客户
constraints:
  - "cust_type=企业 时 credit_code 必填"
  - "name 不可为空"
```

· 字段与有效性判据在 `docs/dev-guide/provider.md` 第 4 节；`relations` 保留但不解析。
· 标准表已同步本体子集字段（`entity` / `identity` / `by` / `on_conflict` / `attributes` / `required` / `unique` / `pattern` / `values` / `relations` / `constraints`，归 `ontology` 组，共 20 条属性）。

—

10. 报告公共结构

四份报告共用 `Report`（JSON 顶层字段）：

| 字段 | 类型 | 说明 |
|:--|:--|:--|
| `category` | string | 报告标题：范式内是本体 `name`；范式间是「源 → 目标」；属性校准是标准表 `name`；本体校验是文件路径（多文件为「N 个本体文件」） |
| `from` / `to` | string | 仅范式间，可机读的源与目标名 |
| `source` | string | 范式内填本体 `source`；属性校准填标准表 `version`；其余不出现 |
| `trace` | array | 过程轨迹：`{name, status, note?}`；`status` 取 `Done` / `Skipped` / `Pending` |
| `results` | object | 五个可选字段：`loaded`（范式内）、`analyzed`（范式内）、`translation`（范式间）、`calibrated`（属性校准）、`validated`（本体校验） |
| `relations` | array | 关系清单：`{from, kind, to, derived}`；范式内填，其它为空 |
| `conclusion` | array | 结论句子列表 |
| `pending` | string | 范式间缺规则时的 change_request 编号；与 `conclusion` 不同时出现 |

Markdown 版式分派：`results.validated` 有值出本体校验版，否则 `results.calibrated` 有值出属性校准版，否则 `results.loaded` 有值出范式内版，再否则出范式间版。

—

11. 开关语义

| 开关 | 适用 | 语义 |
|:--|:--|:--|
| `--format <md|json>` | 四条分析命令 | 默认 `md`；只认 `md` 或 `json`，其它值报错「未知输出格式 …，只支持 md 或 json」并退出 1 |
| `--out <路径>` | 四条分析命令 | 给路径则把报告文本写入文件、不打 stdout；写文件失败报「写入 <路径> 失败：…」并退出 1 |
| `--strict` | `within`、`calibrate`、`ontology validate` | 报告照常输出；在返回前检查失败计数，`within` 看三组公理 `failed` 之和，`calibrate` 看 `calibrated.failed`，`ontology validate` 看 `validated.failed`；大于 0 返回错误并退出 1。`between` 没有此开关，缺规则不算失败 |
| 无开关 | `record create` | 只收位置参数 `FILE...`；没有 `--format` / `--out` / `--strict` / `--dry-run` |

· 格式校验位置：`between`、`calibrate`、`ontology validate` 在装载前校验；`within` 在装载并装配报告之后按格式分支校验。
· `--out` 与 `--strict` 同时用：报告先写入文件，再以严格模式返回错误。

—

12. 错误与退出码

| 场景 | 错误信息（stderr 前缀「错误：」或报告内） | 退出码 |
|:--|:--|:--|
| 成功（含 `between` 缺规则停机） | 无错误 | 0 |
| 范式未注册（`within`） | 范式「<id>」未注册：examples/paradigm/<id>.yaml 不存在，内置表里也没有这一项 | 1 |
| 范式未注册（`between`） | 先输出「未注册，停」报告；范式「<id>」未注册，停 | 1 |
| 本体解析失败 / 边端点不在 concepts | 范式「<id>」的本体解析失败：… / 边 <kind> 的起点/终点 <name> 不在 concepts 里 | 1 |
| 映射表或本体文件解析失败 | 映射表解析失败：… / 标准表解析失败：… | 1 |
| 读取文件失败 | 读取 <路径> 失败：… / <路径> 解析失败：… | 1 |
| 输出格式未知 | 未知输出格式 <值>，只支持 md 或 json | 1 |
| 写 `--out` 失败 | 写入 <路径> 失败：… | 1 |
| 标准表自检失败 | 标准表没有属性 / 属性 <名> 重复 / category 不是英文机器名 / type 不是 OpenAPI 数据类型 / pattern 编译失败 / enum 是空的 | 1 |
| 未知公理类型或约束 | 未知的公理类型 <类型> / constraint 只支持 min: N，收到 …（进领域公理失败项） | 0（`within --strict` 时 1） |
| `within --strict` 有公理失败 | 严格模式：有 N 条公理失败 | 1 |
| `calibrate --strict` 有属性失败 | 严格模式：有 N 处属性校准失败 | 1 |
| `ontology validate --strict` 有本体不合规 | 严格模式：有 N 份本体不合规 | 1 |
| `record create` 全部成功 | 无错误 | 0 |
| `record create` 本地预检不过 | stdout「失败 <来源>：JSON 解析失败：… / 记录必须是 JSON 对象 / 缺少必需字段：…」；stderr「错误：有 N 条记录提交失败」 | 1 |
| `record create` 服务端回 400 | stdout「失败 <来源>：HTTP 400：<code>：<message>」；stderr「错误：有 N 条记录提交失败」 | 1 |
| `record create` 网络错误 | stdout「失败 <来源>：请求失败：…」；stderr「错误：有 N 条记录提交失败」 | 1 |
| `record create` 没有可提交的记录 | 错误：没有可提交的记录 | 1 |
| 位置参数缺失或未知选项 | clap 报错（stderr 用法提示） | 非 0 |

· 属性校准的校准失败是报告事实，不算命令错误；只有文件读不到、YAML 解析失败、标准自检不过或 `--strict` 命中才退出 1。
· 本体校验的不合规是报告事实，不算命令错误；只有文件读不到、YAML 解析失败或 `--strict` 命中才退出 1。
· 记录提交逐条继续：一条失败不拦后续记录；任一条失败都计入汇总，最终退出 1。

—

13. 示例（节选）

13.1 范式内（JSON 为节选）

```bash
qtcloud-meta paradigm within qtcloud-meta-cli-category --format json
```

```json
{
  "category": "QtcloudMetaCliCategory",
  "source": "src/cli/src/paradigm/{within.rs, common.rs, between/unify.rs, between/common.rs} 的模块结构",
  "trace": [
    { "name": "装载", "status": "Done", "note": "本体表来源：文件 <路径>/examples/paradigm/qtcloud-meta-cli-category.yaml" },
    { "name": "分析", "status": "Done" }
  ],
  "results": {
    "loaded": {
      "objects": [{ "name": "OntologyDef", "label": { "zh": "本体定义" } }],
      "morphisms": [{ "kind": "HasConcepts", "from": "OntologyDef", "to": "ConceptDef" }],
      "counts": { "objects": 16, "declared": 13, "identities": 16, "total_morphisms": 29 }
    },
    "analyzed": {
      "groups": [{ "label": "范式定律", "total": 2, "passed": 2, "failed": 0, "failures": [] }],
      "composable_pairs": 0,
      "derived": [],
      "derived_reason": "没有任何两条关系首尾相接（前一条的终点不是后一条的起点），结构上接不上——补配置也没用，要补能接上的关系"
    }
  },
  "relations": [{ "from": "OntologyDef", "kind": "HasConcepts", "to": "ConceptDef", "derived": false }],
  "conclusion": ["…"]
}
```

13.2 范式间（有表）

```bash
qtcloud-meta paradigm between qtcloud-code-cli qtcloud-work-cli
```

```text
# 范式间报告：QtcloudCodeCli → QtcloudWorkCli
- 1 选定范式：QtcloudCodeCli，本体承诺 ContractConfig、CodeConfig、…
- 2 映射翻译：查到 6 条规则
- 3 冲突检查：无 true_conflict 记录，按主文档继续
- 5 输出结论：6 条断言翻到「QtcloudWorkCli」
- 结论：ContractConfig → Artifact；CodeConfig → Criterion；AlignResult → Outcome；CodeEvidence → WorkRecord；CodeSymbolTable → Catalog；CodeSymbol → Entry
```

13.3 范式间（反向无表，停在第 4 步，退出码 0）

```bash
qtcloud-meta paradigm between qtcloud-work-cli qtcloud-code-cli
```

```text
# 范式间报告：QtcloudWorkCli → QtcloudCodeCli
- 1 选定范式：QtcloudWorkCli，本体承诺 Workspace、Workflow、…
- 2 映射翻译：QtcloudWorkCli → QtcloudCodeCli 没有映射规则
- 4 规则缺失：生成 change_request cr-map-QtcloudWorkCli-QtcloudCodeCli；…
- 挂起：cr-map-QtcloudWorkCli-QtcloudCodeCli 等人类定义规则
```

13.4 属性校准

```bash
qtcloud-meta property calibrate your-table.yaml --strict
```

```text
# 属性校准报告：qtcloud-property-standard

- 装载：标准表来源：文件 <路径>/examples/property/standard.yaml
- 标准自检：20 条属性：type 都是 OpenAPI 类型，pattern 编译得过，枚举非空
- 校准：1 个文件：命中 2 处，通过 1，失败 1，待收录 3 处

## 校准
- 1 个文件，命中标准属性 2 处：通过 1，失败 1
  - 失败：your-table.yaml::label：type 应为 string，实为对象
- 标准外字段 3 处（待收录）：
  - your-table.yaml::meta
  …

## 结论
1. 命中标准属性 2 处：通过 1，失败 1；标准外字段 3 处。
2. …
```

（`--strict` 且失败 1 处：报告先输出，stderr 打「错误：严格模式：有 1 处属性校准失败」，退出码 1。）

13.5 本体校验

```bash
qtcloud-meta ontology validate examples/ontology/customer.yaml
```

```text
# 本体校验报告：examples/ontology/customer.yaml

- 装载：读取 1 个本体文件
- 校验：逐项核实体、识别字段、on_conflict、属性子集与白名单约束

## 校验结果
- 1 个文件：合规 1，不合规 0，不合规项 0 处

### examples/ontology/customer.yaml：合规
- 实体：客户
- 识别字段：credit_code（on_conflict: quarantine）
- 属性（4）：credit_code（type=string，required，unique）；name（type=string，required）；cust_type（type=enum，values=企业、个人）；phone（type=string，pattern=^1[0-9]{10}$）
- 约束（2）：cust_type=企业 时 credit_code 必填；name 不可为空

## 结论
1. 1 份本体全部合规：实体、识别字段、属性清单与白名单约束都落在子集内。
2. 不合规项按规则、字段、原因逐条列在下面；改本体后复跑即接上。
3. relations 保留在 YAML 中，不解析、不参与判定。
```

不合规时多出「不合规项」清单，如：

```text
### demo.yaml：不合规（1 处）
- …
- 不合规项：
  - [identity.by] identity.by：识别字段 credit_code 未声明 unique: true
```

（`--strict` 且不合规 1 份：报告先输出，stderr 打「错误：严格模式：有 1 份本体不合规」，退出码 1。）
