//! 黄金记录、映射与隔离区只读命令的进程级测试：本机假网关，禁真实网络。

use std::io::{Read, Write};
use std::net::TcpListener;
use std::process::{Command, Output};
use std::thread;

use qtcloud_meta_cli::whoami::BASE_URL_ENV;

type FakeServer = (String, thread::JoinHandle<Vec<String>>);

fn spawn_server(responses: Vec<(u16, String)>) -> FakeServer {
    let listener = TcpListener::bind("127.0.0.1:0").expect("应能绑定本机端口");
    let addr = listener.local_addr().expect("应能取本地地址");
    let handle = thread::spawn(move || {
        let mut heads = Vec::new();
        for (status, body) in responses {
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
            let head = String::from_utf8_lossy(&raw[..head_end.saturating_sub(4)]).to_string();
            let reason = match status {
                200 => "OK",
                404 => "Not Found",
                _ => "Status",
            };
            let response = format!(
                "HTTP/1.1 {status} {reason}\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{body}",
                body.len()
            );
            stream.write_all(response.as_bytes()).expect("应能回响应");
            stream.flush().ok();
            heads.push(head);
        }
        heads
    });
    (format!("http://{addr}"), handle)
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

#[test]
fn golden_list按域与实体请求并可加limit() {
    let body = r#"[{"mdm_id":"MDM-F-000001"}]"#;
    let (base, server) = spawn_server(vec![(200, body.to_string())]);
    let output = run_cli(
        &base,
        &[
            "golden", "list", "--domain", "meta", "--entity", "category", "--limit", "2",
        ],
    );
    let heads = server.join().expect("假网关线程应正常结束");

    assert_eq!(output.status.code(), Some(0));
    assert_eq!(heads.len(), 1);
    assert!(
        heads[0].starts_with("GET /domains/meta/golden/category?limit=2 "),
        "应带 limit 请求列举：{}",
        heads[0]
    );
    assert_eq!(String::from_utf8_lossy(&output.stdout).trim(), body);
}

#[test]
fn golden_get与index请求路径正确() {
    let (base, server) = spawn_server(vec![
        (200, r#"{"mdm_id":"MDM-F-000001"}"#.to_string()),
        (200, r#"{"Report":"MDM-F-000001"}"#.to_string()),
    ]);
    let output = run_cli(
        &base,
        &[
            "golden",
            "get",
            "MDM-F-000001",
            "--domain",
            "meta",
            "--entity",
            "category",
        ],
    );
    let index = run_cli(
        &base,
        &[
            "golden", "index", "--domain", "meta", "--entity", "category",
        ],
    );
    let heads = server.join().expect("假网关线程应正常结束");

    assert_eq!(output.status.code(), Some(0));
    assert_eq!(index.status.code(), Some(0));
    assert_eq!(heads.len(), 2);
    assert!(
        heads[0].starts_with("GET /domains/meta/golden/category/MDM-F-000001 "),
        "{}",
        heads[0]
    );
    assert!(
        heads[1].starts_with("GET /domains/meta/golden/category/index "),
        "{}",
        heads[1]
    );
}

#[test]
fn mapping_get请求路径正确() {
    let (base, server) = spawn_server(vec![(200, r#"{"mdm_id":"MDM-F-000001"}"#.to_string())]);
    let output = run_cli(
        &base,
        &["mapping", "get", "gallery", "Report", "--domain", "meta"],
    );
    let heads = server.join().expect("假网关线程应正常结束");

    assert_eq!(output.status.code(), Some(0));
    assert_eq!(heads.len(), 1);
    assert!(
        heads[0].starts_with("GET /domains/meta/mapping/gallery/Report "),
        "{}",
        heads[0]
    );
}

#[test]
fn quarantine_list与get请求路径正确() {
    let (base, server) = spawn_server(vec![
        (200, r#"["api_crm_C1-1.json"]"#.to_string()),
        (200, r#"{"source_sys":"crm"}"#.to_string()),
    ]);
    let list = run_cli(&base, &["quarantine", "list", "--domain", "meta"]);
    let get = run_cli(
        &base,
        &["quarantine", "get", "api_crm_C1-1.json", "--domain", "meta"],
    );
    let heads = server.join().expect("假网关线程应正常结束");

    assert_eq!(list.status.code(), Some(0));
    assert_eq!(get.status.code(), Some(0));
    assert_eq!(heads.len(), 2);
    assert!(
        heads[0].starts_with("GET /domains/meta/quarantine "),
        "{}",
        heads[0]
    );
    assert!(
        heads[1].starts_with("GET /domains/meta/quarantine/api_crm_C1-1.json "),
        "{}",
        heads[1]
    );
}

#[test]
fn 本地参数校验错不发请求() {
    let cases: Vec<(&[&str], &str)> = vec![
        (&["golden", "list", "--entity", "category"], "缺少 --domain"),
        (
            &[
                "golden", "get", "MDM-F-1", "--domain", "meta", "--entity", "category",
            ],
            "mdm_id 格式不合法",
        ),
        (
            &["mapping", "get", "gallery", "报告 1", "--domain", "meta"],
            "source_id 仅允许",
        ),
        (
            &["quarantine", "get", "../secret.json", "--domain", "meta"],
            "隔离对象名不合法",
        ),
    ];
    for (args, expected) in cases {
        let output = run_cli("http://127.0.0.1:1", args);
        assert_eq!(output.status.code(), Some(1));
        let stderr = String::from_utf8_lossy(&output.stderr);
        assert!(stderr.contains(expected), "{args:?}：{stderr}");
        assert!(!stderr.contains("请求失败"), "{args:?}：{stderr}");
    }
}
