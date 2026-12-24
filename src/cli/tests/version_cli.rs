//! `--version` 子命令测试：不联网。

use std::process::Command;

#[test]
fn version_flag_prints_package_version() {
    let output = Command::new(env!("CARGO_BIN_EXE_qtcloud-meta"))
        .arg("--version")
        .output()
        .expect("应能启动 qtcloud-meta");

    assert_eq!(output.status.code(), Some(0));
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert_eq!(
        stdout.trim(),
        format!("qtcloud-meta {}", env!("CARGO_PKG_VERSION"))
    );
}
