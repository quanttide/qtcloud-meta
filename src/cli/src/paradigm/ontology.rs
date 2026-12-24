//! 本体校验：按 `docs/dev-guide/provider.md` 第 4 节的本体子集规则逐项核。
//!
//! 一条命令收一份或多份本体 YAML（`ontology/category.yaml` 口径），判据正本是
//! provider 规格第 4 节：顶层 domain、slug 与 id_prefix 按格式声明（domain 与 slug
//! 一起唯一定位一份本体，slug 只在域内唯一），实体名必填非空
//! （不再硬编码），识别字段必须是 required + unique 的属性，`on_conflict` 只认
//! `quarantine`，属性只支持 `string` / `enum` / `list` 与 `required` / `unique` /
//! `pattern` / `values`，约束按通用语法解析（`<属性> 不可为空` 与
//! `<enum属性>=<取值> 时 <属性> 必填`）并核对属性与取值存在。`relations` 保留
//! 在文件里但不解析、不参与判定。
//!
//! 报告走 [`super::common::Report`]，结果挂在 `results.validated`；不合规项逐条
//! 列规则、字段与原因。合规则摘要写清解析出了什么：实体、识别字段、属性清单与
//! 约束。`--strict` 与 `property calibrate` 同口径：有不合规即非零退出。

use std::path::PathBuf;
use std::sync::LazyLock;

use regex::Regex;
use serde::Serialize;
use serde_yml::Value;

use super::common::{Report, Results, Step, StepStatus, render_json, render_markdown};

/// 属性子集允许的 type。
const ALLOWED_TYPES: [&str; 3] = ["string", "enum", "list"];

/// slug 形状：小写字母开头，只含小写字母、数字与连字符。
static SLUG_RE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"^[a-z][a-z0-9-]*$").expect("slug 正则应能编译"));

/// 域形状：与 slug 同形，`[a-z][a-z0-9-]*`。
static DOMAIN_RE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"^[a-z][a-z0-9-]*$").expect("domain 正则应能编译"));

/// 先行的两个域：`meta`（元云自己的范畴、本体、黄金记录）与 `pay`（支付云）。
pub const KNOWN_DOMAINS: [&str; 2] = ["meta", "pay"];

/// 先行域列表（给缺参数提示用）。
pub fn known_domains() -> Vec<&'static str> {
    KNOWN_DOMAINS.to_vec()
}

/// id_prefix 形状：`MDM-<1–2位大写字母>-`。
static ID_PREFIX_RE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"^MDM-[A-Z]{1,2}-$").expect("id_prefix 正则应能编译"));

/// 内建本体快照：三份自举本体（范畴、本体、黄金记录），都属 `meta` 域。
pub struct BuiltinOntology {
    pub domain: &'static str,
    pub slug: &'static str,
    pub file: &'static str,
    pub text: &'static str,
}

pub const BUILTIN_ONTOLOGIES: [BuiltinOntology; 3] = [
    BuiltinOntology {
        domain: "meta",
        slug: "category",
        file: "category.yaml",
        text: include_str!("../../examples/ontology/category.yaml"),
    },
    BuiltinOntology {
        domain: "meta",
        slug: "ontology",
        file: "ontology.yaml",
        text: include_str!("../../examples/ontology/ontology.yaml"),
    },
    BuiltinOntology {
        domain: "meta",
        slug: "golden",
        file: "golden.yaml",
        text: include_str!("../../examples/ontology/golden.yaml"),
    },
];

/// 按 slug 找内建本体。
pub fn builtin_ontology(slug: &str) -> Option<&'static BuiltinOntology> {
    BUILTIN_ONTOLOGIES
        .iter()
        .find(|ontology| ontology.slug == slug)
}

/// 内建本体可用的 slug 列表（给缺参数提示用）。
pub fn builtin_slugs() -> Vec<&'static str> {
    BUILTIN_ONTOLOGIES
        .iter()
        .map(|ontology| ontology.slug)
        .collect()
}

/// slug 是否合法（`[a-z][a-z0-9-]*`）。
pub fn is_valid_slug(slug: &str) -> bool {
    SLUG_RE.is_match(slug)
}

/// domain 是否合法（`[a-z][a-z0-9-]*`）。
pub fn is_valid_domain(domain: &str) -> bool {
    DOMAIN_RE.is_match(domain)
}

/// id_prefix 是否合法（`^MDM-[A-Z]{1,2}-$`）。
pub fn is_valid_id_prefix(prefix: &str) -> bool {
    ID_PREFIX_RE.is_match(prefix)
}

/// 从本体 YAML 原文取顶层字符串字段并校格式（`ontology update` 取 domain / slug 用）。
fn read_top_field(text: &str, key: &str, validate: fn(&str) -> bool) -> Result<String, String> {
    let document: Value = serde_yml::from_str(text).map_err(|e| format!("本体解析失败：{e}"))?;
    let root = document
        .as_mapping()
        .ok_or_else(|| "本体文件应是 YAML 映射".to_string())?;
    match root.get(key) {
        Some(Value::String(value)) if validate(value) => Ok(value.clone()),
        Some(Value::String(value)) => Err(format!(
            "{key} 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「{value}」"
        )),
        Some(other) => Err(format!("{key} 应为字符串，实为{}", kind_of(other))),
        None => Err(format!("缺少 {key}：本体文件顶层需有 {key} 字段")),
    }
}

/// 从本体 YAML 原文取 slug（`ontology update` 按 slug 路由用）。
pub fn read_slug(text: &str) -> Result<String, String> {
    read_top_field(text, "slug", is_valid_slug)
}

/// 从本体 YAML 原文取 domain（`ontology update` 按域路由用）。
pub fn read_domain(text: &str) -> Result<String, String> {
    read_top_field(text, "domain", is_valid_domain)
}

/// 属性定义允许的键。
const ALLOWED_ATTR_KEYS: [&str; 5] = ["type", "required", "unique", "pattern", "values"];

/// 约束语法解析结果：两种通用形态。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ConstraintRule {
    /// `<属性> 不可为空`
    NotEmpty { attr: String },
    /// `<enum属性>=<取值> 时 <属性> 必填`
    RequiredWhen {
        when_attr: String,
        when_value: String,
        attr: String,
    },
}

/// 解析一条约束文本：支持 `<属性> 不可为空` 与
/// `<enum属性>=<取值> 时 <属性> 必填` 两种语法，其余都算语法不合法。
pub fn parse_constraint(text: &str) -> Result<ConstraintRule, String> {
    let trimmed = text.trim();
    let tokens: Vec<&str> = trimmed.split_whitespace().collect();
    if tokens.len() == 2 && tokens[1] == "不可为空" && !tokens[0].contains('=') {
        return Ok(ConstraintRule::NotEmpty {
            attr: tokens[0].to_string(),
        });
    }
    if tokens.len() == 4
        && tokens[1] == "时"
        && tokens[3] == "必填"
        && let Some((when_attr, when_value)) = tokens[0].split_once('=')
        && !when_attr.is_empty()
        && !when_value.is_empty()
    {
        return Ok(ConstraintRule::RequiredWhen {
            when_attr: when_attr.to_string(),
            when_value: when_value.to_string(),
            attr: tokens[2].to_string(),
        });
    }
    Err(format!(
        "约束「{trimmed}」语法不合法：只支持「<属性> 不可为空」或「<enum属性>=<取值> 时 <属性> 必填」"
    ))
}

// ───────────────────────── 报告数据 ─────────────────────────

/// 一条不合规项：哪条规则、哪个字段、为什么。
#[derive(Debug, Clone, Serialize)]
pub struct Violation {
    pub rule: String,
    pub field: String,
    pub reason: String,
}

/// 属性清单里的一条，供合规报告交代解析出了什么。
#[derive(Debug, Clone, Serialize)]
pub struct AttributeInfo {
    pub name: String,
    #[serde(rename = "type", skip_serializing_if = "Option::is_none")]
    pub typ: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub required: Option<bool>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub unique: Option<bool>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub pattern: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub values: Option<Vec<String>>,
}

/// 识别规则的两项。
#[derive(Debug, Clone, Serialize)]
pub struct IdentityInfo {
    pub by: Option<String>,
    pub on_conflict: Option<String>,
}

/// 一份本体的校验结果。
#[derive(Debug, Clone, Serialize)]
pub struct OntologyValidation {
    pub file: String,
    pub valid: bool,
    pub domain: Option<String>,
    pub slug: Option<String>,
    pub entity: Option<String>,
    pub id_prefix: Option<String>,
    pub identity: Option<IdentityInfo>,
    pub attributes: Vec<AttributeInfo>,
    pub constraints: Vec<String>,
    pub violations: Vec<Violation>,
}

/// 校验汇总：文件数、合规与不合规、不合规项总数，以及逐份结果。
#[derive(Debug, Clone, Serialize)]
pub struct ValidatedInfo {
    pub files: usize,
    pub passed: usize,
    pub failed: usize,
    pub violations: usize,
    pub validations: Vec<OntologyValidation>,
}

/// CLI 选项。
pub struct Options {
    pub format: String,
    pub out: Option<PathBuf>,
    pub strict: bool,
}

// ───────────────────────── 校验 ─────────────────────────

fn kind_of(value: &Value) -> &'static str {
    match value {
        Value::Null => "空",
        Value::String(_) => "字符串",
        Value::Number(_) => "数字",
        Value::Bool(_) => "布尔",
        Value::Sequence(_) => "数组",
        Value::Mapping(_) => "映射",
        _ => "未知值",
    }
}

/// 单份本体文本 → 校验结果。结构问题记不合规项，YAML 解析失败才算命令错误。
pub fn validate_text(label: &str, text: &str) -> Result<OntologyValidation, String> {
    let document: Value =
        serde_yml::from_str(text).map_err(|e| format!("{label} 解析失败：{e}"))?;
    let mut validation = OntologyValidation {
        file: label.to_string(),
        valid: false,
        domain: None,
        slug: None,
        entity: None,
        id_prefix: None,
        identity: None,
        attributes: Vec::new(),
        constraints: Vec::new(),
        violations: Vec::new(),
    };

    let Some(root) = document.as_mapping() else {
        validation.violations.push(Violation {
            rule: "ontology".to_string(),
            field: "(根)".to_string(),
            reason: format!("本体文件应是 YAML 映射，实为{}", kind_of(&document)),
        });
        return Ok(validation);
    };

    // domain：必填且须匹配 [a-z][a-z0-9-]*；domain 与 slug 一起唯一定位一份本体。
    validation.domain = check_scalar_field(
        root,
        "domain",
        "domain",
        "[a-z][a-z0-9-]*",
        is_valid_domain,
        &mut validation.violations,
    );

    // slug：必填且须匹配 [a-z][a-z0-9-]*（只在域内唯一）。
    validation.slug = check_scalar_field(
        root,
        "slug",
        "slug",
        "[a-z][a-z0-9-]*",
        is_valid_slug,
        &mut validation.violations,
    );

    // id_prefix：必填且须匹配 ^MDM-[A-Z]{1,2}-$。
    validation.id_prefix = check_scalar_field(
        root,
        "id_prefix",
        "id_prefix",
        "^MDM-[A-Z]{1,2}-$",
        is_valid_id_prefix,
        &mut validation.violations,
    );

    // entity：必填非空字符串，域名不再硬编码。
    match root.get("entity") {
        Some(Value::String(entity)) => {
            validation.entity = Some(entity.clone());
            if entity.trim().is_empty() {
                validation.violations.push(Violation {
                    rule: "entity".to_string(),
                    field: "entity".to_string(),
                    reason: "实体名不能为空".to_string(),
                });
            }
        }
        Some(other) => validation.violations.push(Violation {
            rule: "entity".to_string(),
            field: "entity".to_string(),
            reason: format!("实体应是字符串，实为{}", kind_of(other)),
        }),
        None => validation.violations.push(Violation {
            rule: "entity".to_string(),
            field: "entity".to_string(),
            reason: "缺失：实体必填（非空字符串）".to_string(),
        }),
    }

    // attributes：逐属性核子集（type / required / unique / pattern / values）。
    let attributes_value = root.get("attributes");
    if let Some(value) = attributes_value {
        match value.as_mapping() {
            Some(map) => {
                for (key, definition) in map {
                    let info =
                        check_attribute(key.as_str(), definition, &mut validation.violations);
                    validation.attributes.push(info);
                }
            }
            None => {
                validation.violations.push(Violation {
                    rule: "attributes".to_string(),
                    field: "attributes".to_string(),
                    reason: format!("应为属性映射，实为{}", kind_of(value)),
                });
            }
        }
    } else {
        validation.violations.push(Violation {
            rule: "attributes".to_string(),
            field: "attributes".to_string(),
            reason: "缺失：应声明属性映射".to_string(),
        });
    }

    // identity：by 必须指向 required + unique 字段；on_conflict 只认 quarantine。
    validation.identity = check_identity(
        root.get("identity"),
        &validation.attributes,
        &mut validation.violations,
    );

    // constraints：按通用语法解析，并核对属性与枚举取值都存在。
    if let Some(value) = root.get("constraints") {
        match value.as_sequence() {
            Some(items) => {
                for (index, item) in items.iter().enumerate() {
                    let field = format!("constraints[{index}]");
                    match item.as_str() {
                        Some(text) => {
                            let text = text.trim();
                            match parse_constraint(text) {
                                Ok(rule) => {
                                    let problems =
                                        constraint_problems(&rule, &validation.attributes);
                                    if problems.is_empty() {
                                        validation.constraints.push(text.to_string());
                                    } else {
                                        for reason in problems {
                                            validation.violations.push(Violation {
                                                rule: "constraints".to_string(),
                                                field: field.clone(),
                                                reason,
                                            });
                                        }
                                    }
                                }
                                Err(reason) => validation.violations.push(Violation {
                                    rule: "constraints".to_string(),
                                    field,
                                    reason,
                                }),
                            }
                        }
                        None => validation.violations.push(Violation {
                            rule: "constraints".to_string(),
                            field,
                            reason: format!("约束应为字符串，实为{}", kind_of(item)),
                        }),
                    }
                }
            }
            None => validation.violations.push(Violation {
                rule: "constraints".to_string(),
                field: "constraints".to_string(),
                reason: format!("应为字符串列表，实为{}", kind_of(value)),
            }),
        }
    }

    // relations 保留在文件里，不解析、不参与判定。

    validation.valid = validation.violations.is_empty();
    Ok(validation)
}

fn check_scalar_field(
    root: &serde_yml::Mapping,
    key: &str,
    rule: &str,
    pattern: &str,
    validate: fn(&str) -> bool,
    violations: &mut Vec<Violation>,
) -> Option<String> {
    match root.get(key) {
        Some(Value::String(value)) => {
            if !validate(value) {
                violations.push(Violation {
                    rule: rule.to_string(),
                    field: key.to_string(),
                    reason: format!("{key} 应匹配 {pattern}，实为「{value}」"),
                });
            }
            Some(value.clone())
        }
        Some(other) => {
            violations.push(Violation {
                rule: rule.to_string(),
                field: key.to_string(),
                reason: format!("{key} 应是字符串，实为{}", kind_of(other)),
            });
            None
        }
        None => {
            violations.push(Violation {
                rule: rule.to_string(),
                field: key.to_string(),
                reason: format!("缺失：应声明 {key}（{pattern}）"),
            });
            None
        }
    }
}

fn check_attribute(
    name: &str,
    definition: &Value,
    violations: &mut Vec<Violation>,
) -> AttributeInfo {
    let mut info = AttributeInfo {
        name: name.to_string(),
        typ: None,
        required: None,
        unique: None,
        pattern: None,
        values: None,
    };
    let Some(map) = definition.as_mapping() else {
        violations.push(Violation {
            rule: "attributes".to_string(),
            field: format!("attributes.{name}"),
            reason: format!(
                "属性定义应为映射（type / required / unique / pattern / values），实为{}",
                kind_of(definition)
            ),
        });
        return info;
    };

    for key in map.keys() {
        let key_text = key.as_str();
        if !ALLOWED_ATTR_KEYS.contains(&key_text) {
            violations.push(Violation {
                rule: "attributes.keys".to_string(),
                field: format!("attributes.{name}.{key_text}"),
                reason: "本体子集只支持 type、required、unique、pattern、values".to_string(),
            });
        }
    }

    match map.get("type") {
        Some(Value::String(typ)) => {
            if !ALLOWED_TYPES.contains(&typ.as_str()) {
                violations.push(Violation {
                    rule: "attributes.type".to_string(),
                    field: format!("attributes.{name}.type"),
                    reason: format!("仅支持 string、enum 或 list，实为「{typ}」"),
                });
            }
            info.typ = Some(typ.clone());
        }
        Some(other) => {
            violations.push(Violation {
                rule: "attributes.type".to_string(),
                field: format!("attributes.{name}.type"),
                reason: format!("应为字符串 string、enum 或 list，实为{}", kind_of(other)),
            });
        }
        None => violations.push(Violation {
            rule: "attributes.type".to_string(),
            field: format!("attributes.{name}.type"),
            reason: "缺失：仅支持 string、enum 或 list".to_string(),
        }),
    }

    for (key, label) in [("required", "required"), ("unique", "unique")] {
        if let Some(value) = map.get(key) {
            match value.as_bool() {
                Some(flag) => {
                    if key == "required" {
                        info.required = Some(flag);
                    } else {
                        info.unique = Some(flag);
                    }
                }
                None => violations.push(Violation {
                    rule: format!("attributes.{label}"),
                    field: format!("attributes.{name}.{key}"),
                    reason: format!("应为布尔值，实为{}", kind_of(value)),
                }),
            }
        }
    }

    if let Some(value) = map.get("pattern") {
        match value.as_str() {
            Some(pattern) => {
                if let Err(error) = Regex::new(pattern) {
                    violations.push(Violation {
                        rule: "attributes.pattern".to_string(),
                        field: format!("attributes.{name}.pattern"),
                        reason: format!("不是合法正则：{error}"),
                    });
                }
                if info.typ.as_deref() == Some("list") {
                    violations.push(Violation {
                        rule: "attributes.pattern".to_string(),
                        field: format!("attributes.{name}.pattern"),
                        reason: "list 类型不带 pattern".to_string(),
                    });
                }
                info.pattern = Some(pattern.to_string());
            }
            None => violations.push(Violation {
                rule: "attributes.pattern".to_string(),
                field: format!("attributes.{name}.pattern"),
                reason: format!("应为字符串，实为{}", kind_of(value)),
            }),
        }
    }

    let mut enum_without_values = false;
    if let Some(value) = map.get("values") {
        if info.typ.as_deref() == Some("list") {
            violations.push(Violation {
                rule: "attributes.values".to_string(),
                field: format!("attributes.{name}.values"),
                reason: "list 类型不带 values".to_string(),
            });
        }
        match value.as_sequence() {
            Some(items) if items.is_empty() => violations.push(Violation {
                rule: "attributes.values".to_string(),
                field: format!("attributes.{name}.values"),
                reason: "values 不能为空".to_string(),
            }),
            Some(items) => {
                let mut strings = Vec::with_capacity(items.len());
                let mut all_strings = true;
                for item in items {
                    match item.as_str() {
                        Some(text) => strings.push(text.to_string()),
                        None => {
                            all_strings = false;
                            violations.push(Violation {
                                rule: "attributes.values".to_string(),
                                field: format!("attributes.{name}.values"),
                                reason: format!("values 只收字符串，实为{}", kind_of(item)),
                            });
                        }
                    }
                }
                if all_strings {
                    info.values = Some(strings);
                }
            }
            None => violations.push(Violation {
                rule: "attributes.values".to_string(),
                field: format!("attributes.{name}.values"),
                reason: format!("应为字符串列表，实为{}", kind_of(value)),
            }),
        }
    } else if info.typ.as_deref() == Some("enum") {
        enum_without_values = true;
    }

    if enum_without_values {
        violations.push(Violation {
            rule: "attributes.values".to_string(),
            field: format!("attributes.{name}.values"),
            reason: "enum 类型须声明 values".to_string(),
        });
    }

    info
}

fn check_identity(
    value: Option<&Value>,
    attributes: &[AttributeInfo],
    violations: &mut Vec<Violation>,
) -> Option<IdentityInfo> {
    let Some(value) = value else {
        violations.push(Violation {
            rule: "identity".to_string(),
            field: "identity".to_string(),
            reason: "缺失：应含 by 与 on_conflict".to_string(),
        });
        return None;
    };
    let Some(map) = value.as_mapping() else {
        violations.push(Violation {
            rule: "identity".to_string(),
            field: "identity".to_string(),
            reason: format!("应为映射（by 与 on_conflict），实为{}", kind_of(value)),
        });
        return None;
    };

    let by = match map.get("by") {
        Some(Value::String(by)) => Some(by.clone()),
        Some(other) => {
            violations.push(Violation {
                rule: "identity.by".to_string(),
                field: "identity.by".to_string(),
                reason: format!("应为字段名，实为{}", kind_of(other)),
            });
            None
        }
        None => {
            violations.push(Violation {
                rule: "identity.by".to_string(),
                field: "identity.by".to_string(),
                reason: "缺失：应指向 attributes 中 required: true 且 unique: true 的字段"
                    .to_string(),
            });
            None
        }
    };

    if let Some(by) = &by {
        match attributes.iter().find(|attribute| attribute.name == *by) {
            None => violations.push(Violation {
                rule: "identity.by".to_string(),
                field: "identity.by".to_string(),
                reason: format!("识别字段 {by} 不在 attributes 里"),
            }),
            Some(attribute) => {
                if attribute.required != Some(true) {
                    violations.push(Violation {
                        rule: "identity.by".to_string(),
                        field: "identity.by".to_string(),
                        reason: format!("识别字段 {by} 未声明 required: true"),
                    });
                }
                if attribute.unique != Some(true) {
                    violations.push(Violation {
                        rule: "identity.by".to_string(),
                        field: "identity.by".to_string(),
                        reason: format!("识别字段 {by} 未声明 unique: true"),
                    });
                }
            }
        }
    }

    let on_conflict = match map.get("on_conflict") {
        Some(Value::String(mode)) => {
            if mode != "quarantine" {
                violations.push(Violation {
                    rule: "identity.on_conflict".to_string(),
                    field: "identity.on_conflict".to_string(),
                    reason: format!("本期仅支持 quarantine，实为「{mode}」"),
                });
            }
            Some(mode.clone())
        }
        Some(other) => {
            violations.push(Violation {
                rule: "identity.on_conflict".to_string(),
                field: "identity.on_conflict".to_string(),
                reason: format!("应为字符串 quarantine，实为{}", kind_of(other)),
            });
            None
        }
        None => {
            violations.push(Violation {
                rule: "identity.on_conflict".to_string(),
                field: "identity.on_conflict".to_string(),
                reason: "缺失：本期仅支持 quarantine".to_string(),
            });
            None
        }
    };

    Some(IdentityInfo { by, on_conflict })
}

fn constraint_problems(rule: &ConstraintRule, attributes: &[AttributeInfo]) -> Vec<String> {
    let mut problems = Vec::new();
    match rule {
        ConstraintRule::NotEmpty { attr } => {
            if !attributes.iter().any(|attribute| attribute.name == *attr) {
                problems.push(format!("约束指向不存在的属性 {attr}"));
            }
        }
        ConstraintRule::RequiredWhen {
            when_attr,
            when_value,
            attr,
        } => {
            match attributes
                .iter()
                .find(|attribute| attribute.name == *when_attr)
            {
                None => problems.push(format!("约束条件指向不存在的属性 {when_attr}")),
                Some(condition) => {
                    if condition.typ.as_deref() != Some("enum") {
                        problems.push(format!(
                            "约束条件属性 {when_attr} 不是 enum，不能按取值限定"
                        ));
                    } else if !condition
                        .values
                        .as_ref()
                        .is_some_and(|values| values.iter().any(|value| value == when_value))
                    {
                        problems.push(format!(
                            "约束取值 {when_value} 不在属性 {when_attr} 的 values 里"
                        ));
                    }
                }
            }
            if !attributes.iter().any(|attribute| attribute.name == *attr) {
                problems.push(format!("约束指向不存在的属性 {attr}"));
            }
        }
    }
    problems
}

// ───────────────────────── 报告 ─────────────────────────

/// 装配报告：三步轨迹（装载、校验、结论）+ 校验结果。
pub fn build_report(validations: Vec<OntologyValidation>) -> Report {
    let files = validations.len();
    let passed = validations.iter().filter(|v| v.valid).count();
    let failed = files - passed;
    let violations: usize = validations.iter().map(|v| v.violations.len()).sum();

    let category = match validations.as_slice() {
        [one] => one.file.clone(),
        many => format!("{} 个本体文件", many.len()),
    };

    let mut conclusion = vec![
        if failed == 0 {
            format!("{files} 份本体全部合规：域、实体、识别字段、属性清单与约束都落在子集内。")
        } else {
            format!("{files} 份本体：合规 {passed}，不合规 {failed}，不合规项 {violations} 处。")
        },
        "不合规项按规则、字段、原因逐条列在下面；改本体后复跑即接上。".to_string(),
        "relations 保留在 YAML 中，不解析、不参与判定。".to_string(),
    ];
    if failed > 0 {
        conclusion.push("判据正本：docs/dev-guide/provider.md 第 4 节的本体子集规则。".to_string());
    }

    let info = ValidatedInfo {
        files,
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
                note: Some(format!("读取 {files} 个本体文件")),
            },
            Step {
                name: "校验".to_string(),
                status: StepStatus::Done,
                note: Some(
                    "逐项核 domain、slug、id_prefix、实体、识别字段、on_conflict、属性子集与通用约束"
                        .to_string(),
                ),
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
            validated: Some(info),
            golden: None,
        },
        relations: Vec::new(),
        conclusion,
        pending: None,
    }
}

// ───────────────────────── CLI 入口 ─────────────────────────

/// 展开输入：目录读其中全部 `.yaml` / `.yml`（按文件名排序），文件直接用。
fn collect_files(inputs: &[PathBuf]) -> Result<Vec<PathBuf>, String> {
    let mut all = Vec::new();
    for input in inputs {
        if input.is_dir() {
            let mut entries: Vec<PathBuf> = std::fs::read_dir(input)
                .map_err(|e| format!("读取目录 {} 失败：{e}", input.display()))?
                .filter_map(|entry| entry.ok().map(|entry| entry.path()))
                .filter(|path| {
                    path.is_file()
                        && path
                            .extension()
                            .and_then(|ext| ext.to_str())
                            .is_some_and(|ext| {
                                ext.eq_ignore_ascii_case("yaml") || ext.eq_ignore_ascii_case("yml")
                            })
                })
                .collect();
            entries.sort();
            if entries.is_empty() {
                return Err(format!("目录 {} 里没有 .yaml 文件", input.display()));
            }
            all.extend(entries);
        } else {
            all.push(input.clone());
        }
    }
    Ok(all)
}

/// 执行 `ontology validate`：读文件 → 逐份校验 → 渲染 → `--strict` 判定。
///
/// 文件读不到或 YAML 解析失败按错误退出；不合规是报告事实，`--strict` 才转非零。
pub fn run(files: &[PathBuf], options: &Options) -> Result<(), String> {
    match options.format.as_str() {
        "md" | "json" => {}
        other => return Err(format!("未知输出格式 {other}，只支持 md 或 json")),
    }

    let files = collect_files(files)?;
    let mut validations = Vec::with_capacity(files.len());
    for file in &files {
        let text = std::fs::read_to_string(file)
            .map_err(|e| format!("读取 {} 失败：{e}", file.display()))?;
        let label = file.display().to_string();
        validations.push(validate_text(&label, &text)?);
    }

    let report = build_report(validations);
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
        .validated
        .as_ref()
        .map_or(0, |validated| validated.failed);
    if options.strict && failed > 0 {
        return Err(format!("严格模式：有 {failed} 份本体不合规"));
    }
    Ok(())
}

// ───────────────────────── 测试 ─────────────────────────

#[cfg(test)]
mod tests {
    use super::*;

    const SAMPLE: &str = include_str!("../../examples/ontology/category.yaml");

    fn validate(text: &str) -> OntologyValidation {
        validate_text("demo.yaml", text).expect("应能解析")
    }

    fn rules(validation: &OntologyValidation) -> Vec<&str> {
        validation
            .violations
            .iter()
            .map(|violation| violation.rule.as_str())
            .collect()
    }

    /// 合规定本全绿：解析出的实体、识别字段、属性清单与约束都写上报告。
    #[test]
    fn 合规本体校验全绿且交代解析内容() {
        let validation = validate(SAMPLE);
        assert!(validation.valid, "合规模本不该有不合规项");
        assert!(validation.violations.is_empty());
        assert_eq!(validation.entity.as_deref(), Some("范畴"));
        assert_eq!(validation.domain.as_deref(), Some("meta"));
        assert_eq!(validation.slug.as_deref(), Some("category"));
        let identity = validation.identity.as_ref().expect("识别规则在");
        assert_eq!(identity.by.as_deref(), Some("name"));
        assert_eq!(identity.on_conflict.as_deref(), Some("quarantine"));
        let names: Vec<&str> = validation
            .attributes
            .iter()
            .map(|attribute| attribute.name.as_str())
            .collect();
        assert_eq!(names, vec!["name", "label", "grid", "row", "col", "role"]);
        assert_eq!(validation.constraints.len(), 2);

        let report = build_report(vec![validation]);
        let validated = report.results.validated.as_ref().expect("校验维在");
        assert_eq!(validated.files, 1);
        assert_eq!(validated.passed, 1);
        assert_eq!(validated.failed, 0);
        let markdown = render_markdown(&report);
        assert!(markdown.contains("domain：meta"));
        assert!(markdown.contains("实体：范畴"));
        assert!(markdown.contains("识别字段：name"));
        assert!(markdown.contains("属性（6）"));
        assert!(markdown.contains("约束（2）"));
    }

    /// entity 不再硬编码：任意非空实体名合规，缺失或为空报出。
    #[test]
    fn 实体名不再硬编码但必填非空() {
        let other = validate(&SAMPLE.replace("entity: 范畴", "entity: 产品"));
        assert!(other.valid, "实体名不再固定为某个域");

        let missing = validate(&SAMPLE.replace("entity: 范畴\n", ""));
        let violation = missing
            .violations
            .iter()
            .find(|v| v.rule == "entity")
            .expect("应报 entity");
        assert_eq!(violation.field, "entity");
        assert!(violation.reason.contains("必填"));

        let empty = validate(&SAMPLE.replace("entity: 范畴", "entity: \"\""));
        assert!(rules(&empty).contains(&"entity"));
    }

    /// 识别字段不是 required + unique 字段报出，缺失也报出。
    #[test]
    fn 识别字段不满足必填唯一报出() {
        let text = SAMPLE.replace(
            "name:  {type: string, required: true, unique: true}",
            "name:  {type: string, required: true}",
        );
        let validation = validate(&text);
        let violation = validation
            .violations
            .iter()
            .find(|v| v.rule == "identity.by")
            .expect("应报 identity.by");
        assert_eq!(violation.field, "identity.by");
        assert!(violation.reason.contains("unique"));

        let missing = validate(&SAMPLE.replace("by: name", "by: row"));
        assert!(rules(&missing).contains(&"identity.by"));
        let missing_by = validate(&SAMPLE.replace("by: name, ", ""));
        assert!(rules(&missing_by).contains(&"identity.by"));
    }

    /// on_conflict 非 quarantine 报出。
    #[test]
    fn on_conflict非quarantine报出() {
        let validation = validate(&SAMPLE.replace("on_conflict: quarantine", "on_conflict: merge"));
        let violation = validation
            .violations
            .iter()
            .find(|v| v.rule == "identity.on_conflict")
            .expect("应报 identity.on_conflict");
        assert_eq!(violation.field, "identity.on_conflict");
        assert!(violation.reason.contains("merge"));
    }

    /// 属性类型超出 string / enum 报出。
    #[test]
    fn 属性类型超出子集报出() {
        let validation = validate(&SAMPLE.replace(
            "{type: string, required: true, unique: true}",
            "{type: integer, required: true, unique: true}",
        ));
        let violation = validation
            .violations
            .iter()
            .find(|v| v.rule == "attributes.type")
            .expect("应报 attributes.type");
        assert!(violation.field.ends_with(".type"));
        assert!(violation.reason.contains("integer"));
    }

    /// 属性子集外的键报出。
    #[test]
    fn 属性子集外的键报出() {
        let validation = validate(&SAMPLE.replace(
            "label: {type: string, required: true}",
            "label: {type: string, required: true, default: x}",
        ));
        let violation = validation
            .violations
            .iter()
            .find(|v| v.rule == "attributes.keys")
            .expect("应报 attributes.keys");
        assert_eq!(violation.field, "attributes.label.default");
    }

    /// 非法约束语法报出，合法约束保留。
    #[test]
    fn 非法约束语法报出() {
        let validation = validate(&SAMPLE.replace(
            "  - \"label 不可为空\"",
            "  - \"label 不可为空\"\n  - \"role 不可重复\"",
        ));
        let violation = validation
            .violations
            .iter()
            .find(|v| v.rule == "constraints")
            .expect("应报 constraints");
        assert_eq!(violation.field, "constraints[2]");
        assert!(violation.reason.contains("语法不合法"));
        assert!(violation.reason.contains("role 不可重复"));
        assert_eq!(validation.constraints.len(), 2);
    }

    /// 约束指向不存在的属性或取值不在 values 里都报出。
    #[test]
    fn 约束引用不存在的属性或取值报出() {
        let missing_attr = validate(&SAMPLE.replace(
            "  - \"label 不可为空\"",
            "  - \"label 不可为空\"\n  - \"nickname 不可为空\"",
        ));
        let violation = missing_attr
            .violations
            .iter()
            .find(|v| v.rule == "constraints")
            .expect("应报 constraints");
        assert!(violation.reason.contains("nickname"));

        let bad_value =
            validate(&SAMPLE.replace("grid=ungridded 时 role 必填", "grid=other 时 role 必填"));
        let violation = bad_value
            .violations
            .iter()
            .find(|v| v.rule == "constraints")
            .expect("应报 constraints");
        assert!(violation.reason.contains("other"));
        assert!(violation.reason.contains("values"));

        let bad_target = validate(&SAMPLE.replace(
            "grid=ungridded 时 role 必填",
            "grid=ungridded 时 permission 必填",
        ));
        assert!(rules(&bad_target).contains(&"constraints"));
    }

    /// list 类型属性合法；本体与黄金记录三份内建快照都通过自检。
    #[test]
    fn list类型与三份内建本体都合规() {
        for builtin in &BUILTIN_ONTOLOGIES {
            let validation = validate_text(builtin.file, builtin.text).expect("应能解析");
            assert!(
                validation.valid,
                "{} 应合规：{:?}",
                builtin.file, validation.violations
            );
        }
        let ontology_text = include_str!("../../examples/ontology/ontology.yaml");
        let validation = validate_text("ontology.yaml", ontology_text).expect("应能解析");
        let attributes = validation
            .attributes
            .iter()
            .find(|attribute| attribute.name == "attributes")
            .expect("ontology.yaml 应声明 attributes");
        assert_eq!(attributes.typ.as_deref(), Some("list"));
        assert_eq!(validation.slug.as_deref(), Some("ontology"));
        assert_eq!(validation.id_prefix.as_deref(), Some("MDM-O-"));
    }

    /// slug 与 id_prefix 格式不对或缺失都报出。
    #[test]
    fn slug与id_prefix格式校验() {
        let bad_slug = validate(&SAMPLE.replace("slug: category", "slug: Category"));
        let violation = bad_slug
            .violations
            .iter()
            .find(|v| v.rule == "slug")
            .expect("应报 slug");
        assert!(violation.reason.contains("[a-z][a-z0-9-]*"));

        let bad_prefix = validate(&SAMPLE.replace("id_prefix: MDM-F-", "id_prefix: MDM-f-"));
        let violation = bad_prefix
            .violations
            .iter()
            .find(|v| v.rule == "id_prefix")
            .expect("应报 id_prefix");
        assert!(violation.reason.contains("^MDM-[A-Z]{1,2}-$"));

        let missing = validate(&SAMPLE.replace("slug: category\n", ""));
        assert!(rules(&missing).contains(&"slug"));
        let missing_prefix = validate(&SAMPLE.replace("id_prefix: MDM-F-\n", ""));
        assert!(rules(&missing_prefix).contains(&"id_prefix"));
    }

    /// domain 必填且格式匹配 [a-z][a-z0-9-]*；域名与 slug 一起唯一定位本体，slug 只在域内唯一。
    #[test]
    fn domain缺失或格式错报出且slug只校格式() {
        let missing = validate(&SAMPLE.replace("domain: meta\n", ""));
        let violation = missing
            .violations
            .iter()
            .find(|v| v.rule == "domain")
            .expect("应报 domain");
        assert_eq!(violation.field, "domain");
        assert!(violation.reason.contains("缺失"), "{:?}", violation);

        let bad = validate(&SAMPLE.replace("domain: meta", "domain: Meta"));
        let violation = bad
            .violations
            .iter()
            .find(|v| v.rule == "domain")
            .expect("应报 domain");
        assert!(violation.reason.contains("[a-z][a-z0-9-]*"));

        let not_string = validate(&SAMPLE.replace("domain: meta", "domain: 1"));
        assert!(rules(&not_string).contains(&"domain"));

        // slug 只校格式、不要求全域唯一：两份不同域的同名 slug 各自合规。
        let pay = validate(&SAMPLE.replace("domain: meta", "domain: pay"));
        assert!(pay.valid, "{:?}", pay.violations);
        assert_eq!(pay.domain.as_deref(), Some("pay"));
        assert_eq!(pay.slug.as_deref(), Some("category"));
    }

    /// 读取顶层 domain / slug 供路由用，缺或格式错在本地报错。
    #[test]
    fn 读取domain与slug供路由() {
        let text = "domain: pay\nslug: order\nentity: 订单\n";
        assert_eq!(read_domain(text).expect("应能读 domain"), "pay");
        assert_eq!(read_slug(text).expect("应能读 slug"), "order");
        assert!(
            read_domain("slug: order\n")
                .unwrap_err()
                .contains("缺少 domain")
        );
        assert!(
            read_domain("domain: Pay\n")
                .unwrap_err()
                .contains("格式不合法")
        );
        assert!(
            read_slug("domain: meta\n")
                .unwrap_err()
                .contains("缺少 slug")
        );
    }

    /// 报告挂在校验维，JSON 同源。
    #[test]
    fn 报告挂在校验维且json同源() {
        let report = build_report(vec![validate(SAMPLE)]);
        assert!(report.results.validated.is_some());
        assert!(report.results.calibrated.is_none());
        assert!(report.results.loaded.is_none());
        let json = render_json(&report).expect("应能序列化");
        assert!(json.contains("\"validated\""));
        assert!(json.contains("\"valid\": true"));
        assert!(json.contains("\"domain\": \"meta\""));
    }
}
