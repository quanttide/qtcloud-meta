//! 黄金记录只读：`golden list`、`golden get`、`golden index`。
//!
//! 读面公开免鉴权，走 provider 域段读口：
//! `GET /domains/{domain}/golden/{slug}`（可 `?limit=`）、
//! `GET /domains/{domain}/golden/{slug}/{mdm_id}` 与
//! `GET /domains/{domain}/golden/{slug}/index`。返回体原样打印到 stdout。

use crate::golden;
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

fn require_entity(entity: Option<&str>) -> Result<String, String> {
    let Some(entity) = entity.map(str::trim).filter(|value| !value.is_empty()) else {
        let slugs = ontology::builtin_slugs().join("、");
        return Err(format!(
            "缺少 --entity <slug>：指定实体本体 slug 后再读取（可用：{slugs}）"
        ));
    };
    if !ontology::is_valid_slug(entity) {
        return Err(format!(
            "--entity 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「{entity}」"
        ));
    }
    Ok(entity.to_string())
}

fn base() -> String {
    whoami::base_url().trim_end_matches('/').to_string()
}

/// `golden list --entity <slug> --domain <domain> [--limit N]`。
pub fn list(
    entity: Option<&str>,
    domain: Option<&str>,
    limit: Option<usize>,
) -> Result<(), String> {
    let domain = require_domain(domain)?;
    let entity = require_entity(entity)?;
    if let Some(limit) = limit
        && limit == 0
    {
        return Err("--limit 必须为正整数".to_string());
    }
    let mut endpoint = format!("{}/domains/{domain}/golden/{entity}", base());
    if let Some(limit) = limit {
        endpoint.push_str(&format!("?limit={limit}"));
    }
    let body = ontology_read::fetch_text(&endpoint)?;
    print!("{body}");
    Ok(())
}

/// `golden get <mdm_id> --entity <slug> --domain <domain>`。
pub fn get(mdm_id: &str, entity: Option<&str>, domain: Option<&str>) -> Result<(), String> {
    let domain = require_domain(domain)?;
    let entity = require_entity(entity)?;
    let mdm_id = mdm_id.trim();
    if !golden::is_mdm_id(mdm_id) {
        return Err(format!(
            "mdm_id 格式不合法（应形如 MDM-<1–2位大写字母>-{{6位数字}}），实为「{mdm_id}」"
        ));
    }
    let endpoint = format!("{}/domains/{domain}/golden/{entity}/{mdm_id}", base());
    let body = ontology_read::fetch_text(&endpoint)?;
    print!("{body}");
    Ok(())
}

/// `golden index --entity <slug> --domain <domain>`。
pub fn index(entity: Option<&str>, domain: Option<&str>) -> Result<(), String> {
    let domain = require_domain(domain)?;
    let entity = require_entity(entity)?;
    let endpoint = format!("{}/domains/{domain}/golden/{entity}/index", base());
    let body = ontology_read::fetch_text(&endpoint)?;
    print!("{body}");
    Ok(())
}
