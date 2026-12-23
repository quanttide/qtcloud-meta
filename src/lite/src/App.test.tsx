import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { AppRoutes } from './App'
import type { CategoriesResponse } from './models'

// 测试夹具：与 provider testdata 同形的标准范畴（不读真实网络）
const categories: CategoriesResponse = {
  source: '元工程案例集《量潮标准范畴》（docs/gallery/metaphysics/category/index.md）',
  updatedAt: '2026-12-24',
  grids: [
    {
      name: 'statement',
      title: '陈述型记忆',
      rowDim: '时间',
      colDim: '类型',
      rows: ['过去', '现在', '未来'],
      cols: ['事件类', '语义类', '自我类'],
      cells: [
        [
          { name: 'Report', label: '报告' },
          { name: 'Library', label: '图书馆' },
          { name: 'History', label: '历史' },
        ],
        [
          { name: 'Journal', label: '日志' },
          { name: 'Profile', label: '档案' },
          { name: 'Brochure', label: '宣传册' },
        ],
        [
          { name: 'Roadmap', label: '路线图' },
          { name: 'Insight', label: '洞察' },
          { name: 'Intention', label: '愿景' },
        ],
      ],
    },
    {
      name: 'procedural',
      title: '程序型记忆',
      rowDim: '约束力',
      colDim: '消费对象',
      rows: ['宪法', '法律', '法理'],
      cols: ['规则', '建模', '应用'],
      cells: [
        [
          { name: 'Bylaw', label: '章程' },
          { name: 'Specification', label: '工程标准' },
          { name: 'Toolkit', label: '标准库' },
        ],
        [
          { name: 'Handbook', label: '手册' },
          { name: 'Gallery', label: '案例' },
          { name: 'Platform', label: '平台' },
        ],
        [
          { name: 'Tutorial', label: '教程' },
          { name: 'Essay', label: '论文' },
          { name: 'Laboratory', label: '实验室' },
        ],
      ],
    },
  ],
  ungridded: [
    {
      cell: { name: 'Context', label: '上下文' },
      role: '九宫格的默认入口：观察与约束从这里进入',
    },
    {
      cell: { name: 'Archive', label: '归档' },
      role: '过时资产的备份出口：持久化存储与可追溯',
    },
  ],
}

/** 把 fetch 换成固定回包；status 与 body 分开给，测失败态用。 */
function mockFetch(status = 200, body: unknown = categories) {
  const fn = vi.fn(async (input: RequestInfo | URL) => {
    void input
    return new Response(JSON.stringify(body), {
      status,
      headers: { 'Content-Type': 'application/json' },
    })
  })
  vi.stubGlobal('fetch', fn)
  return fn
}

function renderPage(path = '/') {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <AppRoutes />
    </MemoryRouter>,
  )
}

beforeEach(() => {
  vi.stubEnv('QTCLOUD_META_PROVIDER_URL', 'https://api.example.com/qtcloud-meta')
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
})

describe('量潮元云 Lite', () => {
  it('首屏有标题、一句定位与到标准范畴的入口', () => {
    renderPage('/')

    expect(screen.getByRole('heading', { level: 1, name: '量潮元云' })).toBeInTheDocument()
    expect(screen.getByText('形式化智能的事实基础 · 只读展示')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /标准范畴/ })).toHaveAttribute('href', '/category')
  })

  it('加载中给出提示', () => {
    // 永不 resolve 的 fetch：停在加载态
    vi.stubGlobal('fetch', vi.fn(() => new Promise(() => {})))
    renderPage('/category')

    expect(screen.getByText('标准范畴加载中…')).toBeInTheDocument()
  })

  it('向网关 /categories 取整份范畴', async () => {
    const fetchMock = mockFetch()
    renderPage('/category')

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1))
    expect(fetchMock.mock.calls[0][0]).toBe('https://api.example.com/qtcloud-meta/categories')
  })

  it('200 后渲染两个九宫格 18 格与 Context、Archive', async () => {
    mockFetch()
    renderPage('/category')

    await screen.findByRole('heading', { level: 2, name: '陈述型记忆' })
    expect(screen.getByRole('heading', { level: 2, name: '程序型记忆' })).toBeInTheDocument()

    // 两格共 18 个格内范畴
    for (const grid of categories.grids) {
      const section = screen.getByRole('region', { name: grid.title })
      expect(within(section).getAllByText(/^[A-Z][A-Za-z]+$/)).toHaveLength(9)
    }

    // 抽查格内英文名与中文名
    expect(screen.getByText('Report')).toBeInTheDocument()
    expect(screen.getByText('报告')).toBeInTheDocument()
    expect(screen.getByText('Laboratory')).toBeInTheDocument()
    expect(screen.getByText('实验室')).toBeInTheDocument()

    // 不占格两种
    const ungridded = screen.getByRole('region', { name: '不占格' })
    expect(within(ungridded).getByText('Context')).toBeInTheDocument()
    expect(within(ungridded).getByText('上下文')).toBeInTheDocument()
    expect(within(ungridded).getByText('Archive')).toBeInTheDocument()
    expect(within(ungridded).getByText('归档')).toBeInTheDocument()
    expect(within(ungridded).getByText(/九宫格的默认入口/)).toBeInTheDocument()
  })

  it('500 显示错误态并可重试', async () => {
    mockFetch(500, { error: { code: 'internal', message: 'boom' } })
    renderPage('/category')

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('取标准范畴失败：接口返回 500')

    mockFetch()
    fireEvent.click(within(alert).getByRole('button', { name: '重试' }))

    await screen.findByRole('heading', { level: 2, name: '陈述型记忆' })
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('404 not_found 走空数据态，不算故障', async () => {
    mockFetch(404, { error: { code: 'not_found', message: 'categories.json 未上传' } })
    renderPage('/category')

    await screen.findByText('数据面上还没有标准范畴。')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(screen.queryByRole('heading', { level: 2, name: '陈述型记忆' })).not.toBeInTheDocument()
  })

  it('拿不到 not_found 形状的 404 归为故障，可重试', async () => {
    mockFetch(404, 'Not Found')
    renderPage('/category')

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('接口返回 404（网关路由或路径有误）')
    expect(within(alert).getByRole('button', { name: '重试' })).toBeInTheDocument()
  })
})
