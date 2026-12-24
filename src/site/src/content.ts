/**
 * 量潮元云产品站的唯一内容源。主题：形式化智能。
 * 所有事实取自本仓与本域文档，改动前先改文档：
 * - docs/index.md（现行方案：主数据与配套本体）
 * - docs/user-guide/index.md（事实基础视角：可信、读取、边界）
 * - docs/dev-guide/provider.md、docs/api-references/provider.md（主数据与本体整合规格｜已实现 0.1.1-alpha.1）
 * - src/cli/README.md、src/cli/docs/index.md（命令与用法）
 * - src/lite/README.md、docs/api-references/lite.md（网页版只读展示）
 * - 主题语句出处：quanttide-meta 案例集 docs/essay/metaphysics/index.md 结论一节
 *   （「结构能力是智能的瓶颈，而不是拟合能力」；「知道自己局限、能反思自身结构的系统，
 *   才是真正的形式化智能」）
 */

export const hero = {
  eyebrow: 'FORMALIZED INTELLIGENCE',
  titleLead: '把判断写进结构，',
  titleAccent: '让事实可以验证。',
  sub: '量潮元云 · 形式化智能的事实基础',
  lead: '大模型是概率化的智能：写得快，但同一个东西在几处叫法不同、口径不同。形式化智能做的是另一半——把「什么算一致」写成结构（本体、主数据、规则写死），同一份资料跑一百次结果一样；判断由读报告的人做。',
  cta: '查看仓库与文档',
  ctaNote: '安装命令',
}

export interface Pain {
  title: string
  note: string
}

export const pains: Pain[] = [
  {
    title: 'AI 写得越快，质量越兜不住',
    note: '快速产生的 AI 产出冲垮了原来的质量控制——每次对话都重新开始，昨天定过的名字、写法它不记得。',
  },
  {
    title: '智能体没有事实基础，只能猜',
    note: '事实散在多处、各处版本不同：看不懂（同一含义多个名字）、看不全（读不到一份权威事实）、看不准（把未处理或已被拒的对象当成事实）。',
  },
  {
    title: '同一个东西，两个名字',
    note: '同一实体在两份表里两个口径，同一字段在两处两种写法——越攒越多，越难统一。',
  },
  {
    title: '说不清凭什么可信',
    note: '一条数据凭什么算权威？没有准入层就没人能回答：它按什么规则进来、来自哪里、被谁拒过。',
  },
]

export interface Capability {
  tag: string
  title: string
  note: string
  source: string
}

export const capabilities: Capability[] = [
  {
    tag: '本体 · 语义面',
    title: '本体定结构与约束',
    note: '一份本体文件同时承载实体概念、识别规则与属性约束；处理函数只读它，识别与校验读同一份——语义只有一个来源。',
    source: 'docs/dev-guide/provider.md',
  },
  {
    tag: '主数据 · 事实面',
    title: '主数据存权威事实',
    note: '黄金记录是权威事实，MDM_ID 是稳定符号锚点，映射把外部符号对齐进来，倒排索引按识别字段查锚点，隔离区收住被拒的对象。',
    source: 'docs/user-guide/index.md',
  },
  {
    tag: '六道关口',
    title: '只有过关的才成为事实',
    note: '校验、识别、合并、隔离、幂等、溯源：六道都可检查，全部落在对象与本体上，不落在人的印象里。',
    source: 'docs/user-guide/index.md、docs/dev-guide/provider.md',
  },
  {
    tag: 'LOCAL · DETERMINISTIC',
    title: '规则写死，不调模型',
    note: '它不是又一个 AI——规则全写死在程序里，同一份资料跑一百次结果一样。只读、只出报告，裁决由读报告的人做。',
    source: 'src/cli/docs/index.md',
  },
  {
    tag: '域 · 多朵云并行',
    title: '一个域一套口径，slug 只在域内唯一',
    note: '0.1.1 起，对象键与接口路径的首段是域（domain）——同一套准入层承接多朵云：元云自己 meta、支付云 pay；同名 slug 在不同域互不相撞。',
    source: 'docs/dev-guide/provider.md 第 3 节',
  },
  {
    tag: '报告 · 已上线',
    title: '命令行出三份报告',
    note: '范式内查本体立不立得住，范式间查两边说法翻不翻得通，属性校准查字段写没写对——都只读本地表、只出报告。',
    source: 'src/cli/README.md、src/cli/docs/user-guide/index.md',
  },
]

export interface Tier {
  level: string
  name: string
  note: string
}

export const tiers: Tier[] = [
  {
    level: 'L3',
    name: '范式层',
    note: '管理不同方法论的本体如何共存、映射与切换；已上线的是命令行侧的三条分析命令（范式内、范式间、属性校准），与主数据线并行，不新增服务端接口。',
  },
  {
    level: 'L2',
    name: '配套本体',
    note: '定义事实按什么语义成立——实体概念、识别规则、属性约束；本体按 domain + slug 定位（0.1.1 起领域隔离），本体文件人工维护、处理函数只读。',
  },
  {
    level: 'L1',
    name: '主数据层',
    note: '存权威事实：黄金记录、源 ID 映射、倒排索引、计数器与投递区、隔离区，全部是对象存储里的对象——按域分键（0.1.1 起），文件即存储，不引入数据库与查询接口。',
  },
]

export interface StatusItem {
  state: 'done' | 'plan' | 'deferred' | 'design'
  label: string
  title: string
  note: string
}

export const statuses: StatusItem[] = [
  {
    state: 'done',
    label: '已上线',
    title: '服务端与领域隔离的读写面',
    note: 'provider 0.1.1-alpha.1：领域（domain）隔离，对象键与接口路径首段是域——已入 meta（元云自己）与 pay（支付云）两域；读面公开 GET /domains 与 /domains/{domain}/…，写面两条要身份云令牌；标准范畴 /categories 是元云元数据，不属任何域。',
  },
  {
    state: 'done',
    label: '已实现并发布',
    title: '命令行与网页版只读站',
    note: '命令行 0.1.1-alpha.1：本体校验/读写、黄金记录校验/提交（按 --domain 与 --entity 定路径）、账号查询与三条分析命令；lite 是网页版只读站 https://lite.meta.cloud.quanttide.com，数据从 /categories 接口读（元云元数据、不属域）。',
  },
  {
    state: 'done',
    label: '已实现并发布',
    title: '主数据 + 配套本体（两域）',
    note: 'meta 域三份核心本体（范畴、本体、黄金记录）+ 20 条范畴记录；pay 域九份本体 + 38 条术语 + 3 条商品记录；全部落对象存储，按 {domain}/… 布局，单消费者串行、幂等可重试，异常进隔离区等人工处理。',
  },
  {
    state: 'done',
    label: '已建成，未上线',
    title: '只读工作台 studio',
    note: '三页只读观测面：概览、实例、本体，按域选择（meta / pay）读 {domain}/… 对象键；不做写操作，构建产物尚未上线。',
  },
]

export interface Surface {
  name: string
  kind: string
  state: string
  note: string
  href?: string
}

export const surfaces: Surface[] = [
  {
    name: 'cli',
    kind: '命令行 · Rust',
    state: '已实现',
    note: '形式化智能的执行面：三条分析命令出三份报告，另有本体校验/读写、黄金记录校验/提交与账号查询；写命令按 --domain 指定域。只读表、只出报告。',
    href: 'https://github.com/quanttide/qtcloud-meta/tree/main/src/cli',
  },
  {
    name: 'lite',
    kind: '网页版只读展示 · Vite + React + TS',
    state: '已上线',
    note: '首页 + 标准范畴：两个九宫格 18 格 + Context、Archive，数据从 provider 的 /categories 接口读；只读，不写任何东西。',
    href: 'https://lite.meta.cloud.quanttide.com',
  },
  {
    name: 'studio',
    kind: '工作台 · Flutter Web',
    state: '已建成',
    note: '只读观测面三页：概览、实例、本体；按域选择（meta / pay）读对应域的黄金记录与本体，不做写操作；构建产物未上线。',
    href: 'https://github.com/quanttide/qtcloud-meta/tree/main/src/studio',
  },
]

export const install = {
  installCmd: 'cargo install qtcloud-meta-cli',
  note: '装完就有 qtcloud-meta 命令。表分两层：仓库内 examples/paradigm/、examples/between/ 是正本，装载时从当前目录向上找文件；装完的二进制在别处运行、向上找不到表目录时，回落到内置快照（qtcloud-meta-cli-category、qtcloud-code-cli、qtcloud-work-cli），装完即可用。报告的装载步会注明本次读的是文件还是快照。',
  usage: [
    'qtcloud-meta paradigm within  <范式>            [--format md|json] [--out <路径>] [--strict]',
    'qtcloud-meta paradigm between <源范式> <目标范式> [--format md|json] [--out <路径>]',
    'qtcloud-meta property calibrate <YAML文件...> [--format md|json] [--out <路径>] [--strict]',
  ],
  examples: [
    'qtcloud-meta paradigm within qtcloud-work-cli',
    'qtcloud-meta paradigm between qtcloud-code-cli qtcloud-work-cli',
    'qtcloud-meta property calibrate 你的表.yaml',
  ],
  flags: [
    {
      flag: '--format json',
      note: '默认输出给人看的文本，加这个变成给程序读的 JSON。',
    },
    {
      flag: '--out 文件.md',
      note: '存到文件，不打在屏幕上。',
    },
    {
      flag: '--strict',
      note: '有任何不合格就返回非零退出码，方便配进检查脚本；范式内和属性校准有，范式间缺规则是「等人补」，不算失败，没这个开关。',
    },
  ],
  betweenNote: '范式间配了三条走向，首尾相接成圈：code → work → meta → code。反向没有映射表，会停在第 4 步生成 change_request——报告会指到该补的具体文件（examples/between/<源>--<目标>.yaml），补完复跑即接上：停机位是回路的入口，不是错误。',
}

export const domain = 'meta.cloud.quanttide.com'

export const footer = {
  brand: '© 量潮元云',
  domain,
}
