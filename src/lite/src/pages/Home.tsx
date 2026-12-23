import { Link } from 'react-router-dom'
import { ROUTE_PATHS } from '../routes'

export default function Home() {
  return (
    <div className="index">
      <header className="index__head">
        <h1 className="index__title">量潮元云</h1>
        <p className="index__sub">形式化智能的事实基础 · 只读展示</p>
      </header>
      <Link className="index__card" to={ROUTE_PATHS.category}>
        <span className="index__card-title">标准范畴</span>
        <span className="index__card-desc">两个九宫格 18 格 + Context、Archive</span>
      </Link>
    </div>
  )
}
