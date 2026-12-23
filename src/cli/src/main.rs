//! qtcloud-meta CLI 入口。参数解析在这一层，范式分析的实现在库里。

use clap::{Parser, Subcommand};
use qtcloud_meta_cli::paradigm::{between, ontology, property, within};
use qtcloud_meta_cli::{golden, golden_create, ontology_read, ontology_update, whoami};
use std::path::PathBuf;

#[derive(Parser)]
#[command(name = "qtcloud-meta", about = "量潮元数据 CLI")]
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
    /// 黄金记录：校验本地黄金记录或提交到 provider
    Golden {
        #[command(subcommand)]
        sub: GoldenCommands,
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
    /// 本体写入：把本地本体 YAML 原文按 slug 整份 PUT 到 provider /ontology/{slug}（带身份云令牌）
    Update {
        /// 要写入的本体 YAML 文件原文
        #[arg(value_name = "FILE", required = true)]
        file: PathBuf,
    },
    /// 本体列表：GET provider /ontology，原样打印返回内容
    List,
    /// 本体读取：GET provider /ontology/{slug}，打印原文
    Get {
        /// 本体 slug（如 category / ontology / golden）
        #[arg(value_name = "SLUG", required = true)]
        slug: String,
    },
}

#[derive(Subcommand, Debug)]
enum GoldenCommands {
    /// 黄金记录提交：把待判数据按实体 slug 逐条 POST 到 provider /golden/{slug}（带身份云令牌）
    Create {
        /// 待判数据 JSON 文件（对象或数组）或包含 .json 的目录
        #[arg(value_name = "FILE", required = true)]
        files: Vec<PathBuf>,
        /// 实体本体 slug（必填，如 category / ontology / golden）
        #[arg(long)]
        entity: Option<String>,
    },
    /// 黄金记录校验：按本体逐项核本地黄金记录 JSON（不提交）
    Validate {
        /// 黄金记录 JSON 文件（对象或数组）或包含 .json 的目录
        #[arg(value_name = "FILE", required = true)]
        files: Vec<PathBuf>,
        /// 本体 YAML 文件，缺省 examples/ontology/category.yaml
        #[arg(long)]
        ontology: Option<PathBuf>,
        /// 输出格式：md 或 json
        #[arg(long, default_value = "md")]
        format: String,
        /// 输出文件路径，缺省打印到 stdout
        #[arg(long)]
        out: Option<PathBuf>,
        /// 严格模式：任一条黄金记录不合规即非零退出
        #[arg(long)]
        strict: bool,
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
            } => {
                let options = within::Options {
                    format,
                    out,
                    strict,
                };
                finish(within::run(&paradigm, &options))
            }
            ParadigmCommands::Between {
                from,
                to,
                format,
                out,
            } => {
                let options = between::Options { format, out };
                finish(between::run(&from, &to, &options))
            }
        },
        Commands::Property { sub } => match sub {
            PropertyCommands::Calibrate {
                files,
                format,
                out,
                strict,
            } => {
                let options = property::Options {
                    format,
                    out,
                    strict,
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
            OntologyCommands::Update { file } => finish(ontology_update::run(&file)),
            OntologyCommands::List => finish(ontology_read::list()),
            OntologyCommands::Get { slug } => finish(ontology_read::get(&slug)),
        },
        Commands::Golden { sub } => match sub {
            GoldenCommands::Create { files, entity } => {
                finish(golden_create::run(&files, entity.as_deref()))
            }
            GoldenCommands::Validate {
                files,
                ontology,
                format,
                out,
                strict,
            } => {
                let options = golden::Options {
                    ontology,
                    format,
                    out,
                    strict,
                };
                finish(golden::run(&files, &options))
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
