import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it } from 'vitest'
import { AppRoutes } from './App'
import Layout from './components/Layout'
import { capabilities, footer, hero, install, statuses, surfaces } from './content'
import { EXTERNAL_LINKS } from './routes'

function renderPage(path = '/') {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Layout>
        <AppRoutes />
      </Layout>
    </MemoryRouter>,
  )
}

describe('量潮元云产品站', () => {
  afterEach(cleanup)

  it('首屏一句话定位，主行动指向仓库', () => {
    renderPage()

    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(
      '把判断写进结构，让事实可以验证。',
    )
    expect(
      screen.getByRole('link', { name: new RegExp(hero.cta) }),
    ).toHaveAttribute('href', EXTERNAL_LINKS.github)
  })

  it('能力卡逐条有出处', () => {
    renderPage()

    capabilities.forEach((cap) => {
      expect(screen.getByRole('heading', { name: cap.title })).toBeInTheDocument()
      expect(screen.getByText(`出处：${cap.source}`)).toBeInTheDocument()
    })
  })

  it('现状照实标：两域与五端位分开写', () => {
    renderPage()

    statuses.forEach((item) => {
      expect(screen.getByRole('heading', { name: item.title })).toBeInTheDocument()
    })
    expect(screen.getAllByText('已上线').length).toBeGreaterThan(0)
    expect(screen.getAllByText('已实现并发布').length).toBeGreaterThan(0)
    expect(screen.getByText('已建成，未上线')).toBeInTheDocument()
    expect(screen.queryByText('草案，尚未实现')).not.toBeInTheDocument()
  })

  it('端位三件都在：cli / lite / studio', () => {
    renderPage()

    surfaces.forEach((surface) => {
      expect(
        screen.getByRole('heading', { name: surface.name }),
      ).toBeInTheDocument()
    })
  })

  it('安装与用法块逐字给出真命令', () => {
    renderPage()

    expect(screen.getByText(install.installCmd)).toBeInTheDocument()
    install.examples.forEach((line) => {
      expect(screen.getByText(line)).toBeInTheDocument()
    })
    install.usage.forEach((line) => {
      expect(
        (document.body.textContent ?? '').replace(/\s+/g, ' '),
      ).toContain(line.replace(/\s+/g, ' ').trim())
    })
  })

  it('页脚写域名，页面不含占位串', () => {
    renderPage()

    expect(screen.getByText(footer.domain)).toBeInTheDocument()
    expect(document.body.textContent).not.toMatch(
      /TODO|TBD|FIXME|占位|待补充|lorem ipsum|placeholder/i,
    )
  })

  it('未知路径回首页', () => {
    renderPage('/nope')

    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(
      '把判断写进结构，让事实可以验证。',
    )
  })
})
