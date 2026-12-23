/**
 * 标准范畴的读取入口：只消费网关 `GET /qtcloud-meta/categories`。
 * 读接口公开免鉴权，不带 Authorization。
 */

import type { CategoriesResponse, Cell, Grid, UngriddedItem } from './models'

/** 本地未注入基址时的默认值：线上标准 API 网关 */
export const DEFAULT_PROVIDER_URL = 'https://api.quanttide.com/qtcloud-meta'

/** 取数失败（网络、非 200、结构不符）；不吞成「请重试」。 */
export class CategoriesError extends Error {}

/** 数据面尚未上传 categories.json：provider 回 404 not_found，归为「暂无数据」。 */
export class CategoriesNotFoundError extends CategoriesError {}

/** provider 基址来自构建期注入；未注入时回落到线上网关。 */
export function providerUrl(): string {
  const url = import.meta.env.QTCLOUD_META_PROVIDER_URL?.trim() || DEFAULT_PROVIDER_URL
  return url.replace(/\/+$/, '')
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function isStringArray(value: unknown): value is string[] {
  return Array.isArray(value) && value.every((item) => typeof item === 'string')
}

function isCell(value: unknown): value is Cell {
  return (
    isRecord(value) &&
    typeof value.name === 'string' &&
    typeof value.label === 'string'
  )
}

function isGrid(value: unknown): value is Grid {
  return (
    isRecord(value) &&
    typeof value.name === 'string' &&
    typeof value.title === 'string' &&
    typeof value.rowDim === 'string' &&
    typeof value.colDim === 'string' &&
    isStringArray(value.rows) &&
    isStringArray(value.cols) &&
    Array.isArray(value.cells) &&
    value.cells.every((row) => Array.isArray(row) && row.every(isCell))
  )
}

function isUngriddedItem(value: unknown): value is UngriddedItem {
  return isRecord(value) && isCell(value.cell) && typeof value.role === 'string'
}

function isCategoriesResponse(value: unknown): value is CategoriesResponse {
  return (
    isRecord(value) &&
    typeof value.source === 'string' &&
    typeof value.updatedAt === 'string' &&
    Array.isArray(value.grids) &&
    value.grids.every(isGrid) &&
    Array.isArray(value.ungridded) &&
    value.ungridded.every(isUngriddedItem)
  )
}

async function errorCodeOf(res: Response): Promise<string | undefined> {
  try {
    const body: unknown = await res.json()
    if (isRecord(body) && isRecord(body.error) && typeof body.error.code === 'string') {
      return body.error.code
    }
  } catch {
    // 网关层 404 不是 provider 的 JSON 形状
  }
  return undefined
}

export async function fetchCategories(signal?: AbortSignal): Promise<CategoriesResponse> {
  const url = `${providerUrl()}/categories`
  let res: Response
  try {
    res = await fetch(url, { signal })
  } catch (err) {
    throw new CategoriesError(
      `取标准范畴失败：${err instanceof Error ? err.message : String(err)}`,
    )
  }

  if (res.status === 404) {
    const code = await errorCodeOf(res)
    if (code === 'not_found') {
      throw new CategoriesNotFoundError('数据面上还没有标准范畴。')
    }
    // 拿不到 provider 的 not_found 形状：路径写错或网关未登记路由，按故障处理
    throw new CategoriesError('取标准范畴失败：接口返回 404（网关路由或路径有误）')
  }

  if (!res.ok) {
    throw new CategoriesError(`取标准范畴失败：接口返回 ${res.status}`)
  }

  let body: unknown
  try {
    body = await res.json()
  } catch {
    throw new CategoriesError('取标准范畴失败：接口没回 JSON')
  }
  if (!isCategoriesResponse(body)) {
    throw new CategoriesError('取标准范畴失败：响应不符合标准范畴结构')
  }
  return body
}
