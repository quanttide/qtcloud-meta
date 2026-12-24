//! qtcloud-meta CLI 的库接口。
//!
//! 二进制 `qtcloud-meta` 与 `examples/paradigm_within` 共用这一层：二进制只做参数解析，
//! 示例只做调用演示，范式分析的实现都在 [`paradigm`] 下；资源类命令 [`golden`]、
//! [`golden_create`]、[`ontology_update`]、[`ontology_read`] 与账号查询 [`whoami`]
//! 也在这里导出。

pub mod golden;
pub mod golden_create;
pub mod golden_read;
pub mod mapping_read;
pub mod ontology_read;
pub mod ontology_update;
pub mod paradigm;
pub mod quarantine_read;
pub mod whoami;
