//! `ontology list` 与 `ontology get` 的进程级测试：本机假网关，禁真实网络。

use std::io::{Read, Write};
use std::net::TcpListener;
use std::process::{Command, Output};
use std::thread;

use qtcloud_meta_cli::whoami::BASE_URL_ENV;

type FakeServer = (String, thread::JoinHandle<Vec<String>>);

fn spawn_server(expected: usize, status: u16, body: &str) -> FakeServer {
    let listener = TcpListener::bind("127.0.0.1:0").expect("应能绑定本机端口");
    let addr = listener.local_addr().expect("应能取本地地址");
    let body = body.to_string();
    let handle = thread::spawn(move || {
        let mut heads = Vec::new();
        for _ in 0..expected {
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
                "HTTP/1.1 {status} {reason}\r\nContent-Type: text/yaml\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{body}",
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
fn list不给域请求domains并原样打印() {
    let body = r#"[{"domain":"meta"},{"domain":"pay"}]"#;
    let (base, server) = spawn_server(1, 200, body);
    let output = run_cli(&base, &["ontology", "list"]);
    let heads = server.join().expect("假网关线程应正常结束");

    assert_eq!(output.status.code(), Some(0));
    assert_eq!(heads.len(), 1);
    assert!(
        heads[0].starts_with("GET /domains "),
        "应请求 GET /domains：{}",
        heads[0]
    );
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert_eq!(stdout.trim(), body);
}

#[test]
fn list给域只列该域本体() {
    let body = r#"[{"slug":"category"},{"slug":"golden"},{"slug":"ontology"}]"#;
    let (base, server) = spawn_server(1, 200, body);
    let output = run_cli(&base, &["ontology", "list", "--domain", "meta"]);
    let heads = server.join().expect("假网关线程应正常结束");

    assert_eq!(output.status.code(), Some(0));
    assert_eq!(heads.len(), 1);
    assert!(
        heads[0].starts_with("GET /domains/meta/ontology "),
        "应请求 GET /domains/meta/ontology：{}",
        heads[0]
    );
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert_eq!(stdout.trim(), body);
}

#[test]
fn list域格式不对本地报错不发请求() {
    let output = run_cli(
        "http://127.0.0.1:1",
        &["ontology", "list", "--domain", "Meta"],
    );
    assert_eq!(output.status.code(), Some(1));
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("domain 格式不合法"), "{stderr}");
    assert!(!stderr.contains("请求失败"), "{stderr}");
}

#[test]
fn get按域与slug请求并打印原文() {
    let body = "domain: meta\nslug: category\nentity: 范畴\n";
    let (base, server) = spawn_server(1, 200, body);
    let output = run_cli(&base, &["ontology", "get", "category", "--domain", "meta"]);
    let heads = server.join().expect("假网关线程应正常结束");

    assert_eq!(output.status.code(), Some(0));
    assert_eq!(heads.len(), 1);
    assert!(
        heads[0].starts_with("GET /domains/meta/ontology/category "),
        "应请求 GET /domains/meta/ontology/category：{}",
        heads[0]
    );
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert_eq!(stdout, body);
}

#[test]
fn get缺域本地报错不发请求() {
    let output = run_cli("http://127.0.0.1:1", &["ontology", "get", "category"]);
    assert_eq!(output.status.code(), Some(1));
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("缺少 --domain"), "{stderr}");
    assert!(stderr.contains("meta"), "{stderr}");
    assert!(stderr.contains("pay"), "{stderr}");
    assert!(!stderr.contains("请求失败"), "{stderr}");
}

#[test]
fn get服务端四百零四按错误体打印并退出非零() {
    let (base, server) = spawn_server(
        1,
        404,
        r#"{"error":{"code":"not_found","message":"本体不存在：missing"}}"#,
    );
    let output = run_cli(&base, &["ontology", "get", "missing", "--domain", "meta"]);
    let heads = server.join().expect("假网关线程应正常结束");

    assert_eq!(heads.len(), 1);
    assert_eq!(output.status.code(), Some(1));
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("HTTP 404"), "{stderr}");
    assert!(
        stderr.contains("not_found：本体不存在：missing"),
        "{stderr}"
    );
}

#[test]
fn get非法slug本地报错不发请求() {
    let output = run_cli(
        "http://127.0.0.1:1",
        &["ontology", "get", "Category", "--domain", "meta"],
    );
    assert_eq!(output.status.code(), Some(1));
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("slug 格式不合法"), "{stderr}");
    assert!(!stderr.contains("请求失败"), "{stderr}");
}
