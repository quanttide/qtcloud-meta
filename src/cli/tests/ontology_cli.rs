//! 本体校验子命令的进程级测试：合规模本退出码 0，`--strict` 不合规退出码 1。

use std::path::PathBuf;
use std::process::Command;

fn binary() -> Command {
    let mut command = Command::new(env!("CARGO_BIN_EXE_qtcloud-meta"));
    command.current_dir(env!("CARGO_MANIFEST_DIR"));
    command
}

fn temp_file(name: &str, content: &str) -> PathBuf {
    let path = std::env::temp_dir().join(format!(
        "qtcloud-meta-ontology-{}-{name}",
        std::process::id()
    ));
    std::fs::write(&path, content).expect("应能写临时本体文件");
    path
}

#[test]
fn 合规本体校验退出码为零且json含解析结果() {
    let output = binary()
        .args([
            "ontology",
            "validate",
            "examples/ontology/category.yaml",
            "--format",
            "json",
        ])
        .output()
        .expect("应能启动 qtcloud-meta");
    assert!(output.status.success(), "合规模本应退出 0");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("\"validated\""));
    assert!(stdout.contains("\"valid\": true"));
    assert!(stdout.contains("\"domain\": \"meta\""));
    assert!(stdout.contains("\"slug\": \"category\""));
    assert!(stdout.contains("\"entity\": \"范畴\""));
    assert!(stdout.contains("\"id_prefix\": \"MDM-F-\""));
    assert!(stdout.contains("\"by\": \"name\""));
}

#[test]
fn 多份本体与本体目录校验全部合规() {
    let explicit = binary()
        .args([
            "ontology",
            "validate",
            "examples/ontology/category.yaml",
            "examples/ontology/ontology.yaml",
            "examples/ontology/golden.yaml",
            "--format",
            "json",
        ])
        .output()
        .expect("应能启动 qtcloud-meta");
    assert!(explicit.status.success());
    let stdout = String::from_utf8_lossy(&explicit.stdout);
    assert!(stdout.contains("\"files\": 3"), "{stdout}");
    assert!(stdout.contains("\"passed\": 3"), "{stdout}");

    let directory = binary()
        .args([
            "ontology",
            "validate",
            "examples/ontology",
            "--format",
            "json",
        ])
        .output()
        .expect("应能启动 qtcloud-meta");
    assert!(directory.status.success());
    let stdout = String::from_utf8_lossy(&directory.stdout);
    assert!(stdout.contains("\"files\": 3"), "{stdout}");
    assert!(stdout.contains("\"failed\": 0"), "{stdout}");
    assert!(stdout.contains("\"slug\": \"golden\""), "{stdout}");
    assert!(stdout.contains("\"domain\": \"meta\""), "{stdout}");
    assert!(stdout.contains("\"id_prefix\": \"MDM-G-\""), "{stdout}");
}

#[test]
fn 严格模式不合规退出码为一并报出规则字段() {
    let content = std::fs::read_to_string(
        PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("examples/ontology/category.yaml"),
    )
    .expect("应能读合规模本")
    .replace(
        "name:  {type: string, required: true, unique: true}",
        "name:  {type: string, required: true}",
    );
    let path = temp_file("invalid.yaml", &content);
    let output = binary()
        .args([
            "ontology",
            "validate",
            path.to_str().expect("路径应为 UTF-8"),
            "--strict",
        ])
        .output()
        .expect("应能启动 qtcloud-meta");
    let _ = std::fs::remove_file(&path);
    assert_eq!(output.status.code(), Some(1), "不合规且 --strict 应退出 1");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("不合规"));
    assert!(stdout.contains("[identity.by]"));
    assert!(stdout.contains("unique: true"));
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("严格模式：有 1 份本体不合规"));
}

#[test]
fn domain缺失或格式错即不合规且strict退出非零() {
    let sample = std::fs::read_to_string(
        PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("examples/ontology/category.yaml"),
    )
    .expect("应能读合规模本");

    let missing = temp_file("domain-missing.yaml", &sample.replace("domain: meta\n", ""));
    let output = binary()
        .args([
            "ontology",
            "validate",
            missing.to_str().expect("路径应为 UTF-8"),
            "--format",
            "json",
            "--strict",
        ])
        .output()
        .expect("应能启动 qtcloud-meta");
    let _ = std::fs::remove_file(&missing);
    assert_eq!(output.status.code(), Some(1), "缺 domain 应不合规");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("\"rule\": \"domain\""), "{stdout}");
    assert!(stdout.contains("缺失：应声明 domain"), "{stdout}");

    let bad = temp_file(
        "domain-bad.yaml",
        &sample.replace("domain: meta", "domain: Meta"),
    );
    let output = binary()
        .args([
            "ontology",
            "validate",
            bad.to_str().expect("路径应为 UTF-8"),
            "--strict",
        ])
        .output()
        .expect("应能启动 qtcloud-meta");
    let _ = std::fs::remove_file(&bad);
    assert_eq!(output.status.code(), Some(1), "domain 格式错应不合规");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("[domain] domain"), "{stdout}");
    assert!(stdout.contains("[a-z][a-z0-9-]*"), "{stdout}");
}

#[test]
fn 不合规不加严格模式仍退出零() {
    let content = std::fs::read_to_string(
        PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("examples/ontology/category.yaml"),
    )
    .expect("应能读合规模本")
    .replace("entity: 范畴\n", "");
    let path = temp_file("entity.yaml", &content);
    let output = binary()
        .args([
            "ontology",
            "validate",
            path.to_str().expect("路径应为 UTF-8"),
        ])
        .output()
        .expect("应能启动 qtcloud-meta");
    let _ = std::fs::remove_file(&path);
    assert_eq!(output.status.code(), Some(0), "不加 --strict 时应退出 0");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("[entity] entity"));
    assert!(stdout.contains("必填"));
}
