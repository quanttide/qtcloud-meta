//! 本体写入：读本地本体 YAML 原文，按文件内 domain 与 slug 整份
//! `PUT <基址>/domains/{domain}/ontology/{slug}`。
//!
//! 请求体就是文件原文；发请求前先在本地按同一套本体子集校验（不合规不出门），
//! 并从顶层 `domain` 与 `slug` 取路由，缺任一项或格式不合法在本地报错、不发请求；
//! `--domain` 可省，给了且与文件内 `domain` 不一致也在本地报错、不发请求；
//! `--dry-run` 只做本地校验与路由预演，不取令牌、不发请求。服务端仍按
//! `docs/dev-guide/provider.md` 第 4 节的本体子集判：合规 200 且整份替换服务端本体，
//! 不合规 400 `validation_failed` 且不覆盖原本体。
//!
//! 认证与 `whoami` 共用：网关基址取 `QTCLOUD_META_API_BASE_URL`（默认
//! `https://api.quanttide.com/qtcloud-meta`），令牌从共享凭据文件里键为
//! `<网关基址的 origin>/qtcloud-auth`（默认 `https://api.quanttide.com/qtcloud-auth`）的那一节取；没有令牌直接报错并指去 `qtcloud-auth login`，
//! 不发请求、不自动登录。

use std::path::Path;

use serde::Deserialize;

use crate::paradigm::ontology;
use crate::whoami;

/// 服务端 200 响应体。
#[derive(Debug, Deserialize)]
struct Updated {
    object: String,
}

/// 读本地本体文件：读不到或为空都在本地报错，不发请求。
fn read_ontology(path: &Path) -> Result<String, String> {
    let text = std::fs::read_to_string(path)
        .map_err(|error| format!("读取 {} 失败：{error}", path.display()))?;
    if text.trim().is_empty() {
        return Err(format!("本体文件 {} 为空", path.display()));
    }
    Ok(text)
}

/// 解析 200 响应体：取 `object`；缺字段算失败。
fn parse_updated(body: &str) -> Result<Updated, String> {
    serde_json::from_str::<Updated>(body).map_err(|error| {
        let trimmed = body.trim();
        if trimmed.is_empty() {
            format!("服务端返回空响应体：{error}")
        } else {
            format!("响应体不是有效的写入结果（需要 object）：{error}：{trimmed}")
        }
    })
}

/// 执行 `ontology update`：读文件 → 本地校验与路由检查 →（`--dry-run` 停）→ 取令牌 PUT。
pub fn run(file: &Path, domain_arg: Option<&str>, dry_run: bool) -> Result<(), String> {
    let text = read_ontology(file)?;
    let file_domain = ontology::read_domain(&text)?;
    let slug = ontology::read_slug(&text)?;
    if let Some(domain) = domain_arg.map(str::trim).filter(|value| !value.is_empty()) {
        if !ontology::is_valid_domain(domain) {
            return Err(format!(
                "--domain 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「{domain}」"
            ));
        }
        if domain != file_domain {
            return Err(format!(
                "--domain 与文件内 domain 不一致：--domain=「{domain}」，文件内 domain=「{file_domain}」；不发请求"
            ));
        }
    }

    let label = file.display().to_string();
    let checked = ontology::validate_text(&label, &text)?;
    if !checked.valid {
        let details = checked
            .violations
            .iter()
            .map(|violation| {
                format!(
                    "[{}] {}：{}",
                    violation.rule, violation.field, violation.reason
                )
            })
            .collect::<Vec<_>>()
            .join("；");
        return Err(format!(
            "本体不合规（{} 处）：{details}",
            checked.violations.len()
        ));
    }

    if dry_run {
        println!("预检通过（未写入）：{file_domain}/ontology/{slug}.yaml");
        return Ok(());
    }

    let base = whoami::base_url();
    let issuer = whoami::auth_issuer(&base);
    let token = whoami::token(&issuer)?;
    let client = whoami::http_client()?;
    let endpoint = format!(
        "{}/domains/{file_domain}/ontology/{slug}",
        base.trim_end_matches('/')
    );

    let response = client
        .put(&endpoint)
        .header("Authorization", format!("Bearer {token}"))
        .header("Content-Type", "application/yaml")
        .body(text)
        .send()
        .map_err(|error| format!("请求失败：{error}"))?;

    let status = response.status();
    let body = response.text().unwrap_or_default();
    if status.is_success() {
        let updated = parse_updated(&body)?;
        println!("已更新：{}", updated.object);
        return Ok(());
    }

    Err(format!(
        "HTTP {}：{}",
        status.as_u16(),
        whoami::describe_error(&body)
    ))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn 空文件与缺失文件本地报错() {
        let dir = std::env::temp_dir().join(format!(
            "qtcloud-meta-ontology-update-unit-{}",
            std::process::id()
        ));
        let _ = std::fs::remove_dir_all(&dir);
        std::fs::create_dir_all(&dir).expect("应能建临时目录");
        let empty = dir.join("empty.yaml");
        std::fs::write(&empty, "  \n\t\n").expect("应能写空文件");
        assert!(read_ontology(&empty).unwrap_err().contains("为空"));
        assert!(read_ontology(&dir.join("missing.yaml")).is_err());
        let one = dir.join("one.yaml");
        std::fs::write(&one, "entity: 范畴\n").expect("应能写本体");
        assert_eq!(read_ontology(&one).expect("应能读到原文"), "entity: 范畴\n");
        let _ = std::fs::remove_dir_all(&dir);
    }

    #[test]
    fn 解析200响应体取object() {
        let updated =
            parse_updated(r#"{"object":"ontology/category.yaml"}"#).expect("应能解析 200 响应");
        assert_eq!(updated.object, "ontology/category.yaml");
        assert!(parse_updated("").is_err());
        assert!(parse_updated(r#"{"ok":true}"#).is_err());
    }
}
