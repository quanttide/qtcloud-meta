# 用户技能（assets/skills）

`qtcloud-meta` 的配套 agent 技能，只覆盖命令行用户面。当前版本 `skills/v0.1.0-alpha.1`，变更见同目录 [`CHANGELOG.md`](CHANGELOG.md)。

## 技能

| 技能 | 对应端位 | 管什么 |
|---|---|---|
| [`qtcloud-meta/`](qtcloud-meta/SKILL.md) | cli（命令 `qtcloud-meta`） | 查域与本体、校验/写入本体、校验/提交黄金记录、范式内/范式间/属性校准报告、账号查询 |

每个技能由 `SKILL.md`（口径与流程）和 `references/`（按需加载的细则）组成；agent 先读 `SKILL.md`，需要细节再看 `references/`。

## 用法

技能不随 CLI 二进制分发，以本仓 `assets/skills/` 为正本：

- 命令行：`cargo install qtcloud-meta-cli`，装完得到 `qtcloud-meta`
- 系统公共目录（Zed 等共用）：把技能目录放到 `~/.agents/skills/qtcloud-meta/`
- Hermes：推荐直接扫描公共目录——在 `~/.hermes/config.yaml` 的 `skills` 节加（同名技能本地 `~/.hermes/skills/` 优先、会遮蔽公共目录版本，要让公共目录生效就先移走本地同名副本）：

  ```yaml
  skills:
    external_dirs:
      - ~/.agents/skills
  ```

  也可不配公共目录，直接把技能目录复制到 `~/.hermes/skills/knowledge-work/qtcloud-meta/`。

## 边界

- 只做用户功能：`qtcloud-meta` 命令行能做的事——本体、黄金记录、分析报告、账号查询。
- 不做开发者/维护者面：发版、标签、CHANGELOG/路线图维护、网关登记、云资源清单、provider 内部子命令与对象存储直连都不进技能（这些走仓内文档与维护者流程）。
- 写口要身份云令牌；本技能不替用户签发令牌，也不直连存储或手写 REST。

## 版本与发布

- 技能按 `skills/v*` 打标签，版本小节记在本目录 `CHANGELOG.md`，标题带 `skills/` 前缀、与标签同号。
- 技能口径跟随 CLI 当前版本（本版按 `0.1.1-beta.1` 的领域隔离写：`meta` / `pay` 两域、`--domain`、`domain + slug` 定位本体）。CLI 命令面或字段变了，同轮更新技能并记 CHANGELOG。
- 技能正文只留判断与流程；细则、错误表、字段规则放 `references/`，避免单文件过长。
