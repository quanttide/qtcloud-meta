//! 黄金记录校验子命令的进程级测试：只读本地文件，禁真实网络。

use std::path::{Path, PathBuf};
use std::process::{Command, Output};

fn binary() -> Command {
    let mut command = Command::new(env!("CARGO_BIN_EXE_qtcloud-meta"));
    command.current_dir(env!("CARGO_MANIFEST_DIR"));
    command
}

fn temp_dir(name: &str) -> PathBuf {
    let dir =
        std::env::temp_dir().join(format!("qtcloud-meta-golden-{}-{name}", std::process::id()));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).expect("应能建临时目录");
    dir
}

fn write(dir: &Path, name: &str, content: &str) -> PathBuf {
    let path = dir.join(name);
    std::fs::write(&path, content).expect("应能写临时文件");
    path
}

fn compliant() -> serde_json::Value {
    serde_json::json!({
        "mdm_id": "MDM-C-000123",
        "credit_code": "91310000MA1KXXXX",
        "name": "某某科技有限公司",
        "cust_type": "企业",
        "phone": "13800000000",
        "sources": [
            {"sys": "crm", "id": "C100", "synced_at": "2026-12-24T10:00:00Z"}
        ],
        "updated_at": "2026-12-24T10:00:00Z"
    })
}

fn run(args: &[&str]) -> Output {
    binary().args(args).output().expect("应能启动 qtcloud-meta")
}

#[test]
fn 合规黄金记录校验退出码为零且json含结果() {
    let dir = temp_dir("ok");
    let path = write(&dir, "MDM-C-000123.json", &compliant().to_string());
    let path_arg = path.to_str().expect("路径应为 UTF-8");
    let output = run(&["golden", "validate", path_arg, "--format", "json"]);
    let _ = std::fs::remove_dir_all(&dir);

    assert_eq!(output.status.code(), Some(0), "合规应退出 0");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("\"golden\""), "{stdout}");
    assert!(stdout.contains("\"valid\": true"), "{stdout}");
    assert!(stdout.contains("MDM-C-000123"), "{stdout}");
}

#[test]
fn 不合规黄金记录逐条报出且strict转非零() {
    let dir = temp_dir("bad");
    let bad = serde_json::json!({
        "mdm_id": "MDM-C-123",
        "credit_code": "91310000MA1KXXXX",
        "cust_type": "政府",
        "phone": "12345",
        "sources": []
    });
    let path = write(&dir, "bad.json", &bad.to_string());
    let path_arg = path.to_str().expect("路径应为 UTF-8");

    let output = run(&["golden", "validate", path_arg]);
    assert_eq!(output.status.code(), Some(0), "不加 --strict 时退出 0");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("[mdm_id] mdm_id"), "{stdout}");
    assert!(stdout.contains("MDM-C-{6位数字}"), "{stdout}");
    assert!(stdout.contains("[required] name"), "{stdout}");
    assert!(stdout.contains("[enum] cust_type"), "{stdout}");
    assert!(stdout.contains("[pattern] phone"), "{stdout}");
    assert!(stdout.contains("[required] sources"), "{stdout}");

    let strict = run(&["golden", "validate", path_arg, "--strict"]);
    let _ = std::fs::remove_dir_all(&dir);
    assert_eq!(strict.status.code(), Some(1), "不合规且 --strict 应退出 1");
    let stderr = String::from_utf8_lossy(&strict.stderr);
    assert!(
        stderr.contains("严格模式：有 1 条黄金记录不合规"),
        "{stderr}"
    );
}

#[test]
fn ontology参数可换本体() {
    let dir = temp_dir("ontology");
    let golden_path = write(&dir, "ok.json", &compliant().to_string());
    let custom = r#"entity: 客户
identity:
  by: credit_code
  on_conflict: quarantine
attributes:
  credit_code: {type: string, required: true, unique: true}
  name:         {type: string, required: true}
  cust_type:    {type: enum, values: [企业, 个人]}
  phone:        {type: string, pattern: "^1[0-9]{10}$"}
  email:        {type: string, required: true}
constraints:
  - "cust_type=企业 时 credit_code 必填"
  - "name 不可为空"
"#;
    let ontology_path = write(&dir, "custom.yaml", custom);
    let golden_arg = golden_path.to_str().expect("路径应为 UTF-8");
    let ontology_arg = ontology_path.to_str().expect("路径应为 UTF-8");

    let default_run = run(&["golden", "validate", golden_arg]);
    assert_eq!(default_run.status.code(), Some(0));
    let default_stdout = String::from_utf8_lossy(&default_run.stdout);
    assert!(default_stdout.contains("全部合规"), "{default_stdout}");

    let custom_run = run(&["golden", "validate", golden_arg, "--ontology", ontology_arg]);
    let _ = std::fs::remove_dir_all(&dir);
    assert_eq!(custom_run.status.code(), Some(0), "不加 strict 时退出 0");
    let custom_stdout = String::from_utf8_lossy(&custom_run.stdout);
    assert!(custom_stdout.contains("不合规"), "{custom_stdout}");
    assert!(
        custom_stdout.contains("[required] email"),
        "{custom_stdout}"
    );
}

#[test]
fn 目录与数组拆开逐条校验() {
    let dir = temp_dir("dir");
    let mut second = compliant();
    second["mdm_id"] = serde_json::json!("MDM-C-000124");
    second["sources"] = serde_json::json!([]);
    std::fs::write(
        dir.join("batch.json"),
        serde_json::json!([compliant(), second]).to_string(),
    )
    .expect("应能写数组文件");
    let dir_arg = dir.to_str().expect("路径应为 UTF-8");
    let output = run(&["golden", "validate", dir_arg, "--format", "json"]);
    let _ = std::fs::remove_dir_all(&dir);

    assert_eq!(output.status.code(), Some(0));
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("\"count\": 2"), "{stdout}");
    assert!(stdout.contains("\"passed\": 1"), "{stdout}");
    assert!(stdout.contains("\"failed\": 1"), "{stdout}");
    assert!(stdout.contains("batch.json[1]"), "{stdout}");
}
