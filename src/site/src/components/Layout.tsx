import type { ReactNode } from 'react'
import { EXTERNAL_LINKS, ROUTE_PATHS } from '../routes'
import { domain } from '../content'

// 站点外框：导航 + 内容区 + 页脚，路由出口由调用方以 children 传入
function Layout({ children }: { children: ReactNode }) {
  return (
    <div className="app">
      <header className="site-header">
        <div className="wrap nav">
          <a className="brand" href={ROUTE_PATHS.home}>
            <span className="mark">
              <svg viewBox="0 0 24 24" fill="none">
                <path d="M12 3l7 3.5-7 3.5-7-3.5z" fill="white" />
                <path
                  d="M5 10.5L12 14l7-3.5M5 14.5L12 18l7-3.5"
                  stroke="white"
                  strokeWidth="2.1"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  opacity=".72"
                />
              </svg>
            </span>
            量潮元云
          </a>
          <nav className="links">
            <a href="#pains">为什么</a>
            <a href="#capabilities">能做什么</a>
            <a href="#status">现状</a>
            <a href="#install">安装</a>
            <a
              className="nav-cta"
              href={EXTERNAL_LINKS.github}
              target="_blank"
              rel="noreferrer"
            >
              仓库&nbsp; →
            </a>
          </nav>
        </div>
      </header>

      <main>{children}</main>

      <footer className="site-footer wrap">
        <span>© 量潮元云</span>
        <span>{domain}</span>
      </footer>
    </div>
  )
}

export default Layout
