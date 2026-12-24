//! 本体读取：`ontology list [--domain <domain>]`、`ontology get <slug> --domain <domain>`。
//!
//! 读面只读、公开免鉴权；基址取 `QTCLOUD_META_API_BASE_URL`（默认
//! `https://api.quanttide.com/qtcloud-meta`），与 `whoami`/`ontology update` 共用 HTTP 客户端。
//! 路径带域段：不给 `--domain` 的 `list` 查 `GET /domains` 列全部域，给了则
//! `GET /domains/{domain}/ontology` 只列该域本体；`get` 的 `--domain` 必填，走
//! `GET /domains/{domain}/ontology/{slug}`。

use crate::paradigm::ontology;
use crate::whoami;

/// GET 网关并返回响应体；非成功按错误体报 `HTTP 状态：code：message`。
pub(crate) fn fetch_text(endpoint: &str) -> Result<String, String> {
    let client = whoami::http_client()?;
    let response = client
        .get(endpoint)
        .send()
        .map_err(|error| format!("请求失败：{error}"))?;
    let status = response.status();
    let body = response.text().unwrap_or_default();
    if status.is_success() {
        if body.trim().is_empty() {
            return Err("服务端返回空响应体".to_string());
        }
        return Ok(body);
    }
    Err(format!(
        "HTTP {}：{}",
        status.as_u16(),
        whoami::describe_error(&body)
    ))
}

/// GET 网关并把响应体原样打印到 stdout。
fn fetch_and_print(endpoint: &str) -> Result<(), String> {
    let body = fetch_text(endpoint)?;
    print!("{body}");
    Ok(())
}

/// 执行 `ontology list [--domain <domain>]`：不给域时 GET `<基址>/domains` 列全部域，
/// 给了域则 GET `<基址>/domains/{domain}/ontology` 只列该域，原样打印返回内容。
pub fn list(domain: Option<&str>) -> Result<(), String> {
    let base = whoami::base_url();
    let base = base.trim_end_matches('/');
    let endpoint = match domain.map(str::trim).filter(|value| !value.is_empty()) {
        Some(domain) => {
            if !ontology::is_valid_domain(domain) {
                return Err(format!(
                    "domain 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「{domain}」"
                ));
            }
            format!("{base}/domains/{domain}/ontology")
        }
        None => format!("{base}/domains"),
    };
    fetch_and_print(&endpoint)
}

/// 执行 `ontology get <slug> --domain <domain>`：校验域与 slug 后 GET
/// `<基址>/domains/{domain}/ontology/{slug}`，打印原文。
pub fn get(slug: &str, domain: Option<&str>) -> Result<(), String> {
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
    if !ontology::is_valid_slug(slug) {
        return Err(format!(
            "slug 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「{slug}」"
        ));
    }
    let base = whoami::base_url();
    let endpoint = format!(
        "{}/domains/{domain}/ontology/{slug}",
        base.trim_end_matches('/')
    );
    fetch_and_print(&endpoint)
}
