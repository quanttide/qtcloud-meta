# 分析报告：范式内、范式间、属性校准

三条命令纯本地计算：只读本地 YAML 表（或内置快照）与命令行给的文件，不请求服务端、不联网、不调 LLM、不要令牌。报告只出事实，判断由人做。

```bash
qtcloud-meta paradigm within <范式>           [--format md|json] [--out <路径>] [--strict] [--examples-dir <目录>]
qtcloud-meta paradigm between <源范式> <目标范式> [--format md|json] [--out <路径>] [--examples-dir <目录>]
qtcloud-meta property calibrate <YAML文件...>  [--format md|json] [--out <路径>] [--strict] [--examples-dir <目录>]
```

## 表从哪来（装载规则）

默认从当前目录向上最多 8 级找 `examples/paradigm/`、`examples/between/`、`examples/property/`；给了 `--examples-dir <目录>` 就只在指定目录下找（兼容 `<目录>/examples/...` 与 `<目录>/...` 两种写法），不再向上搜索：

- 找到文件就读文件，报告「装载」步写明 `文件 <路径>`；
- 找不到回落到内置快照，报告写 `内置快照（当前目录向上未找到表目录）`，`--examples-dir` 下找不到时写「`--examples-dir` 下未找到表目录」并回落。

想让命令读你自己的表：在能向上找到 `examples/paradigm/<id>.yaml`（范式）、`examples/between/<源>--<目标>.yaml`（映射）、`examples/property/standard.yaml`（标准属性）的目录里跑，或用 `--examples-dir <目录>` 指到表目录；否则它用内置的。

内置范式三个：`qtcloud-meta-cli-category`、`qtcloud-code-cli`、`qtcloud-work-cli`。内置映射三对首尾相接成圈：`qtcloud-code-cli--qtcloud-work-cli`、`qtcloud-work-cli--qtcloud-meta-cli-category`、`qtcloud-meta-cli-category--qtcloud-code-cli`。

## `paradigm within <范式>`

问：这份范式表立不立得住、能不能复合出新关系。

- 参数：`<范式>` 是范式标识符（即 `examples/paradigm/<标识>.yaml` 的文件名）。
- 报告结构：`装载`（对象清单）→ `分析`（范式定律、结构公理、领域公理三组；复合与派生）→ `关系清单` → `结论`。
- 结构公理只对关系种类 `Subsumption`、`Parthood`、`Causation`、`Opposition` 发布；领域公理目前只支持 `cardinality` 的 `min: N`。
- 边（边两端）必须在 `concepts` 里，缺失按错误返回。
- `--strict`：三组公理 `failed` 之和 > 0 时报告先输出、再报「严格模式：有 N 条公理失败」，退出码 1。
- 范式未注册、本体解析失败、文件读不到：错误，退出码 1。

范式 YAML 最小形状：

```yaml
name: <本体名>              # 必填，进报告标题
source: "<数据来源>"         # 可选
concepts:
  - { name: Report, label: { zh: 报告 } }
edges:
  - { from: Report, to: Step, kind: HasTrace }
axioms:
  - id: ax-report-has-trace
    description: "报告必须有过程轨迹"
    type: cardinality
    target: Report
    relation: HasTrace
    constraint: "min: 1"
```

## `paradigm between <源范式> <目标范式>`

问：两边的说法翻得通吗、缺什么规则。

五步：选定范式 → 映射翻译 → 冲突检查 → 规则缺失 → 输出结论。

- 映射表按 `<源>--<目标>` 键找 `examples/between/<源>--<目标>.yaml`；表里只放 `mappings`（`from` / `to`）与 `conflicts`。
- 没有表，或某条 `from` 的 `to` 为空：停在第 4 步生成 change_request（`cr-map-<源本体 name>-<目标本体 name>`），报告点名该补的映射表文件；**这不算错误，退出码 0**。补完表再跑即接上。
- 冲突检查只认 `type: true_conflict`；命中写「按既往裁决处理：<resolution>」；其它类型忽略。
- 任一端未注册：先输出「未注册，停」报告，再退出码 1。
- 没有 `--strict`（缺规则是等人补，不是失败）。

```bash
qtcloud-meta paradigm between qtcloud-code-cli qtcloud-work-cli
```

```text
# 范式间报告：QtcloudCodeCli → QtcloudWorkCli
- 1 选定范式：…
- 2 映射翻译：查到 6 条规则
- 3 冲突检查：无 true_conflict 记录，按主文档继续
- 5 输出结论：6 条断言翻到「QtcloudWorkCli」
- 结论：ContractConfig → Artifact；…
```

## `property calibrate <YAML...>`

问：写完或改完一张表，字段用法合不合标准。

- 标准属性表：`examples/property/standard.yaml`（文件优先、内置快照保底）。标准表先自检（不为空、属性名不重复、`category` 是英文机器名、`type` 是 OpenAPI 类型 `string` / `number` / `integer` / `boolean` / `array` / `object`、`pattern` 编译得过、`enum` 非空），自检不过拒绝校准。
- 校准：逐文件逐键走查（嵌套键、数组带 `[下标]` 路径都会走到）；键名与标准属性同名才算命中；值校验目前只对 `type: string` 做 `enum` / `pattern` / `format: uuid` / 必须为字符串，其它类型不误报。
- 标准外的字段进「待收录」清单；标准表自身被跳过。
- `--strict`：`failed > 0` 时报告先输出、再报「严格模式：有 N 处属性校准失败」，退出码 1；待收录不转非零。

## 通用开关与错误

| 开关 | 适用 | 语义 |
|---|---|---|
| `--format md|json` | 三条 | 默认 `md`；只认 `md` / `json`，其它值报错退出 1 |
| `--out <路径>` | 三条 | 报告写入文件、不打 stdout；写失败退出 1 |
| `--strict` | `within`、`calibrate` | 有失败先输出报告再非零退出；`between` 没有 |
| `--examples-dir <目录>` | 三条 | 只在指定目录下找表（不向上搜索）；找不到回落内置快照并在报告注明 |

- 不合规 / 失败是报告事实，默认退出码 0；命令错误（文件读不到、解析失败、未注册范式、标准自检不过、未知输出格式）退出码 1。
- 错误向 stderr 打 `错误：…`。
- JSON 报告与 Markdown 同源：顶层有 `category`、`trace`、`results`、`relations`、`conclusion`（范式间缺规则时有 `pending`）。

## 事实源

`docs/api-references/cli.md` 第 4–6、12–14 节；现场以 `qtcloud-meta paradigm <子命令> --help` 与 `qtcloud-meta property calibrate --help` 为准。
