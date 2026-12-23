//! qtcloud-meta CLI 的库接口。
//!
//! 二进制 `qtcloud-meta` 与 `examples/paradigm_within` 共用这一层：二进制只做参数解析，
//! 示例只做调用演示，范式分析的实现都在 [`paradigm`] 下。

pub mod paradigm;
pub mod record;
