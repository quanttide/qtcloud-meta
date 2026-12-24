//! 黄金记录提交：读本地待判数据 JSON，逐条按 `--entity <slug>` 与 `--domain <domain>`
//! 提交 `POST <基址>/domains/{domain}/golden/{slug}`。
//!
//! 输入形状与 `golden validate` 一致：一条对象、对象数组，或目录内全部 `.json`
//! （按文件名排序）。每条 JSON 原样作为请求体发到 provider，由服务端做判断与处理：
//! 校验、合并、进隔离与索引都在服务端完成，客户端只负责提交与转报结果。
//!
//! 认证与 `whoami` 共用：网关基址取 `QTCLOUD_META_API_BASE_URL`（默认
//! `https://api.quanttide.com/qtcloud-meta`），令牌从共享凭据文件里键为
//! `<网关基址的 origin>/qtcloud-auth`（默认 `https://api.quanttide.com/qtcloud-auth`）的那一节取；没有令牌直接报错并指去 `qtcloud-auth login`，
//! 不发请求、不自动登录。
//!
//! 逐条打印服务端结果：成功打印 `mdm_id` 与 `created` / `merged`；失败打印 HTTP
//! 状态与错误体的 `code` / `message`（或本地解析错误）。最后打印汇总；任何一条
//! 失败即返回错误，退出码 1。

use std::path::PathBuf;

use serde::Deserialize;
use serde_json::Value;

use crate::paradigm::ontology;
use crate::whoami;

/// 服务端 201 响应体。
#[derive(Debug, Deserialize)]
struct Accepted {
    mdm_id: String,
    action: String,
}

/// 一条待提交数据或本地准备阶段的失败。
#[derive(Debug)]
struct Submission {
    label: String,
    payload: Option<Value>,
    error: Option<String>,
}

/// 展开命令行输入：目录读其中全部 `.json`（按文件名排序），文件直接读。
fn collect_submissions(inputs: &[PathBuf]) -> Result<Vec<Submission>, String> {
    let mut all = Vec::new();
    for input in inputs {
        if input.is_dir() {
            let mut files: Vec<PathBuf> = std::fs::read_dir(input)
                .map_err(|e| format!("读取目录 {} 失败：{e}", input.display()))?
                .filter_map(|entry| entry.ok().map(|entry| entry.path()))
                .filter(|path| {
                    path.is_file()
                        && path
                            .extension()
                            .and_then(|ext| ext.to_str())
                            .is_some_and(|ext| ext.eq_ignore_ascii_case("json"))
                })
                .collect();
            files.sort();
            if files.is_empty() {
                return Err(format!("目录 {} 里没有 .json 文件", input.display()));
            }
            for file in files {
                let text = std::fs::read_to_string(&file)
                    .map_err(|e| format!("读取 {} 失败：{e}", file.display()))?;
                let label = file.display().to_string();
                all.extend(expand_text(&label, &text));
            }
        } else {
            let text = std::fs::read_to_string(input)
                .map_err(|e| format!("读取 {} 失败：{e}", input.display()))?;
            let label = input.display().to_string();
            all.extend(expand_text(&label, &text));
        }
    }
    Ok(all)
}

/// 一份文本展开成待提交项：对象一条，数组拆多条；解析失败、空数组与非对象算本地失败项。
fn expand_text(label: &str, text: &str) -> Vec<Submission> {
    let value: Value = match serde_json::from_str(text) {
        Ok(value) => value,
        Err(error) => {
            return vec![local_failure(
                label.to_string(),
                format!("JSON 解析失败：{error}"),
            )];
        }
    };
    match value {
        Value::Array(items) => {
            if items.is_empty() {
                return vec![local_failure(
                    label.to_string(),
                    "待提交数组为空".to_string(),
                )];
            }
            items
                .into_iter()
                .enumerate()
                .map(|(index, item)| submission(format!("{label}[{index}]"), item))
                .collect()
        }
        other => vec![submission(label.to_string(), other)],
    }
}

fn submission(label: String, value: Value) -> Submission {
    if value.is_object() {
        Submission {
            label,
            payload: Some(value),
            error: None,
        }
    } else {
        local_failure(label, "待判数据必须是 JSON 对象".to_string())
    }
}

fn local_failure(label: String, reason: String) -> Submission {
    Submission {
        label,
        payload: None,
        error: Some(reason),
    }
}

/// 解析 201 响应体：取 `mdm_id` 与 `action`；缺字段算失败。
fn parse_accepted(body: &str) -> Result<Accepted, String> {
    serde_json::from_str::<Accepted>(body).map_err(|error| {
        let trimmed = body.trim();
        if trimmed.is_empty() {
            format!("服务端返回空响应体：{error}")
        } else {
            format!("响应体不是有效的提交结果（需要 mdm_id 与 action）：{error}：{trimmed}")
        }
    })
}

/// 执行 `golden create`：先校验 `--entity` 与 `--domain`、取令牌（没有就不发请求），
/// 再逐条 POST 并汇总。
pub fn run(files: &[PathBuf], entity: Option<&str>, domain: Option<&str>) -> Result<(), String> {
    let Some(entity) = entity.map(str::trim).filter(|value| !value.is_empty()) else {
        let slugs = ontology::builtin_slugs().join("、");
        return Err(format!(
            "缺少 --entity <slug>：指定实体本体 slug 后再提交（可用：{slugs}）"
        ));
    };
    if !ontology::is_valid_slug(entity) {
        return Err(format!(
            "--entity 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「{entity}」"
        ));
    }
    let Some(domain) = domain.map(str::trim).filter(|value| !value.is_empty()) else {
        let domains = ontology::known_domains().join("、");
        return Err(format!(
            "缺少 --domain <domain>：指定域后再提交（可用：{domains}）"
        ));
    };
    if !ontology::is_valid_domain(domain) {
        return Err(format!(
            "--domain 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「{domain}」"
        ));
    }
    let base = whoami::base_url();
    let issuer = whoami::auth_issuer(&base);
    let token = whoami::token(&issuer)?;
    let client = whoami::http_client()?;
    let endpoint = format!(
        "{}/domains/{domain}/golden/{entity}",
        base.trim_end_matches('/')
    );

    let submissions = collect_submissions(files)?;
    if submissions.is_empty() {
        return Err("没有可提交的黄金记录".to_string());
    }

    let total = submissions.len();
    let mut created = 0usize;
    let mut merged = 0usize;
    let mut succeeded = 0usize;
    let mut failed = 0usize;

    for submission in &submissions {
        if let Some(reason) = &submission.error {
            println!("{}：失败：{reason}", submission.label);
            failed += 1;
            continue;
        }
        let payload = submission.payload.as_ref().expect("有载荷才发送");
        let response = match client
            .post(&endpoint)
            .header("Authorization", format!("Bearer {token}"))
            .json(payload)
            .send()
        {
            Ok(response) => response,
            Err(error) => {
                println!("{}：失败：请求失败：{error}", submission.label);
                failed += 1;
                continue;
            }
        };

        let status = response.status();
        let body = response.text().unwrap_or_default();
        if status.is_success() {
            match parse_accepted(&body) {
                Ok(accepted) => {
                    println!(
                        "{}：{}：{}",
                        submission.label, accepted.mdm_id, accepted.action
                    );
                    succeeded += 1;
                    match accepted.action.as_str() {
                        "created" => created += 1,
                        "merged" => merged += 1,
                        _ => {}
                    }
                }
                Err(reason) => {
                    println!("{}：失败：{reason}", submission.label);
                    failed += 1;
                }
            }
        } else {
            println!(
                "{}：失败：HTTP {}：{}",
                submission.label,
                status.as_u16(),
                whoami::describe_error(&body)
            );
            failed += 1;
        }
    }

    println!(
        "汇总：共 {total} 条，成功 {succeeded}（created {created}，merged {merged}），失败 {failed}"
    );

    if failed > 0 {
        return Err(format!("有 {failed} 条黄金记录提交失败"));
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    #[test]
    fn 对象数组与解析失败各自展开() {
        let one = expand_text(
            "one.json",
            r#"{"source_sys":"crm","source_id":"C1","data":{}}"#,
        );
        assert_eq!(one.len(), 1);
        assert!(one[0].payload.is_some());
        assert!(one[0].error.is_none());

        let many = expand_text(
            "many.json",
            r#"[{"source_sys":"crm","source_id":"C1","data":{}},{"source_sys":"crm","source_id":"C2","data":{}}]"#,
        );
        assert_eq!(many.len(), 2);
        assert_eq!(many[0].label, "many.json[0]");
        assert_eq!(many[1].label, "many.json[1]");

        let broken = expand_text("broken.json", "{");
        assert_eq!(broken.len(), 1);
        assert!(broken[0].payload.is_none());
        assert!(
            broken[0]
                .error
                .as_deref()
                .unwrap()
                .contains("JSON 解析失败")
        );

        let empty = expand_text("empty.json", "[]");
        assert_eq!(empty.len(), 1);
        assert!(empty[0].error.as_deref().unwrap().contains("数组为空"));

        let scalar = expand_text("scalar.json", "123");
        assert!(scalar[0].error.as_deref().unwrap().contains("JSON 对象"));
    }

    #[test]
    fn 解析201响应体取mdm_id与action() {
        let accepted = parse_accepted(r#"{"mdm_id":"MDM-F-000123","action":"merged"}"#)
            .expect("应能解析 201 响应");
        assert_eq!(accepted.mdm_id, "MDM-F-000123");
        assert_eq!(accepted.action, "merged");
        assert!(parse_accepted("").is_err());
        assert!(parse_accepted(&json!({"ok": true}).to_string()).is_err());
    }
}
