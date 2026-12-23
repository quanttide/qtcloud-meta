//! qtcloud-meta CLI 的库接口。
//!
//! 二进制 `qtcloud-meta` 与 `examples/paradigm_within` 共用这一层：二进制只做参数解析，
//! 示例只做调用演示，范式分析的实现都在 [`paradigm`] 下；资源类命令 [`golden`] 与
//! [`golden_create`]、账号查询 [`whoami`] 也在这里导出。

pub mod golden;
pub mod golden_create;
pub mod paradigm;
pub mod whoami;
