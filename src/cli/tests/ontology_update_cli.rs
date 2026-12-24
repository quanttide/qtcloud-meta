//! `ontology update` 子命令的进程级测试：本机假网关（std TcpListener），禁真实网络。

use std::io::{Read, Write};
use std::net::TcpListener;
use std::path::{Path, PathBuf};
use std::process::{Command, Output};
use std::sync::atomic::{AtomicUsize, Ordering};
use std::thread;

use qtcloud_meta_cli::whoami::{BASE_URL_ENV, CREDENTIALS_ENV};

struct Request {
    head: String,
    body: String,
}

type FakeServer = (String, thread::JoinHandle<Vec<Request>>);

/// 起一个假网关：按顺序回给定的 `(状态码, 响应体)`，收完所有响应后返回收到的请求。
fn spawn_server(responses: Vec<(u16, String)>) -> FakeServer {
    let listener = TcpListener::bind("127.0.0.1:0").expect("应能绑定本机端口");
    let addr = listener.local_addr().expect("应能取本地地址");
    let handle = thread::spawn(move || {
        let mut requests = Vec::new();
        for (status, response_body) in responses {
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
            let content_length = head
                .lines()
                .find_map(|line| {
                    let (name, value) = line.split_once(':')?;
                    name.eq_ignore_ascii_case("content-length")
                        .then(|| value.trim().parse::<usize>().ok())
                        .flatten()
                })
                .unwrap_or(0);
            while raw.len() < head_end + content_length {
                let read = stream.read(&mut buffer).expect("应能读请求体");
                if read == 0 {
                    break;
                }
                raw.extend_from_slice(&buffer[..read]);
            }
            let body = if content_length > 0 {
                String::from_utf8_lossy(&raw[head_end..head_end + content_length]).to_string()
            } else {
                String::new()
            };
            let reason = match status {
                200 => "OK",
                400 => "Bad Request",
                401 => "Unauthorized",
                502 => "Bad Gateway",
                _ => "Status",
            };
            let response = format!(
                "HTTP/1.1 {status} {reason}\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{response_body}",
                response_body.len()
            );
            stream.write_all(response.as_bytes()).expect("应能回响应");
            stream.flush().ok();
            requests.push(Request { head, body });
        }
        requests
    });
    (format!("http://{addr}"), handle)
}

fn temp_dir(name: &str) -> PathBuf {
    let dir = std::env::temp_dir().join(format!(
        "qtcloud-meta-ontology-update-{}-{name}",
        std::process::id()
    ));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).expect("应能建临时目录");
    dir
}

fn write_creds(base: &str, token: &str) -> PathBuf {
    static SEQ: AtomicUsize = AtomicUsize::new(0);
    let seq = SEQ.fetch_add(1, Ordering::Relaxed);
    let path = std::env::temp_dir().join(format!(
        "qtcloud-meta-ontology-creds-{}-{seq}.json",
        std::process::id()
    ));
    let key = qtcloud_meta_cli::whoami::auth_issuer(base);
    let creds = serde_json::json!({
        key: {"token": token, "name": "cli", "created_at": "2026-12-24T00:00:00Z"}
    });
    std::fs::write(&path, creds.to_string()).expect("应能写凭据文件");
    path
}

fn run_cli(base_url: &str, creds_path: &Path, args: &[&str]) -> Output {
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
    command.env(CREDENTIALS_ENV, creds_path);
    command.args(args);
    command.output().expect("应能启动 qtcloud-meta")
}

const ONTOLOGY: &str = "domain: meta\nslug: category\nentity: 范畴\nidentity:\n  by: name\n  on_conflict: quarantine\nid_prefix: MDM-F-\nattributes:\n  name: {type: string, required: true, unique: true}\n  label: {type: string, required: true}\nconstraints:\n  - \"label 不可为空\"\n";

#[test]
fn 带令牌put本体原文并打印object() {
    let (base, server) = spawn_server(vec![(
        200,
        r#"{"object":"ontology/category.yaml"}"#.to_string(),
    )]);
    let dir = temp_dir("ok");
    let file = dir.join("category.yaml");
    std::fs::write(&file, ONTOLOGY).expect("应能写本体文件");
    let creds = write_creds(&base, "qtpat_test_123");

    let output = run_cli(
        &format!("{base}/"),
        &creds,
        &["ontology", "update", file.to_str().expect("UTF-8")],
    );
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(output.status.code(), Some(0), "成功应退出 0");
    assert_eq!(requests.len(), 1);
    let request = &requests[0];
    assert!(
        request
            .head
            .starts_with("PUT /domains/meta/ontology/category "),
        "应请求 PUT /domains/meta/ontology/category：{}",
        request.head
    );
    let lower = request.head.to_ascii_lowercase();
    assert!(
        lower.contains("authorization: bearer qtpat_test_123"),
        "应带 Bearer 令牌：{}",
        request.head
    );
    assert_eq!(request.body, ONTOLOGY, "请求体应为文件原文");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(
        stdout.contains("已更新：ontology/category.yaml"),
        "{stdout}"
    );
}

#[test]
fn 四百错误体打印并退出非零() {
    let (base, server) = spawn_server(vec![(
        400,
        r#"{"error":{"code":"validation_failed","message":"本体无效：缺少 entity"}}"#.to_string(),
    )]);
    let dir = temp_dir("400");
    let file = dir.join("bad.yaml");
    std::fs::write(&file, ONTOLOGY).expect("应能写本体文件");
    let creds = write_creds(&base, "qtpat_test_123");

    let output = run_cli(
        &base,
        &creds,
        &["ontology", "update", file.to_str().expect("UTF-8")],
    );
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(requests.len(), 1);
    assert_eq!(output.status.code(), Some(1), "400 应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("HTTP 400"), "{stderr}");
    assert!(
        stderr.contains("validation_failed：本体无效：缺少 entity"),
        "{stderr}"
    );
}

#[test]
fn 四百零一错误体打印并退出非零() {
    let (base, server) = spawn_server(vec![(
        401,
        r#"{"error":{"code":"token_revoked","message":"令牌已撤销"}}"#.to_string(),
    )]);
    let dir = temp_dir("401");
    let file = dir.join("category.yaml");
    std::fs::write(&file, ONTOLOGY).expect("应能写本体文件");
    let creds = write_creds(&base, "qtpat_bad");

    let output = run_cli(
        &base,
        &creds,
        &["ontology", "update", file.to_str().expect("UTF-8")],
    );
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(requests.len(), 1);
    assert_eq!(output.status.code(), Some(1), "401 应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("HTTP 401"), "{stderr}");
    assert!(stderr.contains("token_revoked：令牌已撤销"), "{stderr}");
}

#[test]
fn 无令牌不发请求且报错() {
    let creds_dir = temp_dir("nocreds");
    let creds = creds_dir.join("empty.json");
    std::fs::write(&creds, "{}").expect("应能写空凭据文件");
    let data_dir = temp_dir("nodata");
    let file = data_dir.join("category.yaml");
    std::fs::write(&file, ONTOLOGY).expect("应能写本体文件");

    let output = run_cli(
        "http://127.0.0.1:1",
        &creds,
        &["ontology", "update", file.to_str().expect("UTF-8")],
    );
    let _ = std::fs::remove_dir_all(&creds_dir);
    let _ = std::fs::remove_dir_all(&data_dir);

    assert_eq!(output.status.code(), Some(1), "无令牌应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("取令牌失败"), "{stderr}");
    assert!(stderr.contains("qtcloud-auth login"), "{stderr}");
    assert!(stderr.contains("本命令不自动登录"), "{stderr}");
    // 基址指向不可达端口；若发了请求，报错会是网络失败而不是取令牌失败。
}

#[test]
fn 空文件本地报错不发请求() {
    let creds_dir = temp_dir("emptycreds");
    let creds = write_creds("http://127.0.0.1:1", "qtpat_test_123");
    let dir = temp_dir("empty");
    let file = dir.join("empty.yaml");
    std::fs::write(&file, " \n\t\n").expect("应能写空文件");

    let output = run_cli(
        "http://127.0.0.1:1",
        &creds,
        &["ontology", "update", file.to_str().expect("UTF-8")],
    );
    let _ = std::fs::remove_dir_all(&creds_dir);
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(output.status.code(), Some(1), "空文件应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("为空"), "{stderr}");
}

#[test]
fn 文件不存在本地报错() {
    let creds = write_creds("http://127.0.0.1:1", "qtpat_test_123");
    let missing = std::env::temp_dir().join(format!(
        "qtcloud-meta-ontology-missing-{}.yaml",
        std::process::id()
    ));
    let _ = std::fs::remove_file(&missing);

    let output = run_cli(
        "http://127.0.0.1:1",
        &creds,
        &["ontology", "update", missing.to_str().expect("UTF-8")],
    );
    let _ = std::fs::remove_file(&creds);

    assert_eq!(output.status.code(), Some(1), "缺失文件应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("读取"), "{stderr}");
    assert!(stderr.contains("失败"), "{stderr}");
}

#[test]
fn 基址环境变量生效拼出gw路径() {
    let (base, server) = spawn_server(vec![(
        200,
        r#"{"object":"ontology/category.yaml"}"#.to_string(),
    )]);
    let dir = temp_dir("base");
    let file = dir.join("category.yaml");
    std::fs::write(&file, ONTOLOGY).expect("应能写本体文件");
    let creds = write_creds(&format!("{base}/gw/"), "qtpat_test_123");

    let output = run_cli(
        &format!("{base}/gw/"),
        &creds,
        &["ontology", "update", file.to_str().expect("UTF-8")],
    );
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(output.status.code(), Some(0), "成功应退出 0");
    assert_eq!(requests.len(), 1);
    assert!(
        requests[0]
            .head
            .starts_with("PUT /gw/domains/meta/ontology/category "),
        "基址环境变量应生效并拼出 /ontology：{}",
        requests[0].head
    );
}

#[test]
fn 文件内缺少slug本地报错不发请求() {
    let creds = write_creds("http://127.0.0.1:1", "qtpat_test_123");
    let dir = temp_dir("noslug");
    let file = dir.join("noslug.yaml");
    std::fs::write(&file, "domain: meta\nentity: 范畴\n").expect("应能写本体文件");

    let output = run_cli(
        "http://127.0.0.1:1",
        &creds,
        &["ontology", "update", file.to_str().expect("UTF-8")],
    );
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(output.status.code(), Some(1), "缺 slug 应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("缺少 slug"), "{stderr}");
    assert!(!stderr.contains("请求失败"), "{stderr}");
}

#[test]
fn 文件内缺少domain本地报错不发请求() {
    let creds = write_creds("http://127.0.0.1:1", "qtpat_test_123");
    let dir = temp_dir("nodomain");
    let file = dir.join("nodomain.yaml");
    std::fs::write(&file, "slug: category\nentity: 范畴\n").expect("应能写本体文件");

    let output = run_cli(
        "http://127.0.0.1:1",
        &creds,
        &["ontology", "update", file.to_str().expect("UTF-8")],
    );
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(output.status.code(), Some(1), "缺 domain 应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("缺少 domain"), "{stderr}");
    assert!(!stderr.contains("请求失败"), "{stderr}");
}

#[test]
fn domain参数与文件不一致本地报错不发请求() {
    let creds = write_creds("http://127.0.0.1:1", "qtpat_test_123");
    let dir = temp_dir("mismatch");
    let file = dir.join("category.yaml");
    std::fs::write(&file, ONTOLOGY).expect("应能写本体文件");

    let output = run_cli(
        "http://127.0.0.1:1",
        &creds,
        &[
            "ontology",
            "update",
            file.to_str().expect("UTF-8"),
            "--domain",
            "pay",
        ],
    );
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(output.status.code(), Some(1), "domain 不一致应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("不一致"), "{stderr}");
    assert!(stderr.contains("pay"), "{stderr}");
    assert!(stderr.contains("meta"), "{stderr}");
    assert!(!stderr.contains("请求失败"), "{stderr}");
}

#[test]
fn domain参数与文件一致照常写入() {
    let (base, server) = spawn_server(vec![(
        200,
        r#"{"object":"meta/ontology/category.yaml"}"#.to_string(),
    )]);
    let dir = temp_dir("same");
    let file = dir.join("category.yaml");
    std::fs::write(&file, ONTOLOGY).expect("应能写本体文件");
    let creds = write_creds(&base, "qtpat_test_123");

    let output = run_cli(
        &base,
        &creds,
        &[
            "ontology",
            "update",
            file.to_str().expect("UTF-8"),
            "--domain",
            "meta",
        ],
    );
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(output.status.code(), Some(0), "成功应退出 0");
    assert_eq!(requests.len(), 1);
    assert!(
        requests[0]
            .head
            .starts_with("PUT /domains/meta/ontology/category "),
        "应请求 PUT /domains/meta/ontology/category：{}",
        requests[0].head
    );
}

#[test]
fn dry_run本地预检通过且不取令牌不发请求() {
    let creds_dir = temp_dir("drycreds");
    let creds = creds_dir.join("empty.json");
    std::fs::write(&creds, "{}").expect("应能写空凭据文件");
    let dir = temp_dir("dryrun");
    let file = dir.join("category.yaml");
    std::fs::write(&file, ONTOLOGY).expect("应能写本体文件");

    let output = run_cli(
        "http://127.0.0.1:1",
        &creds,
        &[
            "ontology",
            "update",
            file.to_str().expect("UTF-8"),
            "--dry-run",
        ],
    );
    let _ = std::fs::remove_dir_all(&creds_dir);
    let _ = std::fs::remove_dir_all(&dir);

    assert_eq!(output.status.code(), Some(0), "--dry-run 应退出 0");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(
        stdout.contains("预检通过（未写入）：meta/ontology/category.yaml"),
        "{stdout}"
    );
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.is_empty(), "不应有错误：{stderr}");
}

#[test]
fn 本地本体不合规不发请求() {
    let creds = write_creds("http://127.0.0.1:1", "qtpat_test_123");
    let dir = temp_dir("localbad");
    let file = dir.join("bad.yaml");
    let bad = ONTOLOGY.replace("id_prefix: MDM-F-", "id_prefix: MDM-F");
    std::fs::write(&file, bad).expect("应能写本体文件");

    let output = run_cli(
        "http://127.0.0.1:1",
        &creds,
        &["ontology", "update", file.to_str().expect("UTF-8")],
    );
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(output.status.code(), Some(1), "本地不合规应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("本体不合规"), "{stderr}");
    assert!(stderr.contains("id_prefix"), "{stderr}");
    assert!(!stderr.contains("请求失败"), "{stderr}");
    assert!(!stderr.contains("取令牌失败"), "{stderr}");
}
