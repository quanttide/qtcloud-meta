//! 记录提交：把本地 JSON 记录逐条 POST 到网关 `/records`。
//!
//! REST 五词里的 `create` 动作：`qtcloud-meta record create <文件...>`。输入可以是
//! 一条记录对象、记录数组，或目录（目录里所有 `.json` 逐个读）。客户端只做 JSON
//! 可解析与必需字段（`source_sys` / `source_id` / `data`）存在性检查，本体与属性
//! 校验由服务端做。网关基址取 `QTCLOUD_META_API_BASE_URL`，默认
//! `https://api.quanttide.com/qtcloud-meta`。
//!
//! 逐条打印结果并汇总；任一条失败（服务端 400、网络错误或本地预检不过）退出码 1。

use std::path::{Path, PathBuf};
use std::time::Duration;

use serde_json::Value;

/// 网关基址环境变量，与 lite 同一口径。
pub const BASE_URL_ENV: &str = "QTCLOUD_META_API_BASE_URL";

/// 默认网关基址。
pub const DEFAULT_BASE_URL: &str = "https://api.quanttide.com/qtcloud-meta";

/// 记录必需字段。
const REQUIRED_FIELDS: [&str; 3] = ["source_sys", "source_id", "data"];

/// 一条待提交记录：显示用的来源标签与记录对象本身。
#[derive(Debug, Clone)]
struct Record {
    label: String,
    value: Value,
}

/// 提交结果。
enum Outcome {
    Submitted {
        label: String,
        object: Option<String>,
    },
    Failed {
        label: String,
        reason: String,
    },
}

/// 提交入口：读本地文件、逐条 POST、打印结果与汇总。
///
/// 只有整体性错误（没有可提交的记录）才返回 `Err`；单条失败计入汇总并返回错误，
/// 让退出码非零。
pub fn run_create(inputs: &[PathBuf]) -> Result<(), String> {
    let (records, local_failures) = collect_records(inputs);
    if records.is_empty() && local_failures.is_empty() {
        return Err("没有可提交的记录".to_string());
    }

    let base = base_url();
    let endpoint = format!("{}/records", base.trim_end_matches('/'));

    let mut outcomes: Vec<Outcome> = local_failures
        .into_iter()
        .map(|(label, reason)| Outcome::Failed { label, reason })
        .collect();

    if !records.is_empty() {
        let client = reqwest::blocking::Client::builder()
            .timeout(Duration::from_secs(30))
            .build()
            .map_err(|error| format!("创建 HTTP 客户端失败：{error}"))?;

        for record in records {
            outcomes.push(submit_one(&client, &endpoint, &record));
        }
    }

    let mut succeeded = 0usize;
    let mut failed = 0usize;
    for outcome in &outcomes {
        match outcome {
            Outcome::Submitted { label, object } => {
                succeeded += 1;
                match object {
                    Some(object) => println!("已提交 {label} -> {object}"),
                    None => println!("已提交 {label}"),
                }
            }
            Outcome::Failed { label, reason } => {
                failed += 1;
                println!("失败 {label}：{reason}");
            }
        }
    }
    println!(
        "汇总：共 {} 条，成功 {succeeded}，失败 {failed}",
        outcomes.len()
    );

    if failed > 0 {
        Err(format!("有 {failed} 条记录提交失败"))
    } else {
        Ok(())
    }
}

/// 网关基址：环境变量非空时取它，否则回落默认值。
pub fn base_url() -> String {
    std::env::var(BASE_URL_ENV)
        .ok()
        .map(|value| value.trim().to_string())
        .filter(|value| !value.is_empty())
        .unwrap_or_else(|| DEFAULT_BASE_URL.to_string())
}

/// 展开命令行给出的文件/目录，得到待提交记录与本地预检失败项。
fn collect_records(inputs: &[PathBuf]) -> (Vec<Record>, Vec<(String, String)>) {
    let mut records = Vec::new();
    let mut failures = Vec::new();

    for input in inputs {
        if input.is_dir() {
            let mut files: Vec<PathBuf> = match std::fs::read_dir(input) {
                Ok(entries) => entries
                    .filter_map(|entry| entry.ok().map(|entry| entry.path()))
                    .filter(|path| {
                        path.is_file()
                            && path
                                .extension()
                                .and_then(|ext| ext.to_str())
                                .is_some_and(|ext| ext.eq_ignore_ascii_case("json"))
                    })
                    .collect(),
                Err(error) => {
                    failures.push((
                        input.display().to_string(),
                        format!("读取目录失败：{error}"),
                    ));
                    continue;
                }
            };
            files.sort();
            if files.is_empty() {
                failures.push((
                    input.display().to_string(),
                    "目录里没有 .json 文件".to_string(),
                ));
                continue;
            }
            for file in files {
                read_json_file(&file, &mut records, &mut failures);
            }
        } else {
            read_json_file(input, &mut records, &mut failures);
        }
    }

    (records, failures)
}

/// 读一个 JSON 文件：对象算一条，数组拆成多条；解析或预检不过记本地失败。
fn read_json_file(path: &Path, records: &mut Vec<Record>, failures: &mut Vec<(String, String)>) {
    let label = path.display().to_string();
    let text = match std::fs::read_to_string(path) {
        Ok(text) => text,
        Err(error) => {
            failures.push((label, format!("读取失败：{error}")));
            return;
        }
    };
    let value: Value = match serde_json::from_str(&text) {
        Ok(value) => value,
        Err(error) => {
            failures.push((label, format!("JSON 解析失败：{error}")));
            return;
        }
    };

    match value {
        Value::Array(items) => {
            if items.is_empty() {
                failures.push((label, "记录数组为空".to_string()));
                return;
            }
            for (index, item) in items.into_iter().enumerate() {
                push_record(format!("{label}[{index}]"), item, records, failures);
            }
        }
        other => push_record(label, other, records, failures),
    }
}

/// 预检一条记录：必须是对象且带必需字段；不过关进本地失败项。
fn push_record(
    label: String,
    value: Value,
    records: &mut Vec<Record>,
    failures: &mut Vec<(String, String)>,
) {
    if !value.is_object() {
        failures.push((label, "记录必须是 JSON 对象".to_string()));
        return;
    }
    let missing: Vec<&str> = REQUIRED_FIELDS
        .iter()
        .copied()
        .filter(|field| value.get(*field).is_none())
        .collect();
    if !missing.is_empty() {
        failures.push((label, format!("缺少必需字段：{}", missing.join("、"))));
        return;
    }
    records.push(Record { label, value });
}

/// 提交一条记录：201 算成功（取返回的 `object`），其余按 400 错误体解出原因。
fn submit_one(client: &reqwest::blocking::Client, endpoint: &str, record: &Record) -> Outcome {
    let response = match client.post(endpoint).json(&record.value).send() {
        Ok(response) => response,
        Err(error) => {
            return Outcome::Failed {
                label: record.label.clone(),
                reason: format!("请求失败：{error}"),
            };
        }
    };

    let status = response.status();
    let body = response.text().unwrap_or_default();

    if status.as_u16() == 201 {
        let object = serde_json::from_str::<Value>(&body).ok().and_then(|value| {
            value
                .get("object")
                .and_then(Value::as_str)
                .map(str::to_string)
        });
        return Outcome::Submitted {
            label: record.label.clone(),
            object,
        };
    }

    Outcome::Failed {
        label: record.label.clone(),
        reason: format!("HTTP {}：{}", status.as_u16(), describe_error(&body)),
    }
}

/// 从服务端错误体 `{"error":{"code","message"}}` 取 `code：message`；取不到就原样。
fn describe_error(body: &str) -> String {
    if let Ok(value) = serde_json::from_str::<Value>(body)
        && let Some(error) = value.get("error")
    {
        let code = error.get("code").and_then(Value::as_str);
        let message = error.get("message").and_then(Value::as_str);
        if let (Some(code), Some(message)) = (code, message) {
            return format!("{code}：{message}");
        }
        if let Some(message) = message {
            return message.to_string();
        }
        if let Some(code) = code {
            return code.to_string();
        }
    }
    let trimmed = body.trim();
    if trimmed.is_empty() {
        "（无响应体）".to_string()
    } else {
        trimmed.to_string()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicUsize, Ordering};

    fn temp_dir(name: &str) -> PathBuf {
        static SEQ: AtomicUsize = AtomicUsize::new(0);
        let dir = std::env::temp_dir().join(format!(
            "qtcloud-meta-record-{}-{}-{name}",
            std::process::id(),
            SEQ.fetch_add(1, Ordering::SeqCst)
        ));
        std::fs::create_dir_all(&dir).expect("应能建临时目录");
        dir
    }

    #[test]
    fn 解析单对象与数组并按字段预检() {
        let dir = temp_dir("parse");
        let single = dir.join("one.json");
        std::fs::write(
            &single,
            r#"{"source_sys":"erp","source_id":"1","data":{"name":"甲"}}"#,
        )
        .unwrap();
        let array = dir.join("many.json");
        std::fs::write(
            &array,
            r#"[{"source_sys":"erp","source_id":"2","data":{}},{"source_sys":"erp"}]"#,
        )
        .unwrap();

        let (records, failures) = collect_records(&[single, array]);
        std::fs::remove_dir_all(&dir).ok();
        assert_eq!(records.len(), 2);
        assert_eq!(failures.len(), 1);
        assert!(failures[0].1.contains("缺少必需字段"));
        assert!(failures[0].1.contains("source_id"));
        assert!(failures[0].1.contains("data"));
    }

    #[test]
    fn 目录按序读全部json文件() {
        let dir = temp_dir("dir");
        for name in ["b.json", "a.json"] {
            std::fs::write(
                dir.join(name),
                r#"{"source_sys":"erp","source_id":"x","data":1}"#,
            )
            .unwrap();
        }
        let (records, failures) = collect_records(std::slice::from_ref(&dir));
        std::fs::remove_dir_all(&dir).ok();
        assert!(failures.is_empty());
        assert_eq!(records.len(), 2);
        assert!(records[0].label.ends_with("a.json"));
        assert!(records[1].label.ends_with("b.json"));
    }

    #[test]
    fn 解析服务端错误体() {
        assert_eq!(
            describe_error(r#"{"error":{"code":"INVALID","message":"data 不合规"}}"#),
            "INVALID：data 不合规"
        );
        assert_eq!(describe_error(""), "（无响应体）");
    }
}
