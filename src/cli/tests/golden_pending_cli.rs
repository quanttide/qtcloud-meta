//! `golden validate --pending --domain --entity` 与本地待判校验的进程级测试。

use std::io::{Read, Write};
use std::net::TcpListener;
use std::path::PathBuf;
use std::process::{Command, Output};
use std::thread;

use qtcloud_meta_cli::whoami::BASE_URL_ENV;

fn temp_dir(name: &str) -> PathBuf {
    let dir = std::env::temp_dir().join(format!(
        "qtcloud-meta-golden-pending-{}-{name}",
        std::process::id()
    ));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).expect("应能建临时目录");
    dir
}

fn run_cli(base_url: &str, args: &[&str]) -> Output {
    let mut command = Command::new(env!("CARGO_BIN_EXE_qtcloud-meta"));
    command.current_dir(env!("CARGO_MANIFEST_DIR"));
    for key in [
        "HTTP_PROXY",
        "HTTPS_PROXY",
        "ALL_PROXY",
        "http_proxy",
        "https_proxy",
        "all_proxy",
    ] {
        command.env_remove(key);
    }
    command.env(BASE_URL_ENV, base_url);
    command.args(args);
    command.output().expect("应能启动 qtcloud-meta")
}

fn spawn_server(status: u16, body: &str) -> (String, thread::JoinHandle<Vec<String>>) {
    let listener = TcpListener::bind("127.0.0.1:0").expect("应能绑定本机端口");
    let addr = listener.local_addr().expect("应能取本地地址");
    let body = body.to_string();
    let handle = thread::spawn(move || {
        let mut heads = Vec::new();
        let (mut stream, _) = listener.accept().expect("应能接到请求");
        stream
            .set_read_timeout(Some(std::time::Duration::from_secs(5)))
            .ok();
        let mut raw = Vec::new();
        let mut buffer = [0u8; 1024];
        let head_end = loop {
            let read = stream.read(&mut buffer).expect("应能读请求");
            if read == 0 {
                break raw.len();
            }
            raw.extend_from_slice(&buffer[..read]);
            if let Some(position) = raw.windows(4).position(|window| window == b"\r\n\r\n") {
                break position + 4;
            }
        };
        heads.push(String::from_utf8_lossy(&raw[..head_end.saturating_sub(4)]).to_string());
        let reason = if status == 200 { "OK" } else { "Status" };
        let response = format!(
            "HTTP/1.1 {status} {reason}\r\nContent-Type: text/yaml\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{body}",
            body.len()
        );
        stream.write_all(response.as_bytes()).expect("应能回响应");
        stream.flush().ok();
        heads
    });
    (format!("http://{addr}"), handle)
}

#[test]
fn 待判数据本地校验合规且strict通过() {
    let dir = temp_dir("ok");
    let pending = dir.join("pending.json");
    std::fs::write(
        &pending,
        serde_json::json!({
            "source_sys": "gallery",
            "source_id": "Report",
            "data": {
                "name": "Report",
                "label": "报告",
                "grid": "statement",
                "row": "过去",
                "col": "事件类"
            }
        })
        .to_string(),
    )
    .expect("应能写待判数据");
    let output = run_cli(
        "http://127.0.0.1:1",
        &[
            "golden",
            "validate",
            pending.to_str().expect("UTF-8"),
            "--pending",
            "--format",
            "json",
            "--strict",
        ],
    );
    let _ = std::fs::remove_dir_all(&dir);

    assert_eq!(output.status.code(), Some(0), "合规应退出 0");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("\"pending\": true"), "{stdout}");
    assert!(stdout.contains("\"passed\": 1"), "{stdout}");
    assert!(stdout.contains("\"failed\": 0"), "{stdout}");
}

#[test]
fn 待判数据外壳与属性违规逐条报出() {
    let dir = temp_dir("bad");
    let pending = dir.join("pending.json");
    std::fs::write(
        &pending,
        serde_json::json!({
            "source_sys": "gallery",
            "source_id": "报告 1",
            "data": {
                "name": "Report",
                "grid": "statement"
            }
        })
        .to_string(),
    )
    .expect("应能写待判数据");
    let output = run_cli(
        "http://127.0.0.1:1",
        &[
            "golden",
            "validate",
            pending.to_str().expect("UTF-8"),
            "--pending",
            "--strict",
        ],
    );
    let _ = std::fs::remove_dir_all(&dir);

    assert_eq!(output.status.code(), Some(1), "--strict 应退出 1");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("[format] source_id"), "{stdout}");
    assert!(stdout.contains("[required] label"), "{stdout}");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(
        stderr.contains("严格模式：有 1 条待判数据不合规"),
        "{stderr}"
    );
}

#[test]
fn domain与entity从服务端取本体校验待判数据() {
    let ontology_text = std::fs::read_to_string(
        PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("examples/ontology/category.yaml"),
    )
    .expect("应能读示例本体");
    let (base, server) = spawn_server(200, &ontology_text);
    let dir = temp_dir("server");
    let pending = dir.join("pending.json");
    std::fs::write(
        &pending,
        serde_json::json!({
            "source_sys": "gallery",
            "source_id": "Report",
            "data": {
                "name": "Report",
                "label": "报告",
                "grid": "statement",
                "row": "过去",
                "col": "事件类"
            }
        })
        .to_string(),
    )
    .expect("应能写待判数据");
    let output = run_cli(
        &base,
        &[
            "golden",
            "validate",
            pending.to_str().expect("UTF-8"),
            "--pending",
            "--domain",
            "meta",
            "--entity",
            "category",
            "--format",
            "json",
        ],
    );
    let heads = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_dir_all(&dir);

    assert_eq!(output.status.code(), Some(0));
    assert_eq!(heads.len(), 1);
    assert!(
        heads[0].starts_with("GET /domains/meta/ontology/category "),
        "{}",
        heads[0]
    );
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("服务端 meta/ontology/category"), "{stdout}");
    assert!(stdout.contains("\"passed\": 1"), "{stdout}");
}

#[test]
fn ontology与domainentity二选一以及domainentity须同给() {
    let dir = temp_dir("args");
    let pending = dir.join("pending.json");
    std::fs::write(
        &pending,
        r#"{"source_sys":"crm","source_id":"C1","data":{}}"#,
    )
    .expect("应能写待判数据");
    let path = pending.to_str().expect("UTF-8");
    let conflict = run_cli(
        "http://127.0.0.1:1",
        &[
            "golden",
            "validate",
            path,
            "--pending",
            "--ontology",
            "examples/ontology/category.yaml",
            "--domain",
            "meta",
            "--entity",
            "category",
        ],
    );
    let half = run_cli(
        "http://127.0.0.1:1",
        &["golden", "validate", path, "--pending", "--domain", "meta"],
    );
    let _ = std::fs::remove_dir_all(&dir);

    assert_eq!(conflict.status.code(), Some(1));
    let stderr = String::from_utf8_lossy(&conflict.stderr);
    assert!(stderr.contains("只能二选一"), "{stderr}");
    assert_eq!(half.status.code(), Some(1));
    let stderr = String::from_utf8_lossy(&half.stderr);
    assert!(stderr.contains("必须同时给出"), "{stderr}");
}
