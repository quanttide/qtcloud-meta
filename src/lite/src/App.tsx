import { HashRouter, Link, Navigate, Route, Routes } from 'react-router-dom'
import Home from './pages/Home'
import Category from './pages/Category'
import { ROUTE_PATHS } from './routes'
import './App.css'

// 路由表单独导出，便于在 MemoryRouter 下测试。
export function AppRoutes() {
  return (
    <Routes>
      <Route path={ROUTE_PATHS.home} element={<Home />} />
      <Route path={ROUTE_PATHS.category} element={<Category />} />
      <Route path="*" element={<Navigate to={ROUTE_PATHS.home} replace />} />
    </Routes>
  )
}

function App() {
  return (
    <HashRouter>
      <div className="liteApp">
        <header className="liteHeader">
          <Link className="liteHeader__title" to={ROUTE_PATHS.home}>
            量潮元云 Lite
          </Link>
        </header>
        <main className="liteMain">
          <AppRoutes />
        </main>
        <footer className="liteFooter">lite.meta.cloud.quanttide.com</footer>
      </div>
    </HashRouter>
  )
}

export default App
