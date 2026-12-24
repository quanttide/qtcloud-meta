//! 黄金记录校验：读本地黄金记录 JSON，按本体逐条核字段与来源。
//!
//! `qtcloud-meta golden validate <黄金记录.json…>` 只做本地计算与校验，不提交、
//! 不联网、不写对象存储；提交走 `qtcloud-meta golden create`（POST 到 provider，
//! 校验与合并由服务端处理）。校验口径对齐 provider 规格
//! 第 5.2 节的黄金记录形状与第 4 节的本体子集：
//!
//! - `mdm_id` 必填，形如 `MDM-<1–2位大写字母>-{6位数字}`；
//! - 属性字段与 `mdm_id` / `sources` / `updated_at` 同层，按本体核必填、类型
//!   （`string` / `enum` / `list`，list 须为非空字符串数组）、枚举取值、`pattern` 与通用约束；
//! - `sources[]` 必填非空，每项 `sys` / `id` 必填且只允许 `[A-Za-z0-9_-]+`，
//!   `synced_at` 必填且为 RFC3339 形；
//! - `updated_at` 必填且为 RFC3339 形。
//!
//! 本体来源：默认 `examples/ontology/category.yaml`（当前目录向上找文件，找不到
//! 回落内建快照，与现有装载机制同口径），可用 `--ontology <本体.yaml>` 指定。
//! 报告走 [`crate::paradigm::common::Report`]，结果挂在 `results.golden`；
//! `--strict` 与 `ontology validate` 同口径：有不合规即非零退出。

use std::collections::HashSet;
use std::path::{Path, PathBuf};
use std::sync::LazyLock;

use regex::Regex;
use serde::Serialize;
use serde_json::Value;

use crate::paradigm::common::{
    Report, Results, Step, StepStatus, find_table_file, render_json, render_markdown,
};
use crate::paradigm::ontology::{self, ConstraintRule, OntologyValidation, Violation};

/// 默认本体文件：仓库内 `examples/ontology/category.yaml` 正本。
const DEFAULT_ONTOLOGY_SUBDIR: &str = "examples/ontology";
const DEFAULT_ONTOLOGY_FILE: &str = "category.yaml";

/// mdm_id 形状：`MDM-<1–2位大写字母>-<6位数字>`。
static MDM_ID_RE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"^MDM-[A-Z]{1,2}-\d{6}$").expect("mdm_id 正则应能编译"));

/// RFC3339 形状：日期 T 时间，带小数秒可选，时区 Z 或 ±HH:MM。
static RFC3339_RE: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$")
        .expect("RFC3339 正则应能编译")
});

// ───────────────────────── 本体规则 ─────────────────────────

/// 一条属性规则：从已校验通过的本体解析出的校验依据。
#[derive(Debug, Clone)]
pub struct AttributeRule {
    pub name: String,
    pub typ: String,
    pub required: bool,
    pub pattern: Option<String>,
    pub regex: Option<Regex>,
    pub values: Option<Vec<String>>,
}

/// 一条约束：原文加解析出的规则。
#[derive(Debug, Clone)]
pub struct GoldenConstraint {
    pub text: String,
    pub rule: ConstraintRule,
}

/// 一份本体的黄金记录校验规则。
#[derive(Debug, Clone)]
pub struct GoldenRules {
    pub entity: String,
    pub identity_by: String,
    pub attributes: Vec<AttributeRule>,
    pub constraints: Vec<GoldenConstraint>,
}

/// 把已通过 `ontology validate` 的校验结果转成黄金记录校验规则。
pub fn rules_from_ontology(checked: &OntologyValidation) -> Result<GoldenRules, String> {
    let identity_by = checked
        .identity
        .as_ref()
        .and_then(|identity| identity.by.clone())
        .unwrap_or_default();
    let mut attributes = Vec::with_capacity(checked.attributes.len());
    for attr in &checked.attributes {
        let regex = match &attr.pattern {
            Some(pattern) => Some(
                Regex::new(pattern)
                    .map_err(|error| format!("属性 {} 的 pattern 编译失败：{error}", attr.name))?,
            ),
            None => None,
        };
        attributes.push(AttributeRule {
            name: attr.name.clone(),
            typ: attr.typ.clone().unwrap_or_default(),
            required: attr.required.unwrap_or(false),
            pattern: attr.pattern.clone(),
            regex,
            values: attr.values.clone(),
        });
    }
    let mut constraints = Vec::with_capacity(checked.constraints.len());
    for text in &checked.constraints {
        let rule = ontology::parse_constraint(text)
            .map_err(|error| format!("本体约束解析失败：{error}"))?;
        constraints.push(GoldenConstraint {
            text: text.clone(),
            rule,
        });
    }
    Ok(GoldenRules {
        entity: checked.entity.clone().unwrap_or_default(),
        identity_by,
        attributes,
        constraints,
    })
}

/// 装载本体：显式路径优先；否则向上找 `examples/ontology/category.yaml`，
/// 找不到回落内建快照。先按本体子集规则自检，不合规直接报错。
pub fn load_ontology(explicit: Option<&Path>) -> Result<(GoldenRules, String), String> {
    let (text, source) = match explicit {
        Some(path) => {
            let text = std::fs::read_to_string(path)
                .map_err(|e| format!("读取 {} 失败：{e}", path.display()))?;
            (text, path.display().to_string())
        }
        None => match find_table_file(DEFAULT_ONTOLOGY_SUBDIR, DEFAULT_ONTOLOGY_FILE) {
            Some(path) => {
                let text = std::fs::read_to_string(&path)
                    .map_err(|e| format!("读取 {} 失败：{e}", path.display()))?;
                (text, path.display().to_string())
            }
            None => (
                ontology::builtin_ontology("category")
                    .expect("内建 category 本体应在")
                    .text
                    .to_string(),
                "内置快照（当前目录向上未找到 examples/ontology/category.yaml）".to_string(),
            ),
        },
    };

    let checked = ontology::validate_text(&source, &text)?;
    if !checked.valid {
        return Err(format!(
            "本体不合规（{} 处）：先跑 qtcloud-meta ontology validate {} 检查",
            checked.violations.len(),
            source
        ));
    }
    let rules = rules_from_ontology(&checked)?;
    Ok((rules, source))
}

/// 从 provider 取一份本体当校验规则（读面公开免鉴权）。
pub fn load_ontology_from_provider(
    domain: &str,
    entity: &str,
) -> Result<(GoldenRules, String), String> {
    if !ontology::is_valid_domain(domain) {
        return Err(format!(
            "domain 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「{domain}」"
        ));
    }
    if !ontology::is_valid_slug(entity) {
        return Err(format!(
            "slug 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「{entity}」"
        ));
    }
    let base = crate::whoami::base_url();
    let endpoint = format!(
        "{}/domains/{domain}/ontology/{entity}",
        base.trim_end_matches('/')
    );
    let text = crate::ontology_read::fetch_text(&endpoint)?;
    let source = format!("服务端 {domain}/ontology/{entity}");
    let checked = ontology::validate_text(&source, &text)?;
    if !checked.valid {
        return Err(format!(
            "服务端本体不合规（{} 处）：先跑 qtcloud-meta ontology validate 检查",
            checked.violations.len()
        ));
    }
    let rules = rules_from_ontology(&checked)?;
    Ok((rules, source))
}

// ───────────────────────── 报告数据 ─────────────────────────

/// 一条黄金记录的校验结果。
#[derive(Debug, Clone, Serialize)]
pub struct GoldenValidation {
    pub file: String,
    pub valid: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub mdm_id: Option<String>,
    pub violations: Vec<Violation>,
}

/// 黄金记录校验汇总：条数、合规与不合规、不合规项总数，以及逐条结果。
#[derive(Debug, Clone, Serialize)]
pub struct GoldenValidatedInfo {
    pub ontology: String,
    pub pending: bool,
    pub count: usize,
    pub passed: usize,
    pub failed: usize,
    pub violations: usize,
    pub validations: Vec<GoldenValidation>,
}

/// CLI 选项。
pub struct Options {
    pub ontology: Option<PathBuf>,
    pub pending: bool,
    pub domain: Option<String>,
    pub entity: Option<String>,
    pub format: String,
    pub out: Option<PathBuf>,
    pub strict: bool,
}

// ───────────────────────── 校验 ─────────────────────────

pub(crate) fn is_safe_id(s: &str) -> bool {
    !s.is_empty()
        && s.chars()
            .all(|r| r.is_ascii_alphanumeric() || r == '_' || r == '-')
}

pub(crate) fn is_mdm_id(s: &str) -> bool {
    MDM_ID_RE.is_match(s)
}

fn is_rfc3339(s: &str) -> bool {
    RFC3339_RE.is_match(s)
}

fn json_kind(value: &Value) -> &'static str {
    match value {
        Value::Null => "空",
        Value::Bool(_) => "布尔",
        Value::Number(_) => "数字",
        Value::String(_) => "字符串",
        Value::Array(_) => "数组",
        Value::Object(_) => "对象",
    }
}

fn push(violations: &mut Vec<Violation>, rule: &str, field: &str, reason: String) {
    violations.push(Violation {
        rule: rule.to_string(),
        field: field.to_string(),
        reason,
    });
}

fn string_field<'a>(obj: &'a serde_json::Map<String, Value>, name: &str) -> &'a str {
    obj.get(name).and_then(Value::as_str).unwrap_or_default()
}

/// 值是否算「空」：缺失、null、空白字符串或空数组。
fn is_empty_value(obj: &serde_json::Map<String, Value>, name: &str) -> bool {
    match obj.get(name) {
        None | Some(Value::Null) => true,
        Some(Value::String(text)) => text.trim().is_empty(),
        Some(Value::Array(items)) => items.is_empty(),
        Some(_) => false,
    }
}

/// 读顶层必填字符串：缺失 / null / 空白记 required，非字符串记 format。
fn read_required_string(
    obj: &serde_json::Map<String, Value>,
    name: &str,
    field: &str,
    violations: &mut Vec<Violation>,
) -> Option<String> {
    match obj.get(name) {
        None | Some(Value::Null) => {
            push(violations, "required", field, format!("{name} 必填"));
            None
        }
        Some(Value::String(text)) => {
            if text.trim().is_empty() {
                push(violations, "required", field, format!("{name} 必填"));
                None
            } else {
                Some(text.clone())
            }
        }
        Some(_) => {
            push(violations, "format", field, format!("{name} 必须为字符串"));
            None
        }
    }
}

/// 按本体校验属性字段与通用约束、识别字段。
fn validate_attributes(
    obj: &serde_json::Map<String, Value>,
    rules: &GoldenRules,
    violations: &mut Vec<Violation>,
) {
    let mut reported: HashSet<String> = HashSet::new();

    for attr in &rules.attributes {
        match obj.get(&attr.name) {
            None | Some(Value::Null) => {
                if attr.required {
                    push(
                        violations,
                        "required",
                        &attr.name,
                        format!("{} 必填", attr.name),
                    );
                    reported.insert(attr.name.clone());
                }
            }
            Some(value) if attr.typ == "list" => match value {
                Value::Array(items) => {
                    if items.is_empty() && attr.required {
                        push(
                            violations,
                            "required",
                            &attr.name,
                            format!("{} 必填", attr.name),
                        );
                        reported.insert(attr.name.clone());
                    }
                    for (index, item) in items.iter().enumerate() {
                        match item {
                            Value::String(text) if !text.trim().is_empty() => {}
                            Value::String(_) => push(
                                violations,
                                "type",
                                &attr.name,
                                format!("{}[{index}] 元素不能为空", attr.name),
                            ),
                            other => push(
                                violations,
                                "type",
                                &attr.name,
                                format!(
                                    "{}[{index}] 必须是字符串，实为{}",
                                    attr.name,
                                    json_kind(other)
                                ),
                            ),
                        }
                    }
                }
                other => {
                    push(
                        violations,
                        "type",
                        &attr.name,
                        format!(
                            "{} 类型应为 list（字符串数组），实为{}",
                            attr.name,
                            json_kind(other)
                        ),
                    );
                    reported.insert(attr.name.clone());
                }
            },
            Some(Value::String(text)) => {
                if text.trim().is_empty() {
                    if attr.required {
                        push(
                            violations,
                            "required",
                            &attr.name,
                            format!("{} 必填", attr.name),
                        );
                        reported.insert(attr.name.clone());
                    }
                    continue;
                }
                if attr.typ == "enum"
                    && let Some(values) = &attr.values
                    && !values.iter().any(|value| value == text)
                {
                    push(
                        violations,
                        "enum",
                        &attr.name,
                        format!("{} 取值不在枚举范围内：{}", attr.name, text),
                    );
                }
                if let (Some(pattern), Some(regex)) = (&attr.pattern, &attr.regex)
                    && !regex.is_match(text)
                {
                    push(
                        violations,
                        "pattern",
                        &attr.name,
                        format!("{} 不匹配正则 {}", attr.name, pattern),
                    );
                }
            }
            Some(other) => {
                push(
                    violations,
                    "type",
                    &attr.name,
                    format!(
                        "{} 类型应为 {}，实为{}",
                        attr.name,
                        attr.typ,
                        json_kind(other)
                    ),
                );
                reported.insert(attr.name.clone());
            }
        }
    }

    for constraint in &rules.constraints {
        match &constraint.rule {
            ConstraintRule::NotEmpty { attr } => {
                if is_empty_value(obj, attr) && !reported.contains(attr.as_str()) {
                    push(violations, "constraint", attr, constraint.text.clone());
                }
            }
            ConstraintRule::RequiredWhen {
                when_attr,
                when_value,
                attr,
            } => {
                if string_field(obj, when_attr) == when_value.as_str()
                    && is_empty_value(obj, attr)
                    && !reported.contains(attr.as_str())
                {
                    push(violations, "constraint", attr, constraint.text.clone());
                }
            }
        }
    }

    let by = &rules.identity_by;
    if !by.is_empty() && string_field(obj, by).trim().is_empty() && !reported.contains(by) {
        push(violations, "identity", by, format!("识别字段缺失：{by}"));
    }
}

fn validate_source_item(index: usize, item: &Value, violations: &mut Vec<Violation>) {
    let prefix = format!("sources[{index}]");
    let Some(obj) = item.as_object() else {
        push(
            violations,
            "type",
            &prefix,
            format!("来源项必为对象，实为{}", json_kind(item)),
        );
        return;
    };

    for name in ["sys", "id"] {
        let field = format!("{prefix}.{name}");
        if let Some(value) = read_required_string(obj, name, &field, violations)
            && !is_safe_id(&value)
        {
            push(
                violations,
                "format",
                &field,
                format!("{name} 仅允许 [A-Za-z0-9_-]+，实为「{value}」"),
            );
        }
    }

    let field = format!("{prefix}.synced_at");
    if let Some(value) = read_required_string(obj, "synced_at", &field, violations)
        && !is_rfc3339(&value)
    {
        push(
            violations,
            "format",
            &field,
            format!("synced_at 须为 RFC3339 时间，实为「{value}」"),
        );
    }
}

fn validate_sources(obj: &serde_json::Map<String, Value>, violations: &mut Vec<Violation>) {
    match obj.get("sources") {
        None | Some(Value::Null) => push(
            violations,
            "required",
            "sources",
            "sources 必填且不能为空".to_string(),
        ),
        Some(Value::Array(items)) if items.is_empty() => push(
            violations,
            "required",
            "sources",
            "sources 必填且不能为空".to_string(),
        ),
        Some(Value::Array(items)) => {
            for (index, item) in items.iter().enumerate() {
                validate_source_item(index, item, violations);
            }
        }
        Some(other) => push(
            violations,
            "type",
            "sources",
            format!("sources 必须为数组，实为{}", json_kind(other)),
        ),
    }
}

fn validate_mdm_id(
    obj: &serde_json::Map<String, Value>,
    violations: &mut Vec<Violation>,
) -> Option<String> {
    match obj.get("mdm_id") {
        None | Some(Value::Null) => {
            push(violations, "mdm_id", "mdm_id", "mdm_id 必填".to_string());
            None
        }
        Some(Value::String(text)) if text.trim().is_empty() => {
            push(violations, "mdm_id", "mdm_id", "mdm_id 必填".to_string());
            None
        }
        Some(Value::String(text)) if !is_mdm_id(text) => {
            push(
                violations,
                "mdm_id",
                "mdm_id",
                format!("mdm_id 应形如 MDM-<1–2位大写字母>-{{6位数字}}，实为「{text}」"),
            );
            None
        }
        Some(Value::String(text)) => Some(text.clone()),
        Some(other) => {
            push(
                violations,
                "format",
                "mdm_id",
                format!("mdm_id 必须为字符串，实为{}", json_kind(other)),
            );
            None
        }
    }
}

/// 校验一条黄金记录值：mdm_id、本体属性、sources[] 与 updated_at。
pub fn validate_value(label: String, value: &Value, rules: &GoldenRules) -> GoldenValidation {
    let mut violations = Vec::new();
    let mut mdm_id = None;

    let Some(obj) = value.as_object() else {
        push(
            &mut violations,
            "type",
            "(根)",
            format!("黄金记录必须是 JSON 对象，实为{}", json_kind(value)),
        );
        return GoldenValidation {
            file: label,
            valid: false,
            mdm_id,
            violations,
        };
    };

    mdm_id = validate_mdm_id(obj, &mut violations);
    validate_attributes(obj, rules, &mut violations);
    let sources_is_list = rules
        .attributes
        .iter()
        .any(|attr| attr.name == "sources" && attr.typ == "list");
    if !sources_is_list {
        validate_sources(obj, &mut violations);
    }

    if let Some(updated_at) = read_required_string(obj, "updated_at", "updated_at", &mut violations)
        && !is_rfc3339(&updated_at)
    {
        push(
            &mut violations,
            "format",
            "updated_at",
            format!("updated_at 须为 RFC3339 时间，实为「{updated_at}」"),
        );
    }

    let valid = violations.is_empty();
    GoldenValidation {
        file: label,
        valid,
        mdm_id,
        violations,
    }
}

/// 读一份文本：对象算一条，数组拆成多条；解析失败或空数组记不合规项。
pub fn validate_text(label: &str, text: &str, rules: &GoldenRules) -> Vec<GoldenValidation> {
    let value: Value = match serde_json::from_str(text) {
        Ok(value) => value,
        Err(error) => {
            return vec![invalid_json(label, format!("JSON 解析失败：{error}"))];
        }
    };
    match value {
        Value::Array(items) => {
            if items.is_empty() {
                return vec![invalid_json(label, "黄金记录数组为空".to_string())];
            }
            items
                .iter()
                .enumerate()
                .map(|(index, item)| validate_value(format!("{label}[{index}]"), item, rules))
                .collect()
        }
        other => vec![validate_value(label.to_string(), &other, rules)],
    }
}

/// 校验待判数据的外壳：source_sys / source_id / 可选 synced_at / data。
fn validate_pending_envelope(
    obj: &serde_json::Map<String, Value>,
    violations: &mut Vec<Violation>,
) {
    for name in ["source_sys", "source_id"] {
        if let Some(value) = read_required_string(obj, name, name, violations)
            && !is_safe_id(&value)
        {
            push(
                violations,
                "format",
                name,
                format!("{name} 仅允许 [A-Za-z0-9_-]+，实为「{value}」"),
            );
        }
    }
    if let Some(raw) = obj.get("synced_at")
        && !raw.is_null()
        && !raw.is_string()
    {
        push(
            violations,
            "format",
            "synced_at",
            "synced_at 必须为字符串".to_string(),
        );
    }
    match obj.get("data") {
        None | Some(Value::Null) => push(violations, "required", "data", "data 必填".to_string()),
        Some(Value::Object(_)) => {}
        Some(other) => push(
            violations,
            "type",
            "data",
            format!("data 必须为属性对象，实为{}", json_kind(other)),
        ),
    }
}

/// 校验一条待判数据：外壳 `{source_sys, source_id, data}` + 本体属性与约束。
pub fn validate_pending_value(
    label: String,
    value: &Value,
    rules: &GoldenRules,
) -> GoldenValidation {
    let mut violations = Vec::new();
    let Some(obj) = value.as_object() else {
        push(
            &mut violations,
            "type",
            "(根)",
            format!("待判数据必须是 JSON 对象，实为{}", json_kind(value)),
        );
        return GoldenValidation {
            file: label,
            valid: false,
            mdm_id: None,
            violations,
        };
    };

    validate_pending_envelope(obj, &mut violations);
    if let Some(Value::Object(data)) = obj.get("data") {
        validate_attributes(data, rules, &mut violations);
    }
    GoldenValidation {
        file: label,
        valid: violations.is_empty(),
        mdm_id: None,
        violations,
    }
}

/// 读一份待判数据文本：对象算一条，数组拆成多条；解析失败或空数组记不合规项。
pub fn validate_pending_text(
    label: &str,
    text: &str,
    rules: &GoldenRules,
) -> Vec<GoldenValidation> {
    let value: Value = match serde_json::from_str(text) {
        Ok(value) => value,
        Err(error) => {
            return vec![invalid_json(label, format!("JSON 解析失败：{error}"))];
        }
    };
    match value {
        Value::Array(items) => {
            if items.is_empty() {
                return vec![invalid_json(label, "待判数据数组为空".to_string())];
            }
            items
                .iter()
                .enumerate()
                .map(|(index, item)| {
                    validate_pending_value(format!("{label}[{index}]"), item, rules)
                })
                .collect()
        }
        other => vec![validate_pending_value(label.to_string(), &other, rules)],
    }
}

fn invalid_json(label: &str, reason: String) -> GoldenValidation {
    GoldenValidation {
        file: label.to_string(),
        valid: false,
        mdm_id: None,
        violations: vec![Violation {
            rule: "invalid_json".to_string(),
            field: "(根)".to_string(),
            reason,
        }],
    }
}

/// 展开命令行输入：目录读其中全部 `.json`（按文件名排序），文件直接读。
fn collect_validations(
    inputs: &[PathBuf],
    rules: &GoldenRules,
    pending: bool,
) -> Result<Vec<GoldenValidation>, String> {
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
                if pending {
                    all.extend(validate_pending_text(&label, &text, rules));
                } else {
                    all.extend(validate_text(&label, &text, rules));
                }
            }
        } else {
            let text = std::fs::read_to_string(input)
                .map_err(|e| format!("读取 {} 失败：{e}", input.display()))?;
            let label = input.display().to_string();
            if pending {
                all.extend(validate_pending_text(&label, &text, rules));
            } else {
                all.extend(validate_text(&label, &text, rules));
            }
        }
    }
    Ok(all)
}

// ───────────────────────── 报告 ─────────────────────────

/// 装配报告：三步轨迹（装载、校验、结论）+ 黄金记录校验结果。
pub fn build_report(
    category: String,
    ontology: String,
    validations: Vec<GoldenValidation>,
) -> Report {
    build_report_mode(category, ontology, validations, false)
}

/// 装配待判数据校验报告（与黄金记录报告同版，仅文案与摘要不同）。
pub fn build_pending_report(
    category: String,
    ontology: String,
    validations: Vec<GoldenValidation>,
) -> Report {
    build_report_mode(category, ontology, validations, true)
}

fn build_report_mode(
    category: String,
    ontology: String,
    validations: Vec<GoldenValidation>,
    pending: bool,
) -> Report {
    let count = validations.len();
    let passed = validations.iter().filter(|v| v.valid).count();
    let failed = count - passed;
    let violations: usize = validations.iter().map(|v| v.violations.len()).sum();

    let (load_note, check_note) = if pending {
        (
            format!("读取 {count} 条待判数据；本体来源：{ontology}"),
            "逐条核外壳 source_sys/source_id/data 与本体属性（required/type/enum/pattern/通用约束）"
                .to_string(),
        )
    } else {
        (
            format!("读取 {count} 条黄金记录；本体来源：{ontology}"),
            "逐条核 mdm_id、本体属性（required/type/enum/pattern/通用约束）、sources[] 与 updated_at"
                .to_string(),
        )
    };

    let mut conclusion = if pending {
        vec![
            if failed == 0 {
                format!(
                    "{count} 条待判数据全部合规：source_sys/source_id 外壳与本体属性、约束都通过。"
                )
            } else {
                format!(
                    "{count} 条待判数据：合规 {passed}，不合规 {failed}，不合规项 {violations} 处。"
                )
            },
            "不合规项按规则、字段、原因逐条列在下面；改待判数据后复跑即接上。".to_string(),
            "校验只读本地待判数据，不提交；通过后按 --domain/--entity 用 golden create 提交，最终验收在服务端。"
                .to_string(),
        ]
    } else {
        vec![
            if failed == 0 {
                format!(
                    "{count} 条黄金记录全部合规：mdm_id、本体属性、sources[] 与 updated_at 都通过。"
                )
            } else {
                format!(
                    "{count} 条黄金记录：合规 {passed}，不合规 {failed}，不合规项 {violations} 处。"
                )
            },
            "不合规项按规则、字段、原因逐条列在下面；改黄金记录后复跑即接上。".to_string(),
            "校验只读本地黄金记录，不提交、不写入对象存储；提交用 golden create，处理后由服务端完成。"
                .to_string(),
        ]
    };
    conclusion.push(
        "本体来源缺省是 examples/ontology/category.yaml（meta/category）；跨域校验用 --domain/--entity 从服务端取本体，或用 --ontology 指定。"
            .to_string(),
    );
    if failed > 0 {
        conclusion.push(
            "判据正本：docs/dev-guide/provider.md 第 5.2 节黄金记录字段与第 4 节本体子集。"
                .to_string(),
        );
    }

    let info = GoldenValidatedInfo {
        ontology: ontology.clone(),
        pending,
        count,
        passed,
        failed,
        violations,
        validations,
    };

    Report {
        category,
        from: None,
        to: None,
        source: None,
        trace: vec![
            Step {
                name: "装载".to_string(),
                status: StepStatus::Done,
                note: Some(load_note),
            },
            Step {
                name: "校验".to_string(),
                status: StepStatus::Done,
                note: Some(check_note),
            },
            Step {
                name: "结论".to_string(),
                status: StepStatus::Done,
                note: None,
            },
        ],
        results: Results {
            loaded: None,
            analyzed: None,
            translation: None,
            calibrated: None,
            validated: None,
            golden: Some(info),
        },
        relations: Vec::new(),
        conclusion,
        pending: None,
    }
}

// ───────────────────────── CLI 入口 ─────────────────────────

/// 选本体规则：`--ontology` 文件、`--domain/--entity` 服务端本体、或缺省本地快照三选一。
fn load_rules(options: &Options) -> Result<(GoldenRules, String), String> {
    let domain = options
        .domain
        .as_deref()
        .map(str::trim)
        .filter(|value| !value.is_empty());
    let entity = options
        .entity
        .as_deref()
        .map(str::trim)
        .filter(|value| !value.is_empty());
    match (options.ontology.as_deref(), domain, entity) {
        (Some(_), Some(_), _) | (Some(_), _, Some(_)) => {
            Err("--ontology 与 --domain/--entity 只能二选一".to_string())
        }
        (None, Some(domain), Some(entity)) => load_ontology_from_provider(domain, entity),
        (None, Some(_), None) | (None, None, Some(_)) => {
            Err("--domain 与 --entity 必须同时给出".to_string())
        }
        (Some(path), None, None) => load_ontology(Some(path)),
        (None, None, None) => load_ontology(None),
    }
}

/// 执行 `golden validate`：读本体 → 读本地文件逐条校验 → 渲染 → `--strict` 判定。
pub fn run(files: &[PathBuf], options: &Options) -> Result<(), String> {
    match options.format.as_str() {
        "md" | "json" => {}
        other => return Err(format!("未知输出格式 {other}，只支持 md 或 json")),
    }

    let (rules, ontology_source) = load_rules(options)?;
    let validations = collect_validations(files, &rules, options.pending)?;
    if validations.is_empty() {
        return Err(if options.pending {
            "没有可校验的待判数据".to_string()
        } else {
            "没有可校验的黄金记录".to_string()
        });
    }

    let category = match files {
        [one] => one.display().to_string(),
        many => format!(
            "{} 个{}来源",
            many.len(),
            if options.pending {
                "待判数据"
            } else {
                "黄金记录"
            }
        ),
    };
    let report = if options.pending {
        build_pending_report(category, ontology_source, validations)
    } else {
        build_report(category, ontology_source, validations)
    };
    let text = match options.format.as_str() {
        "md" => render_markdown(&report),
        _ => format!("{}\n", render_json(&report)?),
    };
    match &options.out {
        Some(path) => {
            std::fs::write(path, text).map_err(|e| format!("写入 {} 失败：{e}", path.display()))?;
        }
        None => print!("{text}"),
    }

    let failed = report
        .results
        .golden
        .as_ref()
        .map_or(0, |validated| validated.failed);
    if options.strict && failed > 0 {
        return Err(if options.pending {
            format!("严格模式：有 {failed} 条待判数据不合规")
        } else {
            format!("严格模式：有 {failed} 条黄金记录不合规")
        });
    }
    Ok(())
}

// ───────────────────────── 测试 ─────────────────────────

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    const SAMPLE: &str = include_str!("../examples/ontology/category.yaml");

    fn sample_rules() -> GoldenRules {
        let checked = ontology::validate_text("category.yaml", SAMPLE).expect("应能解析样例本体");
        assert!(checked.valid, "样例本体应合规：{:?}", checked.violations);
        rules_from_ontology(&checked).expect("应能转成规则")
    }

    fn validate_golden(value: Value) -> GoldenValidation {
        validate_value("demo.json".to_string(), &value, &sample_rules())
    }

    fn compliant() -> Value {
        json!({
            "mdm_id": "MDM-F-000001",
            "name": "Report",
            "label": "报告",
            "grid": "statement",
            "row": "过去",
            "col": "事件类",
            "sources": [
                {"sys": "gallery", "id": "Report", "synced_at": "2026-12-24T10:00:00Z"}
            ],
            "updated_at": "2026-12-24T10:00:00Z"
        })
    }

    /// 合规黄金记录全绿且报告挂在 golden 维。
    #[test]
    fn 合规黄金记录校验全绿且报告交代来源() {
        let validation = validate_golden(compliant());
        assert!(validation.valid, "{:?}", validation.violations);
        assert!(validation.violations.is_empty());
        assert_eq!(validation.mdm_id.as_deref(), Some("MDM-F-000001"));

        let report = build_report(
            "demo.json".to_string(),
            "examples/ontology/category.yaml".to_string(),
            vec![validation],
        );
        let golden = report.results.golden.as_ref().expect("黄金记录维在");
        assert_eq!(golden.count, 1);
        assert_eq!(golden.passed, 1);
        assert_eq!(golden.failed, 0);
        let markdown = render_markdown(&report);
        assert!(markdown.contains("黄金记录校验报告"));
        assert!(markdown.contains("1 条黄金记录全部合规"));
        assert!(markdown.contains("mdm_id：MDM-F-000001"));
    }

    /// mdm_id 前缀 1–2 位大写字母都认，形状不对或缺失都报得出。
    #[test]
    fn mdm_id格式错与缺失报出() {
        assert!(is_mdm_id("MDM-F-000001"));
        assert!(is_mdm_id("MDM-AB-000123"));
        assert!(!is_mdm_id("MDM-ABCD-000123"));
        assert!(!is_mdm_id("MDM-f-000001"));
        assert!(!is_mdm_id("MDM-F-00001"));

        let mut golden = compliant();
        golden["mdm_id"] = json!("MDM-F-123");
        let validation = validate_golden(golden);
        assert!(!validation.valid);
        let violation = validation
            .violations
            .iter()
            .find(|v| v.rule == "mdm_id")
            .expect("应报 mdm_id");
        assert_eq!(violation.field, "mdm_id");
        assert!(violation.reason.contains("MDM-<1–2位大写字母>-{6位数字}"));

        let mut missing = compliant();
        missing.as_object_mut().unwrap().remove("mdm_id");
        let validation = validate_golden(missing);
        assert!(
            validation
                .violations
                .iter()
                .any(|v| v.field == "mdm_id" && v.reason.contains("必填"))
        );
    }

    /// 属性违本体：必填、类型、枚举、pattern 逐条报出。
    #[test]
    fn 属性违本体逐条报出() {
        let missing_label = validate_golden(json!({
            "mdm_id": "MDM-F-000001",
            "name": "Report",
            "grid": "statement",
            "row": "过去",
            "col": "事件类",
            "sources": [{"sys": "gallery", "id": "Report", "synced_at": "2026-12-24T10:00:00Z"}],
            "updated_at": "2026-12-24T10:00:00Z"
        }));
        assert!(
            missing_label
                .violations
                .iter()
                .any(|v| v.rule == "required" && v.field == "label" && v.reason == "label 必填")
        );

        let bad_enum = validate_golden(json!({
            "mdm_id": "MDM-F-000001",
            "name": "Report",
            "label": "报告",
            "grid": "misc",
            "sources": [{"sys": "gallery", "id": "Report", "synced_at": "2026-12-24T10:00:00Z"}],
            "updated_at": "2026-12-24T10:00:00Z"
        }));
        let rules: Vec<&str> = bad_enum
            .violations
            .iter()
            .map(|v| v.rule.as_str())
            .collect();
        assert!(rules.contains(&"enum"), "grid 枚举：{rules:?}");

        let wrong_type = validate_golden(json!({
            "mdm_id": "MDM-F-000001",
            "name": "Report",
            "label": "报告",
            "grid": "statement",
            "row": 123,
            "sources": [{"sys": "gallery", "id": "Report", "synced_at": "2026-12-24T10:00:00Z"}],
            "updated_at": "2026-12-24T10:00:00Z"
        }));
        assert!(
            wrong_type
                .violations
                .iter()
                .any(|v| v.rule == "type" && v.field == "row")
        );

        let mut pattern_rules = sample_rules();
        let row_pattern = Regex::new("^[a-z]+$").expect("应能编译");
        for attr in &mut pattern_rules.attributes {
            if attr.name == "row" {
                attr.pattern = Some("^[a-z]+$".to_string());
                attr.regex = Some(row_pattern.clone());
            }
        }
        let pattern_value = validate_value("demo.json".to_string(), &compliant(), &pattern_rules);
        assert!(
            pattern_value
                .violations
                .iter()
                .any(|v| v.rule == "pattern" && v.field == "row")
        );
    }

    /// 通用约束与识别字段：可选属性为空时由约束拦下。
    #[test]
    fn 通用约束与识别字段报出() {
        let mut rules = sample_rules();
        for attr in &mut rules.attributes {
            if attr.name == "role" || attr.name == "label" || attr.name == "name" {
                attr.required = false;
            }
        }
        let mut violations = Vec::new();
        let value = json!({
            "mdm_id": "MDM-F-000001",
            "grid": "ungridded"
        });
        validate_attributes(
            value.as_object().expect("应是对象"),
            &rules,
            &mut violations,
        );
        let rule_names: Vec<&str> = violations.iter().map(|v| v.rule.as_str()).collect();
        assert_eq!(
            rule_names.iter().filter(|r| **r == "constraint").count(),
            2,
            "{violations:?}"
        );
        assert!(
            violations
                .iter()
                .any(|v| v.field == "role" && v.reason == "grid=ungridded 时 role 必填")
        );
        assert!(
            violations
                .iter()
                .any(|v| v.field == "label" && v.reason == "label 不可为空")
        );
        assert!(
            violations
                .iter()
                .any(|v| v.rule == "identity" && v.field == "name")
        );
    }

    /// sources[] 缺失、为空、来源项字段不合规与 updated_at 不合规都报得出。
    #[test]
    fn sources与updated_at逐项报出() {
        let mut no_sources = compliant();
        no_sources.as_object_mut().unwrap().remove("sources");
        let validation = validate_golden(no_sources);
        assert!(
            validation
                .violations
                .iter()
                .any(|v| v.rule == "required" && v.field == "sources")
        );

        let mut empty_sources = compliant();
        empty_sources["sources"] = json!([]);
        let validation = validate_golden(empty_sources);
        assert!(
            validation
                .violations
                .iter()
                .any(|v| v.rule == "required" && v.field == "sources")
        );

        let mut bad_source = compliant();
        bad_source["sources"] = json!([
            {"sys": "gallery/../x", "id": "C 100", "synced_at": "不是时间"}
        ]);
        let validation = validate_golden(bad_source);
        let fields: Vec<&str> = validation
            .violations
            .iter()
            .map(|v| v.field.as_str())
            .collect();
        assert!(fields.contains(&"sources[0].sys"), "{fields:?}");
        assert!(fields.contains(&"sources[0].id"), "{fields:?}");
        assert!(fields.contains(&"sources[0].synced_at"), "{fields:?}");

        let mut missing_sync = compliant();
        missing_sync["sources"] = json!([{"sys": "gallery", "id": "Report"}]);
        let validation = validate_golden(missing_sync);
        assert!(
            validation
                .violations
                .iter()
                .any(|v| v.field == "sources[0].synced_at" && v.reason.contains("必填"))
        );

        let mut bad_updated = compliant();
        bad_updated["updated_at"] = json!("2026-12-24 10:00:00");
        let validation = validate_golden(bad_updated);
        assert!(
            validation
                .violations
                .iter()
                .any(|v| v.field == "updated_at" && v.reason.contains("RFC3339"))
        );
    }

    /// 数组拆成多条，空数组与解析失败各自记不合规。
    #[test]
    fn 数组展开与解析失败记不合规() {
        let rules = sample_rules();
        let text = r#"[{"mdm_id":"MDM-F-000001","name":"Report","label":"报告","grid":"statement","row":"过去","col":"事件类","sources":[{"sys":"gallery","id":"1","synced_at":"2026-12-24T10:00:00Z"}],"updated_at":"2026-12-24T10:00:00Z"},
                       {"mdm_id":"MDM-F-000002","name":"Journal","label":"日志","grid":"statement","row":"现在","col":"事件类","sources":[],"updated_at":"2026-12-24T10:00:00Z"}]"#;
        let validations = validate_text("many.json", text, &rules);
        assert_eq!(validations.len(), 2);
        assert!(validations[0].valid, "{:?}", validations[0].violations);
        assert!(!validations[1].valid);
        assert_eq!(validations[1].file, "many.json[1]");
        assert!(
            validations[1]
                .violations
                .iter()
                .any(|v| v.rule == "required" && v.field == "sources")
        );

        let empty = validate_text("empty.json", "[]", &rules);
        assert_eq!(empty.len(), 1);
        assert_eq!(empty[0].violations[0].rule, "invalid_json");

        let broken = validate_text("broken.json", "{", &rules);
        assert_eq!(broken.len(), 1);
        assert_eq!(broken[0].violations[0].rule, "invalid_json");
    }

    /// list 属性：记录里必须是字符串数组，元素非空。
    #[test]
    fn list属性按字符串数组校验() {
        let text = r#"domain: meta
slug: tagtest
id_prefix: MDM-T-
entity: 标签
identity:
  by: name
  on_conflict: quarantine
attributes:
  name: {type: string, required: true, unique: true}
  tags: {type: list}
"#;
        let checked = ontology::validate_text("tagtest.yaml", text).expect("应能解析");
        assert!(checked.valid, "{:?}", checked.violations);
        let rules = rules_from_ontology(&checked).expect("应能转成规则");

        let good = json!({
            "mdm_id": "MDM-T-000001",
            "name": "示例",
            "tags": ["a", "b"],
            "sources": [{"sys": "gallery", "id": "1", "synced_at": "2026-12-24T10:00:00Z"}],
            "updated_at": "2026-12-24T10:00:00Z"
        });
        let validation = validate_value("demo.json".to_string(), &good, &rules);
        assert!(validation.valid, "{:?}", validation.violations);

        for bad_tags in [json!("not-list"), json!(["ok", 1]), json!([""])] {
            let bad = json!({
                "mdm_id": "MDM-T-000001",
                "name": "示例",
                "tags": bad_tags,
                "sources": [{"sys": "gallery", "id": "1", "synced_at": "2026-12-24T10:00:00Z"}],
                "updated_at": "2026-12-24T10:00:00Z"
            });
            let validation = validate_value("demo.json".to_string(), &bad, &rules);
            assert!(!validation.valid, "tags={bad_tags} 应不合规");
            assert!(
                validation
                    .violations
                    .iter()
                    .any(|v| v.rule == "type" && v.field == "tags"),
                "tags={bad_tags}: {:?}",
                validation.violations
            );
        }
    }

    /// 黄金记录本体把 sources 声明为 list 时按字符串数组核（不再要求来源对象）。
    #[test]
    fn 黄金记录本体sources按list字符串数组核() {
        let text = include_str!("../examples/ontology/golden.yaml");
        let checked = ontology::validate_text("golden.yaml", text).expect("应能解析");
        assert!(checked.valid, "{:?}", checked.violations);
        let rules = rules_from_ontology(&checked).expect("应能转成规则");
        let good = json!({
            "mdm_id": "MDM-G-000001",
            "entity": "category",
            "sources": ["gallery/Report"],
            "updated_at": "2026-12-24T10:00:00Z"
        });
        let validation = validate_value("demo.json".to_string(), &good, &rules);
        assert!(validation.valid, "{:?}", validation.violations);

        let bad = json!({
            "mdm_id": "MDM-G-000001",
            "entity": "category",
            "sources": [],
            "updated_at": "2026-12-24T10:00:00Z"
        });
        let validation = validate_value("demo.json".to_string(), &bad, &rules);
        assert!(
            validation
                .violations
                .iter()
                .any(|v| v.rule == "constraint" && v.field == "sources")
        );
    }

    /// 报告 golden 维与 JSON 同源，其它维留空。
    #[test]
    fn 报告挂在golden维且json同源() {
        let rules = sample_rules();
        let validations = validate_text("demo.json", &compliant().to_string(), &rules);
        let report = build_report(
            "demo.json".to_string(),
            "examples/ontology/category.yaml".to_string(),
            validations,
        );
        assert!(report.results.golden.is_some());
        assert!(report.results.validated.is_none());
        assert!(report.results.calibrated.is_none());
        let json = render_json(&report).expect("应能序列化");
        assert!(json.contains("\"golden\""));
        assert!(json.contains("\"valid\": true"));
        assert!(json.contains("MDM-F-000001"));
    }
}
