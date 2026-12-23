/**
 * 接口响应模型：与 `GET /qtcloud-meta/categories` 的字段同形，
 * 不转成 camelCase，字段名逐字照抄服务端。
 */

export interface Cell {
  /** 英文名，进报告与文件名 */
  name: string
  /** 中文名 */
  label: string
}

export interface Grid {
  /** 格的英文机器名：statement / procedural */
  name: string
  /** 格的中文标题：陈述型记忆 / 程序型记忆 */
  title: string
  /** 行维度名 */
  rowDim: string
  /** 列维度名 */
  colDim: string
  /** 行标签，与 cells 外层同序 */
  rows: string[]
  /** 列标签，与 cells 内层同序 */
  cols: string[]
  /** cells[r][c] 是第 r 行第 c 列的范畴 */
  cells: Cell[][]
}

export interface UngriddedItem {
  cell: Cell
  /** 该不占格资产在体系里的角色说明 */
  role: string
}

export interface CategoriesResponse {
  /** 数据口径来源说明 */
  source: string
  /** 数据更新标记，不透明字符串，按原样展示 */
  updatedAt: string
  grids: Grid[]
  ungridded: UngriddedItem[]
}
