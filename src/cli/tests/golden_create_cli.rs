//! `golden create` 子命令的进程级测试：本机假网关（std TcpListener），禁真实网络。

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
                201 => "Created",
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
        "qtcloud-meta-golden-create-{}-{name}",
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
        "qtcloud-meta-golden-creds-{}-{seq}.json",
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

fn pending(source_id: &str) -> serde_json::Value {
    serde_json::json!({
        "source_sys": "gallery",
        "source_id": source_id,
        "data": {"name": "Report", "label": "报告"}
    })
}

#[test]
fn 带令牌提交并汇总created与merged() {
    let (base, server) = spawn_server(vec![
        (
            201,
            r#"{"mdm_id":"MDM-F-000123","action":"created"}"#.to_string(),
        ),
        (
            201,
            r#"{"mdm_id":"MDM-F-000124","action":"merged"}"#.to_string(),
        ),
    ]);
    let dir = temp_dir("ok");
    let file = dir.join("batch.json");
    std::fs::write(
        &file,
        serde_json::json!([pending("R1"), pending("R2")]).to_string(),
    )
    .expect("应能写待判数据");
    let creds = write_creds(&base, "qtpat_test_123");

    let output = run_cli(
        &format!("{base}/"),
        &creds,
        &[
            "golden",
            "create",
            file.to_str().expect("UTF-8"),
            "--entity",
            "category",
            "--domain",
            "meta",
        ],
    );
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(output.status.code(), Some(0), "全部成功应退出 0");
    assert_eq!(requests.len(), 2);
    for request in &requests {
        assert!(
            request
                .head
                .starts_with("POST /domains/meta/golden/category "),
            "应请求 POST /golden：{}",
            request.head
        );
        let lower = request.head.to_ascii_lowercase();
        assert!(
            lower.contains("authorization: bearer qtpat_test_123"),
            "应带 Bearer 令牌：{}",
            request.head
        );
        assert!(request.body.contains("\"source_sys\":\"gallery\""));
    }
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("MDM-F-000123：created"), "{stdout}");
    assert!(stdout.contains("MDM-F-000124：merged"), "{stdout}");
    assert!(
        stdout.contains("汇总：共 2 条，成功 2（created 1，merged 1），失败 0"),
        "{stdout}"
    );
}

#[test]
fn 四百错误体打印并退出非零() {
    let (base, server) = spawn_server(vec![(
        400,
        r#"{"error":{"code":"VALIDATION_FAILED","message":"缺少 source_sys"}}"#.to_string(),
    )]);
    let dir = temp_dir("400");
    let file = dir.join("one.json");
    std::fs::write(&file, pending("R1").to_string()).expect("应能写待判数据");
    let creds = write_creds(&base, "qtpat_test_123");

    let output = run_cli(
        &base,
        &creds,
        &[
            "golden",
            "create",
            file.to_str().expect("UTF-8"),
            "--entity",
            "category",
            "--domain",
            "meta",
        ],
    );
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(requests.len(), 1);
    assert_eq!(output.status.code(), Some(1), "400 应退出 1");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("HTTP 400"), "{stdout}");
    assert!(
        stdout.contains("VALIDATION_FAILED：缺少 source_sys"),
        "{stdout}"
    );
    assert!(stdout.contains("失败 1"), "{stdout}");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("有 1 条黄金记录提交失败"), "{stderr}");
}

#[test]
fn 四百零一错误体打印并退出非零() {
    let (base, server) = spawn_server(vec![(
        401,
        r#"{"error":{"code":"UNAUTHENTICATED","message":"令牌无效"}}"#.to_string(),
    )]);
    let dir = temp_dir("401");
    let file = dir.join("one.json");
    std::fs::write(&file, pending("R1").to_string()).expect("应能写待判数据");
    let creds = write_creds(&base, "qtpat_bad");

    let output = run_cli(
        &base,
        &creds,
        &[
            "golden",
            "create",
            file.to_str().expect("UTF-8"),
            "--entity",
            "category",
            "--domain",
            "meta",
        ],
    );
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(requests.len(), 1);
    assert_eq!(output.status.code(), Some(1), "401 应退出 1");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("HTTP 401"), "{stdout}");
    assert!(stdout.contains("UNAUTHENTICATED：令牌无效"), "{stdout}");
}

#[test]
fn 无令牌不发请求且报错() {
    let creds_dir = temp_dir("nocreds");
    let creds = creds_dir.join("empty.json");
    std::fs::write(&creds, "{}").expect("应能写空凭据文件");
    let data_dir = temp_dir("nodata");
    let file = data_dir.join("one.json");
    std::fs::write(&file, pending("R1").to_string()).expect("应能写待判数据");

    let output = run_cli(
        "http://127.0.0.1:1",
        &creds,
        &[
            "golden",
            "create",
            file.to_str().expect("UTF-8"),
            "--entity",
            "category",
            "--domain",
            "meta",
        ],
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
fn 目录内多文件逐个提交() {
    let (base, server) = spawn_server(vec![
        (
            201,
            r#"{"mdm_id":"MDM-F-000123","action":"created"}"#.to_string(),
        ),
        (
            201,
            r#"{"mdm_id":"MDM-F-000124","action":"created"}"#.to_string(),
        ),
    ]);
    let dir = temp_dir("dir");
    std::fs::write(dir.join("a.json"), pending("A1").to_string()).expect("应能写 a.json");
    std::fs::write(dir.join("b.json"), pending("B1").to_string()).expect("应能写 b.json");
    std::fs::write(dir.join("note.txt"), "不是 JSON").expect("应能写非 JSON 文件");
    let creds = write_creds(&base, "qtpat_test_123");

    let output = run_cli(
        &base,
        &creds,
        &[
            "golden",
            "create",
            dir.to_str().expect("UTF-8"),
            "--entity",
            "category",
            "--domain",
            "meta",
        ],
    );
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_dir_all(&dir);
    let _ = std::fs::remove_file(&creds);

    assert_eq!(output.status.code(), Some(0), "全部成功应退出 0");
    assert_eq!(requests.len(), 2, "目录里两个 .json 各提交一次");
    assert!(requests[0].body.contains("\"A1\""), "{}", requests[0].body);
    assert!(requests[1].body.contains("\"B1\""), "{}", requests[1].body);
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("a.json"), "{stdout}");
    assert!(stdout.contains("b.json"), "{stdout}");
    assert!(stdout.contains("共 2 条"), "{stdout}");
}

#[test]
fn 基址环境变量生效拼出gw路径() {
    let (base, server) = spawn_server(vec![(
        201,
        r#"{"mdm_id":"MDM-F-000123","action":"created"}"#.to_string(),
    )]);
    let dir = temp_dir("base");
    let file = dir.join("one.json");
    std::fs::write(&file, pending("R1").to_string()).expect("应能写待判数据");
    let creds = write_creds(&format!("{base}/gw/"), "qtpat_test_123");

    let output = run_cli(
        &format!("{base}/gw/"),
        &creds,
        &[
            "golden",
            "create",
            file.to_str().expect("UTF-8"),
            "--entity",
            "category",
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
            .starts_with("POST /gw/domains/meta/golden/category "),
        "基址环境变量应生效并拼出 /golden：{}",
        requests[0].head
    );
}

#[test]
fn 缺少entity时报错并列出可用slug() {
    let dir = temp_dir("noentity");
    let file = dir.join("one.json");
    std::fs::write(&file, pending("R1").to_string()).expect("应能写待判数据");

    let output = run_cli(
        "http://127.0.0.1:1",
        &dir.join("missing-creds.json"),
        &["golden", "create", file.to_str().expect("UTF-8")],
    );
    let _ = std::fs::remove_dir_all(&dir);

    assert_eq!(output.status.code(), Some(1), "缺少 --entity 应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("缺少 --entity"), "{stderr}");
    assert!(stderr.contains("category"), "{stderr}");
    assert!(stderr.contains("ontology"), "{stderr}");
    assert!(stderr.contains("golden"), "{stderr}");
}

#[test]
fn 缺少domain时报错并列出可用域且不发请求() {
    let dir = temp_dir("nodomain");
    let file = dir.join("one.json");
    std::fs::write(&file, pending("R1").to_string()).expect("应能写待判数据");

    let output = run_cli(
        "http://127.0.0.1:1",
        &dir.join("missing-creds.json"),
        &[
            "golden",
            "create",
            file.to_str().expect("UTF-8"),
            "--entity",
            "category",
        ],
    );
    let _ = std::fs::remove_dir_all(&dir);

    assert_eq!(output.status.code(), Some(1), "缺少 --domain 应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("缺少 --domain"), "{stderr}");
    assert!(stderr.contains("meta"), "{stderr}");
    assert!(stderr.contains("pay"), "{stderr}");
    assert!(!stderr.contains("请求失败"), "{stderr}");
}
