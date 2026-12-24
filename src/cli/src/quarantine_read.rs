//! 隔离区读取：`quarantine list --domain <domain>` 与
//! `quarantine get <name> --domain <domain>`。
//!
//! 读面公开免鉴权，走 `GET /domains/{domain}/quarantine` 与
//! `GET /domains/{domain}/quarantine/{name}`，返回体原样打印到 stdout。

use crate::ontology_read;
use crate::paradigm::ontology;
use crate::whoami;

fn require_domain(domain: Option<&str>) -> Result<String, String> {
    let Some(domain) = domain.map(str::trim).filter(|value| !value.is_empty()) else {
        let domains = ontology::known_domains().join("、");
        return Err(format!(
            "缺少 --domain <domain>：指定域后再读取（可用：{domains}）"
        ));
    };
    if !ontology::is_valid_domain(domain) {
        return Err(format!(
            "domain 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「{domain}」"
        ));
    }
    Ok(domain.to_string())
}

/// 与 provider 隔离对象名规则一致：`^[A-Za-z0-9_-][A-Za-z0-9._-]*\.json$`，禁止 `..`。
fn valid_name(name: &str) -> bool {
    if name.contains("..") || !name.ends_with(".json") {
        return false;
    }
    let stem = &name[..name.len() - ".json".len()];
    let mut chars = stem.chars();
    let Some(first) = chars.next() else {
        return false;
    };
    (first.is_ascii_alphanumeric() || first == '_' || first == '-')
        && chars.all(|ch| ch.is_ascii_alphanumeric() || ch == '.' || ch == '_' || ch == '-')
}

pub fn list(domain: Option<&str>) -> Result<(), String> {
    let domain = require_domain(domain)?;
    let base = whoami::base_url();
    let endpoint = format!("{}/domains/{domain}/quarantine", base.trim_end_matches('/'));
    let body = ontology_read::fetch_text(&endpoint)?;
    print!("{body}");
    Ok(())
}

pub fn get(name: &str, domain: Option<&str>) -> Result<(), String> {
    let domain = require_domain(domain)?;
    let name = name.trim();
    if !valid_name(name) {
        return Err(format!(
            "隔离对象名不合法（应以 .json 结尾且只含 [A-Za-z0-9._-]），实为「{name}」"
        ));
    }
    let base = whoami::base_url();
    let endpoint = format!(
        "{}/domains/{domain}/quarantine/{name}",
        base.trim_end_matches('/')
    );
    let body = ontology_read::fetch_text(&endpoint)?;
    print!("{body}");
    Ok(())
}
