//! 映射读取：`mapping get <source_sys> <source_id> --domain <domain>`。
//!
//! 读面公开免鉴权，走 `GET /domains/{domain}/mapping/{source_sys}/{source_id}`，
//! 返回体原样打印到 stdout。

use crate::ontology_read;
use crate::paradigm::ontology;
use crate::whoami;

fn is_safe_id(value: &str) -> bool {
    !value.is_empty()
        && value
            .chars()
            .all(|ch| ch.is_ascii_alphanumeric() || ch == '_' || ch == '-')
}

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

pub fn get(source_sys: &str, source_id: &str, domain: Option<&str>) -> Result<(), String> {
    let domain = require_domain(domain)?;
    let sys = source_sys.trim();
    let id = source_id.trim();
    if !is_safe_id(sys) {
        return Err(format!(
            "source_sys 仅允许 [A-Za-z0-9_-]+，实为「{source_sys}」"
        ));
    }
    if !is_safe_id(id) {
        return Err(format!(
            "source_id 仅允许 [A-Za-z0-9_-]+，实为「{source_id}」"
        ));
    }
    let base = whoami::base_url();
    let endpoint = format!(
        "{}/domains/{domain}/mapping/{sys}/{id}",
        base.trim_end_matches('/')
    );
    let body = ontology_read::fetch_text(&endpoint)?;
    print!("{body}");
    Ok(())
}
