//! 与 provider 共读 `fixtures/conformance` 的判据一致性测试：不联网。

use std::path::PathBuf;

use qtcloud_meta_cli::golden::{rules_from_ontology, validate_pending_text};
use qtcloud_meta_cli::paradigm::ontology;

fn fixture_dir() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("../../fixtures/conformance")
}

fn is_valid_ontology(yaml: &str) -> bool {
    match ontology::validate_text("mutated.yaml", yaml) {
        Ok(checked) => checked.valid,
        Err(_) => false,
    }
}

#[test]
fn 共享夹具在cli侧判据一致() {
    let dir = fixture_dir();
    let yaml = std::fs::read_to_string(dir.join("ontology.yaml")).expect("应能读共享本体夹具");
    let cases_text = std::fs::read_to_string(dir.join("cases.json")).expect("应能读共享用例清单");
    let cases: serde_json::Value =
        serde_json::from_str(&cases_text).expect("共享用例清单应是合法 JSON");

    let checked = ontology::validate_text("ontology.yaml", &yaml).expect("共享本体应能解析");
    assert!(checked.valid, "共享本体应合规：{:?}", checked.violations);
    let rules = rules_from_ontology(&checked).expect("应能转成校验规则");

    for case in cases["ontologyInvalid"]
        .as_array()
        .expect("ontologyInvalid 应是数组")
    {
        let name = case["name"].as_str().expect("用例应有 name");
        let from = case["from"].as_str().expect("用例应有 from");
        let to = case["to"].as_str().expect("用例应有 to");
        let mutated = yaml.replacen(from, to, 1);
        assert_ne!(mutated, yaml, "{name}：变异未命中夹具原文");
        assert!(!is_valid_ontology(&mutated), "{name}：应判本体不合规");
    }

    for case in cases["pendingValid"]
        .as_array()
        .expect("pendingValid 应是数组")
    {
        let name = case["name"].as_str().expect("用例应有 name");
        let text = serde_json::to_string(&case["input"]).expect("应能序列化输入");
        let validations = validate_pending_text("case.json", &text, &rules);
        assert_eq!(validations.len(), 1, "{name} 应只校一条");
        assert!(
            validations[0].valid,
            "{name}：应判待判数据合规，实为 {:?}",
            validations[0].violations
        );
    }

    for case in cases["pendingInvalid"]
        .as_array()
        .expect("pendingInvalid 应是数组")
    {
        let name = case["name"].as_str().expect("用例应有 name");
        let text = serde_json::to_string(&case["input"]).expect("应能序列化输入");
        let validations = validate_pending_text("case.json", &text, &rules);
        assert!(
            !validations.is_empty() && validations.iter().all(|v| !v.valid),
            "{name}：应判待判数据不合规"
        );
    }
}
