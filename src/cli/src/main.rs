//! qtcloud-meta CLI 入口。参数解析在这一层，范式分析的实现在库里。

use clap::{Parser, Subcommand};
use qtcloud_meta_cli::paradigm::{between, ontology, property, within};
use qtcloud_meta_cli::{
    golden, golden_create, golden_read, mapping_read, ontology_read, ontology_update,
    quarantine_read, whoami,
};
use std::path::PathBuf;

#[derive(Parser)]
#[command(name = "qtcloud-meta", version, about = "量潮元数据 CLI")]
struct Cli {
    #[command(subcommand)]
    command: Commands,
}

#[derive(Subcommand)]
enum Commands {
    /// 范式分析
    Paradigm {
        #[command(subcommand)]
        sub: ParadigmCommands,
    },
    /// 属性校准
    Property {
        #[command(subcommand)]
        sub: PropertyCommands,
    },
    /// 本体：校验本地本体、写入或读取 provider 本体
    Ontology {
        #[command(subcommand)]
        sub: OntologyCommands,
    },
    /// 黄金记录：校验本地待判数据/黄金记录、提交或读取 provider 黄金记录
    Golden {
        #[command(subcommand)]
        sub: GoldenCommands,
    },
    /// 映射：读取 provider 里某来源的映射
    Mapping {
        #[command(subcommand)]
        sub: MappingCommands,
    },
    /// 隔离区：查看 provider 某域的隔离对象
    Quarantine {
        #[command(subcommand)]
        sub: QuarantineCommands,
    },
    /// 账号查询：从共享凭据取令牌查身份云 /me
    Whoami,
}

#[derive(Subcommand)]
enum ParadigmCommands {
    /// 范式内分析：装载 → 分析 → 返回
    Within {
        /// 范式标识符
        paradigm: String,
        /// 输出格式：md 或 json
        #[arg(long, default_value = "md")]
        format: String,
        /// 输出文件路径，缺省打印到 stdout
        #[arg(long)]
        out: Option<PathBuf>,
        /// 严格模式：任一公理失败即非零退出
        #[arg(long)]
        strict: bool,
        /// 可选表目录：给后只在 <DIR>/examples/... 或 <DIR>/... 下找，不向上搜索
        #[arg(long)]
        examples_dir: Option<PathBuf>,
    },
    /// 范式间分析：选定 → 映射 → 冲突 → 缺失 → 结论
    Between {
        /// 源范式标识符
        from: String,
        /// 目标范式标识符
        to: String,
        /// 输出格式：md 或 json
        #[arg(long, default_value = "md")]
        format: String,
        /// 输出文件路径，缺省打印到 stdout
        #[arg(long)]
        out: Option<PathBuf>,
        /// 可选表目录：给后只在 <DIR>/examples/... 或 <DIR>/... 下找，不向上搜索
        #[arg(long)]
        examples_dir: Option<PathBuf>,
    },
}

#[derive(Subcommand, Debug)]
enum PropertyCommands {
    /// 属性校准：字段用法对着标准属性表逐条核
    Calibrate {
        /// 要校准的 YAML 文件
        #[arg(value_name = "FILE", required = true)]
        files: Vec<PathBuf>,
        /// 输出格式：md 或 json
        #[arg(long, default_value = "md")]
        format: String,
        /// 输出文件路径，缺省打印到 stdout
        #[arg(long)]
        out: Option<PathBuf>,
        /// 严格模式：任一属性校验失败即非零退出
        #[arg(long)]
        strict: bool,
        /// 可选表目录：给后只在 <DIR>/examples/... 或 <DIR>/... 下找，不向上搜索
        #[arg(long)]
        examples_dir: Option<PathBuf>,
    },
}

#[derive(Subcommand, Debug)]
enum OntologyCommands {
    /// 本体校验：按 provider 规格第 4 节的本体子集规则逐项核一份本体 YAML
    Validate {
        /// 要校验的本体 YAML 文件
        #[arg(value_name = "FILE", required = true)]
        files: Vec<PathBuf>,
        /// 输出格式：md 或 json
        #[arg(long, default_value = "md")]
        format: String,
        /// 输出文件路径，缺省打印到 stdout
        #[arg(long)]
        out: Option<PathBuf>,
        /// 严格模式：任一本体不合规即非零退出
        #[arg(long)]
        strict: bool,
    },
    /// 本体写入：本地校验后把本体 YAML 原文按文件内 domain + slug 整份 PUT 到 provider
    /// /domains/{domain}/ontology/{slug}（带身份云令牌）；--domain 可省，给了且与文件不一致本地报错
    Update {
        /// 要写入的本体 YAML 文件原文
        #[arg(value_name = "FILE", required = true)]
        file: PathBuf,
        /// 可选域校验：给了须与文件内 domain 一致（如 meta）
        #[arg(long)]
        domain: Option<String>,
        /// 只做本地校验与路由预演，不取令牌、不发请求
        #[arg(long)]
        dry_run: bool,
    },
    /// 本体列表：GET provider /domains（全部域）或 GET /domains/{domain}/ontology（该域），原样打印返回内容
    List {
        /// 可选域：不给列全部域，给了只列该域本体（如 meta / pay）
        #[arg(long)]
        domain: Option<String>,
    },
    /// 本体读取：GET provider /domains/{domain}/ontology/{slug}，打印原文
    Get {
        /// 本体 slug（域内唯一，如 category / ontology / golden）
        #[arg(value_name = "SLUG", required = true)]
        slug: String,
        /// 域（必填，如 meta / pay）
        #[arg(long)]
        domain: Option<String>,
    },
}

#[derive(Subcommand, Debug)]
enum GoldenCommands {
    /// 黄金记录提交：把待判数据按域与实体 slug 逐条 POST 到 provider /domains/{domain}/golden/{slug}（带身份云令牌）
    Create {
        /// 待判数据 JSON 文件（对象或数组）或包含 .json 的目录
        #[arg(value_name = "FILE", required = true)]
        files: Vec<PathBuf>,
        /// 实体本体 slug（必填，如 category / ontology / golden）
        #[arg(long)]
        entity: Option<String>,
        /// 域（必填，如 meta / pay）
        #[arg(long)]
        domain: Option<String>,
    },
    /// 校验本地文件：默认校成型黄金记录，加 --pending 校待判数据外壳（均不提交）
    Validate {
        /// 黄金记录或待判数据 JSON 文件（对象或数组）或包含 .json 的目录
        #[arg(value_name = "FILE", required = true)]
        files: Vec<PathBuf>,
        /// 本体 YAML 文件，缺省 examples/ontology/category.yaml（与 --domain/--entity 二选一）
        #[arg(long)]
        ontology: Option<PathBuf>,
        /// 按待判数据外壳（source_sys/source_id/data）校验，不校成型黄金记录
        #[arg(long)]
        pending: bool,
        /// 从 provider 取该域该实体本体当规则（需与 --entity 同给）
        #[arg(long)]
        domain: Option<String>,
        /// 从 provider 取该实体本体当规则（需与 --domain 同给）
        #[arg(long)]
        entity: Option<String>,
        /// 输出格式：md 或 json
        #[arg(long, default_value = "md")]
        format: String,
        /// 输出文件路径，缺省打印到 stdout
        #[arg(long)]
        out: Option<PathBuf>,
        /// 严格模式：任一条不合规即非零退出
        #[arg(long)]
        strict: bool,
    },
    /// 黄金记录列举：GET provider /domains/{domain}/golden/{slug}（可 ?limit=）
    List {
        /// 实体本体 slug（必填）
        #[arg(long)]
        entity: Option<String>,
        /// 域（必填，如 meta / pay）
        #[arg(long)]
        domain: Option<String>,
        /// 截断条数（正整数）
        #[arg(long)]
        limit: Option<usize>,
    },
    /// 黄金记录读取：GET provider /domains/{domain}/golden/{slug}/{mdm_id}
    Get {
        /// 黄金记录锚点（形如 MDM-F-000001）
        #[arg(value_name = "MDM_ID", required = true)]
        mdm_id: String,
        /// 实体本体 slug（必填）
        #[arg(long)]
        entity: Option<String>,
        /// 域（必填，如 meta / pay）
        #[arg(long)]
        domain: Option<String>,
    },
    /// 倒排索引读取：GET provider /domains/{domain}/golden/{slug}/index
    Index {
        /// 实体本体 slug（必填）
        #[arg(long)]
        entity: Option<String>,
        /// 域（必填，如 meta / pay）
        #[arg(long)]
        domain: Option<String>,
    },
}

#[derive(Subcommand, Debug)]
enum MappingCommands {
    /// 映射读取：GET provider /domains/{domain}/mapping/{source_sys}/{source_id}
    Get {
        /// 来源系统（仅允许 [A-Za-z0-9_-]+）
        #[arg(value_name = "SOURCE_SYS", required = true)]
        source_sys: String,
        /// 来源 ID（仅允许 [A-Za-z0-9_-]+）
        #[arg(value_name = "SOURCE_ID", required = true)]
        source_id: String,
        /// 域（必填，如 meta / pay）
        #[arg(long)]
        domain: Option<String>,
    },
}

#[derive(Subcommand, Debug)]
enum QuarantineCommands {
    /// 隔离区列举：GET provider /domains/{domain}/quarantine
    List {
        /// 域（必填，如 meta / pay）
        #[arg(long)]
        domain: Option<String>,
    },
    /// 隔离对象读取：GET provider /domains/{domain}/quarantine/{name}
    Get {
        /// 隔离对象名（以 .json 结尾）
        #[arg(value_name = "NAME", required = true)]
        name: String,
        /// 域（必填，如 meta / pay）
        #[arg(long)]
        domain: Option<String>,
    },
}

fn main() -> std::process::ExitCode {
    let cli = Cli::parse();
    match cli.command {
        Commands::Paradigm { sub } => match sub {
            ParadigmCommands::Within {
                paradigm,
                format,
                out,
                strict,
                examples_dir,
            } => {
                let options = within::Options {
                    format,
                    out,
                    strict,
                    examples_dir,
                };
                finish(within::run(&paradigm, &options))
            }
            ParadigmCommands::Between {
                from,
                to,
                format,
                out,
                examples_dir,
            } => {
                let options = between::Options {
                    format,
                    out,
                    examples_dir,
                };
                finish(between::run(&from, &to, &options))
            }
        },
        Commands::Property { sub } => match sub {
            PropertyCommands::Calibrate {
                files,
                format,
                out,
                strict,
                examples_dir,
            } => {
                let options = property::Options {
                    format,
                    out,
                    strict,
                    examples_dir,
                };
                finish(property::run(&files, &options))
            }
        },
        Commands::Ontology { sub } => match sub {
            OntologyCommands::Validate {
                files,
                format,
                out,
                strict,
            } => {
                let options = ontology::Options {
                    format,
                    out,
                    strict,
                };
                finish(ontology::run(&files, &options))
            }
            OntologyCommands::Update {
                file,
                domain,
                dry_run,
            } => finish(ontology_update::run(&file, domain.as_deref(), dry_run)),
            OntologyCommands::List { domain } => finish(ontology_read::list(domain.as_deref())),
            OntologyCommands::Get { slug, domain } => {
                finish(ontology_read::get(&slug, domain.as_deref()))
            }
        },
        Commands::Golden { sub } => match sub {
            GoldenCommands::Create {
                files,
                entity,
                domain,
            } => finish(golden_create::run(
                &files,
                entity.as_deref(),
                domain.as_deref(),
            )),
            GoldenCommands::Validate {
                files,
                ontology,
                pending,
                domain,
                entity,
                format,
                out,
                strict,
            } => {
                let options = golden::Options {
                    ontology,
                    pending,
                    domain,
                    entity,
                    format,
                    out,
                    strict,
                };
                finish(golden::run(&files, &options))
            }
            GoldenCommands::List {
                entity,
                domain,
                limit,
            } => finish(golden_read::list(
                entity.as_deref(),
                domain.as_deref(),
                limit,
            )),
            GoldenCommands::Get {
                mdm_id,
                entity,
                domain,
            } => finish(golden_read::get(
                &mdm_id,
                entity.as_deref(),
                domain.as_deref(),
            )),
            GoldenCommands::Index { entity, domain } => {
                finish(golden_read::index(entity.as_deref(), domain.as_deref()))
            }
        },
        Commands::Mapping { sub } => match sub {
            MappingCommands::Get {
                source_sys,
                source_id,
                domain,
            } => finish(mapping_read::get(
                &source_sys,
                &source_id,
                domain.as_deref(),
            )),
        },
        Commands::Quarantine { sub } => match sub {
            QuarantineCommands::List { domain } => finish(quarantine_read::list(domain.as_deref())),
            QuarantineCommands::Get { name, domain } => {
                finish(quarantine_read::get(&name, domain.as_deref()))
            }
        },
        Commands::Whoami => finish(whoami::run()),
    }
}

/// 成功返回 0，失败打印错误返回 1。
fn finish(result: Result<(), String>) -> std::process::ExitCode {
    match result {
        Ok(()) => std::process::ExitCode::SUCCESS,
        Err(message) => {
            eprintln!("错误：{message}");
            std::process::ExitCode::FAILURE
        }
    }
}
