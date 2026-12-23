//! 本体读取：`ontology list`（GET `/ontology`）与 `ontology get <slug>`（GET `/ontology/{slug}`）。
//!
//! 读面只读、公开免鉴权；基址取 `QTCLOUD_META_API_BASE_URL`（默认
//! `https://api.quanttide.com/qtcloud-meta`），与 `whoami`/`ontology update` 共用 HTTP 客户端。

use crate::paradigm::ontology;
use crate::whoami;

/// GET 网关并把响应体原样打印到 stdout；非成功按错误体报 `HTTP 状态：code：message`。
fn fetch_and_print(endpoint: &str) -> Result<(), String> {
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
        print!("{body}");
        return Ok(());
    }
    Err(format!(
        "HTTP {}：{}",
        status.as_u16(),
        whoami::describe_error(&body)
    ))
}

/// 执行 `ontology list`：GET `<基址>/ontology`，原样打印返回内容。
pub fn list() -> Result<(), String> {
    let base = whoami::base_url();
    let endpoint = format!("{}/ontology", base.trim_end_matches('/'));
    fetch_and_print(&endpoint)
}

/// 执行 `ontology get <slug>`：校验 slug 后 GET `<基址>/ontology/{slug}`，打印原文。
pub fn get(slug: &str) -> Result<(), String> {
    if !ontology::is_valid_slug(slug) {
        return Err(format!(
            "slug 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「{slug}」"
        ));
    }
    let base = whoami::base_url();
    let endpoint = format!("{}/ontology/{slug}", base.trim_end_matches('/'));
    fetch_and_print(&endpoint)
}
