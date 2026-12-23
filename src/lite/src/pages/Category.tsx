import { useCallback, useEffect, useState } from 'react'
import GridTable from '../components/GridTable'
import {
  CategoriesError,
  CategoriesNotFoundError,
  fetchCategories,
} from '../categories'
import type { CategoriesResponse } from '../models'

type LoadState =
  | { status: 'loading' }
  | { status: 'ready'; data: CategoriesResponse }
  | { status: 'empty'; message: string }
  | { status: 'error'; message: string }

export default function Category() {
  const [state, setState] = useState<LoadState>({ status: 'loading' })
  const [nonce, setNonce] = useState(0)

  // 重试时在事件里置回加载态，effect 只发起请求
  const reload = useCallback(() => {
    setState({ status: 'loading' })
    setNonce((n) => n + 1)
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    void fetchCategories(controller.signal).then(
      (data) => {
        if (controller.signal.aborted) return
        if (data.grids.length === 0 && data.ungridded.length === 0) {
          setState({ status: 'empty', message: '数据面上还没有标准范畴。' })
          return
        }
        setState({ status: 'ready', data })
      },
      (err: unknown) => {
        if (controller.signal.aborted) return
        if (err instanceof CategoriesNotFoundError) {
          setState({ status: 'empty', message: err.message })
          return
        }
        const message =
          err instanceof CategoriesError ? err.message : `取标准范畴失败：${String(err)}`
        setState({ status: 'error', message })
      },
    )
    return () => controller.abort()
  }, [nonce])

  return (
    <div className="cat">
      <p className="cat__intro">
        标准范畴 = 两个九宫格 18 格 + Context、Archive 两种不占格资产。正本：《量潮标准范畴》。
      </p>

      {state.status === 'loading' && (
        <p className="cat__loading" role="status">
          标准范畴加载中…
        </p>
      )}

      {state.status === 'error' && (
        <section className="cat__error" role="alert">
          <p>{state.message}</p>
          <button type="button" className="cat__retry" onClick={reload}>
            重试
          </button>
        </section>
      )}

      {state.status === 'empty' && (
        <p className="cat__empty" role="status">
          {state.message}
        </p>
      )}

      {state.status === 'ready' && (
        <>
          {state.data.grids.map((grid) => (
            <GridTable key={grid.name} grid={grid} />
          ))}

          <section className="cat__ungridded" aria-label="不占格">
            <h2 className="cat__grid-title">不占格</h2>
            {state.data.ungridded.map(({ cell, role }) => (
              <div key={cell.name} className="cat__ungridded-card">
                <div className="cat__ungridded-name">
                  <span className="cat__cell-name">{cell.name}</span>
                  <span className="cat__cell-label">{cell.label}</span>
                </div>
                <p className="cat__ungridded-role">{role}</p>
              </div>
            ))}
          </section>

          <p className="cat__source">
            数据口径：{state.data.source} · 更新：{state.data.updatedAt}
          </p>
        </>
      )}
    </div>
  )
}
