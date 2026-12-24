//! 范式内分析的调用示例：实现全在 `src/paradigm/within.rs`，这里只演示怎么调。
//!
//! 演示用的本体是 `examples/paradigm/qtcloud-meta-cli-category.yaml`——它描述的就是这个工具
//! 自己的结构（范式内、范式间与两者共用的报告骨架，十六个类型作概念，`Has*` 作关系）。
//!
//! 报告结构（`Report` / `Step` / `Results` / `StepStatus`）在两个模块间共用，
//! 见 `src/paradigm/common.rs`；Markdown 与 JSON 两个出口共用同一份报告数据。
//!
//! 对应文档：`docs/user-guide/paradigm/within.md`（报告要说清什么）、
//! `docs/dev-guide/paradigm/within.md`（实现）。
//!
//! 跑法：
//!
//! ```text
//! cargo run --example paradigm_within                     # 打印 Markdown 报告
//! cargo run -- category within qtcloud-meta-cli-category   # 命令行接口，可加 --format json / --out / --strict
//! ```

use qtcloud_meta_cli::paradigm::within::{self, Options};

fn main() {
    let options = Options {
        format: "md".to_string(),
        out: None,
        strict: false,
        examples_dir: None,
    };

    if let Err(message) = within::run("qtcloud-meta-cli-category", &options) {
        eprintln!("错误：{message}");
        std::process::exit(1);
    }
}
