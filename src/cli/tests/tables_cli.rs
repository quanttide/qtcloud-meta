//! `--examples-dir` 表目录参数测试：只在指定目录读表，不向上搜索。

use std::path::PathBuf;
use std::process::{Command, Output};

fn temp_dir(name: &str) -> PathBuf {
    let dir =
        std::env::temp_dir().join(format!("qtcloud-meta-tables-{}-{name}", std::process::id()));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).expect("应能建临时目录");
    dir
}

fn run(args: &[&str]) -> Output {
    let mut command = Command::new(env!("CARGO_BIN_EXE_qtcloud-meta"));
    command.current_dir(env!("CARGO_MANIFEST_DIR"));
    command.args(args);
    command.output().expect("应能启动 qtcloud-meta")
}

#[test]
fn examples_dir指定目录时优先读该目录下的表() {
    let dir = temp_dir("paradigm");
    let paradigm_dir = dir.join("paradigm");
    std::fs::create_dir_all(&paradigm_dir).expect("应能建 paradigm 子目录");
    let source =
        PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("examples/paradigm/qtcloud-code-cli.yaml");
    std::fs::copy(&source, paradigm_dir.join("qtcloud-code-cli.yaml")).expect("应能复制示例表");
    let dir_arg = dir.to_str().expect("UTF-8");

    let output = run(&[
        "paradigm",
        "within",
        "qtcloud-code-cli",
        "--examples-dir",
        dir_arg,
        "--format",
        "json",
    ]);
    let _ = std::fs::remove_dir_all(&dir);

    assert_eq!(output.status.code(), Some(0), "应能读到指定目录的表");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("qtcloud-code-cli.yaml"), "{stdout}");
    assert!(stdout.contains(dir_arg), "{stdout}");
    assert!(!stdout.contains("内置快照"), "{stdout}");
}

#[test]
fn examples_dir兼容直接给examples目录() {
    for args in [
        vec![
            "paradigm",
            "within",
            "qtcloud-code-cli",
            "--examples-dir",
            "examples",
            "--format",
            "json",
        ],
        vec![
            "paradigm",
            "between",
            "qtcloud-code-cli",
            "qtcloud-work-cli",
            "--examples-dir",
            "examples",
            "--format",
            "json",
        ],
        vec![
            "property",
            "calibrate",
            "examples/ontology/category.yaml",
            "--examples-dir",
            "examples",
            "--format",
            "json",
        ],
    ] {
        let output = run(&args);
        assert_eq!(
            output.status.code(),
            Some(0),
            "{args:?} 应退出 0：{}",
            String::from_utf8_lossy(&output.stderr)
        );
        let stdout = String::from_utf8_lossy(&output.stdout);
        assert!(!stdout.contains("内置快照"), "{args:?}：{stdout}");
    }
}
