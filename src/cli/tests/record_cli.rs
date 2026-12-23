//! 记录提交子命令的进程级测试：本机假网关（std TcpListener），禁真实网络。

use std::io::{Read, Write};
use std::net::TcpListener;
use std::path::PathBuf;
use std::process::{Command, Output};
use std::sync::Arc;
use std::thread;

use qtcloud_meta_cli::record::BASE_URL_ENV;

struct Request {
    head: String,
    body: String,
}

type FakeServer = (String, thread::JoinHandle<Vec<Request>>);

/// 起一个假网关：按 `responder` 对每条请求回状态码与响应体，收完 `expected` 条退出。
fn spawn_server<F>(expected: usize, responder: F) -> FakeServer
where
    F: Fn(usize, &Request) -> (u16, String) + Send + 'static,
{
    let listener = TcpListener::bind("127.0.0.1:0").expect("应能绑定本机端口");
    let addr = listener.local_addr().expect("应能取本地地址");
    let handle = thread::spawn(move || {
        let mut received = Vec::new();
        for index in 0..expected {
            let (mut stream, _) = listener.accept().expect("应能接到请求");
            stream
                .set_read_timeout(Some(std::time::Duration::from_secs(5)))
                .ok();
            let mut raw = Vec::new();
            let mut buffer = [0u8; 1024];
            let (head_end, content_length) = loop {
                let read = stream.read(&mut buffer).expect("应能读请求");
                if read == 0 {
                    break (raw.len(), 0);
                }
                raw.extend_from_slice(&buffer[..read]);
                if let Some(position) = raw.windows(4).position(|window| window == b"\r\n\r\n") {
                    let head_end = position + 4;
                    let head = String::from_utf8_lossy(&raw[..position]);
                    let content_length = head
                        .lines()
                        .find_map(|line| {
                            let (name, value) = line.split_once(':')?;
                            name.eq_ignore_ascii_case("content-length")
                                .then(|| value.trim().parse::<usize>().ok())
                                .flatten()
                        })
                        .unwrap_or(0);
                    break (head_end, content_length);
                }
            };
            while raw.len() < head_end + content_length {
                let read = stream.read(&mut buffer).expect("应能读请求体");
                if read == 0 {
                    break;
                }
                raw.extend_from_slice(&buffer[..read]);
            }
            let head = String::from_utf8_lossy(&raw[..head_end.saturating_sub(4)]).to_string();
            let body =
                String::from_utf8_lossy(&raw[head_end..(head_end + content_length).min(raw.len())])
                    .to_string();
            let request = Request { head, body };
            let (status, response_body) = responder(index, &request);
            let reason = match status {
                201 => "Created",
                400 => "Bad Request",
                _ => "OK",
            };
            let response = format!(
                "HTTP/1.1 {status} {reason}\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{response_body}",
                response_body.len()
            );
            stream.write_all(response.as_bytes()).expect("应能回响应");
            stream.flush().ok();
            received.push(request);
        }
        received
    });
    (format!("http://{addr}"), handle)
}

fn temp_dir(name: &str) -> PathBuf {
    let dir = std::env::temp_dir().join(format!("qtcloud-meta-cli-{}-{name}", std::process::id()));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).expect("应能建临时目录");
    dir
}

/// 跑 CLI：注入假网关基址并清掉代理环境变量，确保只打本机。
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
fn 成功提交打印逐条结果与汇总且退出码为零() {
    let dir = temp_dir("ok");
    let file = dir.join("one.json");
    let record = r#"{"source_sys":"erp","source_id":"1","data":{"name":"甲"}}"#;
    std::fs::write(&file, record).unwrap();

    let (base, server) = spawn_server(1, |_, _| {
        (201, r#"{"object":"inbox/demo.json"}"#.to_string())
    });
    let output = run_cli(&base, &["record", "create", file.to_str().unwrap()]);
    let requests = server.join().expect("假网关线程应正常结束");
    std::fs::remove_dir_all(&dir).ok();

    assert_eq!(output.status.code(), Some(0), "全部成功应退出 0");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("已提交"), "应逐条打印已提交：{stdout}");
    assert!(
        stdout.contains("inbox/demo.json"),
        "应带服务端返回的 object"
    );
    assert!(stdout.contains("汇总：共 1 条，成功 1，失败 0"), "{stdout}");
    assert_eq!(requests.len(), 1);
    let sent: serde_json::Value = serde_json::from_str(&requests[0].body).expect("请求体应是 JSON");
    let expected: serde_json::Value = serde_json::from_str(record).unwrap();
    assert_eq!(sent, expected, "请求体应是记录对象本身");
}

#[test]
fn 服务端四百失败带错误信息并汇总且退出码非零() {
    let dir = temp_dir("bad");
    let file = dir.join("bad.json");
    std::fs::write(
        &file,
        r#"{"source_sys":"erp","source_id":"2","data":{"name":"乙"}}"#,
    )
    .unwrap();

    let (base, server) = spawn_server(1, |_, _| {
        (
            400,
            r#"{"error":{"code":"INVALID_RECORD","message":"data 不合规"}}"#.to_string(),
        )
    });
    let output = run_cli(&base, &["record", "create", file.to_str().unwrap()]);
    let requests = server.join().expect("假网关线程应正常结束");
    std::fs::remove_dir_all(&dir).ok();

    assert_eq!(requests.len(), 1);
    assert_eq!(output.status.code(), Some(1), "任一条失败应退出 1");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("失败"), "{stdout}");
    assert!(
        stdout.contains("INVALID_RECORD"),
        "应带服务端错误码：{stdout}"
    );
    assert!(
        stdout.contains("data 不合规"),
        "应带服务端错误信息：{stdout}"
    );
    assert!(stdout.contains("汇总：共 1 条，成功 0，失败 1"), "{stdout}");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("有 1 条记录提交失败"), "{stderr}");
}

#[test]
fn 目录里多个json逐个提交() {
    let dir = temp_dir("dir");
    std::fs::write(
        dir.join("a.json"),
        r#"{"source_sys":"erp","source_id":"a","data":{}}"#,
    )
    .unwrap();
    std::fs::write(
        dir.join("b.json"),
        r#"[{"source_sys":"erp","source_id":"b1","data":{}},{"source_sys":"erp","source_id":"b2","data":{}}]"#,
    )
    .unwrap();
    std::fs::write(dir.join("ignore.txt"), "不是 JSON").unwrap();

    let counter = Arc::new(std::sync::atomic::AtomicUsize::new(0));
    let responder = move |_, _: &Request| {
        let n = counter.fetch_add(1, std::sync::atomic::Ordering::SeqCst) + 1;
        (201, format!(r#"{{"object":"inbox/r{n}.json"}}"#))
    };
    let (base, server) = spawn_server(3, responder);
    let output = run_cli(&base, &["record", "create", dir.to_str().unwrap()]);
    let requests = server.join().expect("假网关线程应正常结束");
    std::fs::remove_dir_all(&dir).ok();

    assert_eq!(output.status.code(), Some(0), "全部成功应退出 0");
    assert_eq!(
        requests.len(),
        3,
        "目录内两个 json（一个数组拆两条）共 3 条"
    );
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("汇总：共 3 条，成功 3，失败 0"), "{stdout}");
    for object in ["inbox/r1.json", "inbox/r2.json", "inbox/r3.json"] {
        assert!(stdout.contains(object), "应打印 {object}：{stdout}");
    }
}

#[test]
fn 基址从环境变量取并拼到斜杠records() {
    let dir = temp_dir("base");
    let file = dir.join("one.json");
    std::fs::write(&file, r#"{"source_sys":"erp","source_id":"9","data":null}"#).unwrap();

    let (base, server) = spawn_server(1, |_, _| {
        (201, r#"{"object":"inbox/env.json"}"#.to_string())
    });
    let output = run_cli(
        &format!("{base}/custom/prefix/"),
        &["record", "create", file.to_str().unwrap()],
    );
    let requests = server.join().expect("假网关线程应正常结束");
    std::fs::remove_dir_all(&dir).ok();

    assert_eq!(output.status.code(), Some(0), "全部成功应退出 0");
    assert_eq!(requests.len(), 1);
    assert!(
        requests[0].head.starts_with("POST /custom/prefix/records "),
        "应按环境变量基址 POST /records：{}",
        requests[0].head
    );
    assert!(
        requests[0]
            .head
            .to_ascii_lowercase()
            .contains("application/json"),
        "应声明 JSON 请求体：{}",
        requests[0].head
    );
}

#[test]
fn 本地预检不过计入失败且不请求网关() {
    let dir = temp_dir("precheck");
    let file = dir.join("missing.json");
    std::fs::write(&file, r#"{"source_sys":"erp"}"#).unwrap();

    let output = run_cli(
        "http://127.0.0.1:1",
        &["record", "create", file.to_str().unwrap()],
    );
    std::fs::remove_dir_all(&dir).ok();

    assert_eq!(output.status.code(), Some(1), "预检不过应退出 1");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("缺少必需字段"), "{stdout}");
    assert!(stdout.contains("source_id"), "{stdout}");
    assert!(stdout.contains("data"), "{stdout}");
    assert!(stdout.contains("汇总：共 1 条，成功 0，失败 1"), "{stdout}");
}
