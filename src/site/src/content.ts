/**
 * 量潮元云产品站的唯一内容源。
 * 所有事实取自本仓文档，改动前先改文档：
 * - README.md（定位、端位导航）
 * - docs/index.md（三层极简架构与现状）
 * - docs/user-guide/index.md、docs/dev-guide/studio.md（工作台与写入流程）
 * - src/cli/README.md、src/cli/docs/index.md、src/cli/docs/intro/index.md、
 *   src/cli/docs/user-guide/index.md（命令与用法）
 * - src/lite/README.md（小程序只读展示）
 */

export const hero = {
  eyebrow: 'METACOGNITION CLOUD',
  titleLead: '记忆会断，',
  titleAccent: '标准不会。',
  sub: '量潮元云 · 系统的元认知工具',
  lead: '写资料的 AI 没有连续的记忆，写下的资料容易概念不一致。量潮元云把「什么算一致」立成概念体系——范式、范畴、属性，每个概念带着机器可查的判法；再用命令行拿它照系统写下的资料。',
  cta: '查看仓库与文档',
  ctaNote: '安装命令',
}

export interface Pain {
  title: string
  note: string
}

export const pains: Pain[] = [
  {
    title: '昨天定过的名字，今天不记得',
    note: 'AI 帮你写资料，写完就忘——每次对话都是重新开始，昨天定过的名字、写法，它不记得。',
  },
  {
    title: '同一个东西，两个名字',
    note: '资料要长期放在一起：同一个东西在两篇文档里两个名字，同一个字段在两份表里两种写法。',
  },
  {
    title: '越攒越多，越难统一',
    note: '资料攒得越多，这种对不上的地方越多，回头想统一就越难。',
  },
  {
    title: '一次找出 39 处对不上',
    note: '拿它检查我们自己的表，一次找出 39 处对不上——这不是形容词，是实跑的结果。',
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
    tag: 'paradigm within',
    title: '范式内：这份本体立得住吗',
    note: '本体表装进范式做数学校验：对象、关系、公理逐项检查，报告先交代表从哪读的，再列出装进来的对象与校验结论。',
    source: 'src/cli/docs/user-guide/index.md',
  },
  {
    tag: 'paradigm between',
    title: '范式间：两边的说法翻得通吗',
    note: '查范式间映射表，把断言从一个范式翻译到另一个；缺规则不算错误——报告会点名该补哪个文件，补完再跑就接上。',
    source: 'src/cli/docs/index.md、src/cli/README.md',
  },
  {
    tag: 'property calibrate',
    title: '属性校准：字段写对了吗',
    note: '九条标准属性（OpenAPI 风格：type／format／pattern／enum），逐字段核；不合的逐条列出，标准没收的进待收录清单。',
    source: 'src/cli/README.md、src/cli/docs/intro/index.md',
  },
  {
    tag: 'LOCAL · DETERMINISTIC',
    title: '规则写死，不调模型',
    note: '它不是又一个 AI——规则全写死在程序里，同一份资料跑一百次，结果一样。两面都只读表、只出报告，判断由读报告的人做。',
    source: 'src/cli/docs/intro/index.md、src/cli/docs/index.md',
  },
  {
    tag: 'L1 · L2 · L3',
    title: '三层极简架构',
    note: '主数据存事实，本体定结构，范式管共存，LLM 做抽取，人类做确认。一台机器、一个 SQLite 文件，跑通完整链路。',
    source: 'docs/index.md',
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
    note: '管理不同方法论的本体如何共存、映射与切换：每个范式声明自己的本体承诺，范式之间靠函子映射翻译，翻译不了的记入冲突，交人类裁决。',
  },
  {
    level: 'L2',
    name: '本体层',
    note: '定义「世界由什么构成」——实体、属性、关系，用 Turtle/OWL 文件描述，用 SHACL 定义校验规则，本体变更与数据写入时自动检查。',
  },
  {
    level: 'L1',
    name: '主数据层',
    note: '存实际数据实例，每条记录有状态、版本、来源与审批人，可追溯、可审批、可版本化，本地用 SQLite 单文件。写入流程暂缓，仅保留表结构定义。',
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
    label: '已实现并发布',
    title: '范式分析与属性校准',
    note: '范式内（within）、范式间（between）与属性校准（calibrate）已实现，CLI 发布到 crates.io 0.1.0-alpha.4。现有命令不写任何东西。',
  },
  {
    state: 'plan',
    label: '只有方案，尚未实现',
    title: '本体写入（L2）',
    note: '流程已定：非结构化输入 → LLM 抽取 → 对齐本体 → 本体变更（待审批）→ 人类确认 → 写入本体文件。录入命令还没做，人类确认是 LLM 知识库与三层之间的唯一关卡。',
  },
  {
    state: 'deferred',
    label: '暂缓',
    title: '主数据写入（L1）',
    note: 'L1 仅保留表结构定义（实体实例、关系与变更请求），写入流程暂缓。',
  },
  {
    state: 'design',
    label: '设计定稿，未开工',
    title: '工作台 studio',
    note: '三栏骨架（NavigationRail → 清单面板 → 详情区）、侧边导航壳与范畴维护页已定稿：写口只有范畴机读表，报告只读，gallery 正本不代改。',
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
    note: '系统的元认知工具的执行面：三条命令出三份报告——范式内、范式间、属性校准。只读表、只出报告。',
    href: 'https://github.com/quanttide/qtcloud-meta/tree/main/src/cli',
  },
  {
    name: 'lite',
    kind: '微信小程序 · Taro 4 + React + TS',
    state: '只读展示',
    note: '首页 + 标准范畴：两个九宫格 18 格 + Context、Archive，数据摘录自正本《量潮标准范畴》；小程序不写任何东西。',
    href: 'https://github.com/quanttide/qtcloud-meta/tree/main/src/lite',
  },
  {
    name: 'studio',
    kind: '工作台 · Flutter 桌面 + Web',
    state: '规划中',
    note: '侧边导航壳按名词分区（范式 / 范畴 / 属性，设置沉底），范畴维护页是唯一写口，保存写回范畴机读表；不带判法，规则全在 CLI。',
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
