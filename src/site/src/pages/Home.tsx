import {
  capabilities,
  hero,
  install,
  pains,
  statuses,
  surfaces,
} from '../content'
import TierStack from '../components/TierStack'
import { EXTERNAL_LINKS } from '../routes'

function Home() {
  return (
    <>
      <section className="hero wrap">
        <div className="eyebrow">{hero.eyebrow}</div>
        <h1>
          {hero.titleLead}
          <span>{hero.titleAccent}</span>
        </h1>
        <p className="sub">{hero.sub}</p>
        <p className="lead">{hero.lead}</p>
        <div className="actions">
          <a
            className="btn primary"
            href={EXTERNAL_LINKS.github}
            target="_blank"
            rel="noreferrer"
          >
            {hero.cta} <span>→</span>
          </a>
          <a className="btn secondary" href="#install">
            {hero.ctaNote}
          </a>
        </div>
      </section>

      <section className="section wrap" id="pains">
        <div className="section-head">
          <div>
            <div className="section-label">WHY</div>
            <h2>概率化智能写得快，对不上的地方也攒得快</h2>
          </div>
          <p>写资料的 AI 没有连续的记忆，标准得由人提前立下来。</p>
        </div>
        <div className="pains-grid">
          {pains.map((pain, index) => (
            <article className="pain" key={pain.title}>
              <div className="pain-num">{String(index + 1).padStart(2, '0')}</div>
              <h3>{pain.title}</h3>
              <p>{pain.note}</p>
            </article>
          ))}
        </div>
      </section>

      <section className="section wrap" id="capabilities">
        <div className="section-head">
          <div>
            <div className="section-label">WHAT IT DOES</div>
            <h2>形式化智能做另一半：把判断写进结构</h2>
          </div>
          <p>三条命令、三份报告；只出事实，判断由拿报告的一侧做。</p>
        </div>
        <div className="caps-grid">
          {capabilities.map((cap) => (
            <article className="cap" key={cap.title}>
              <div className="cap-tag">{cap.tag}</div>
              <h3>{cap.title}</h3>
              <p>{cap.note}</p>
              <div className="cap-source">出处：{cap.source}</div>
            </article>
          ))}
        </div>
      </section>

      <section className="section tiers-section wrap" id="tiers">
        <div className="section-head">
          <div>
            <div className="section-label">THREE-LAYER ARCHITECTURE</div>
            <h2>主数据存事实，本体定结构，范式管共存</h2>
          </div>
          <p>从五层收敛为三层，核心保留：范式注册、函子映射、冲突标注、人类确认。</p>
        </div>
        <TierStack />
      </section>

      <section className="section wrap" id="status">
        <div className="section-head">
          <div>
            <div className="section-label">STATUS</div>
            <h2>哪些已上线，哪些还没做</h2>
          </div>
          <p>方案里写了的不等于已经能用；下面照实标。</p>
        </div>
        <ol className="status-list">
          {statuses.map((item) => (
            <li className="status-row" key={item.title} data-state={item.state}>
              <div>
                <span className="status-badge">{item.label}</span>
              </div>
              <div>
                <h3>{item.title}</h3>
                <p>{item.note}</p>
              </div>
            </li>
          ))}
        </ol>
      </section>

      <section className="section wrap" id="surfaces">
        <div className="section-head">
          <div>
            <div className="section-label">SURFACES</div>
            <h2>命令行 / 网页版 / 工作台</h2>
          </div>
          <p>展示在 lite，维护在 studio，检查在 cli——读写分工，互不越界。</p>
        </div>
        <div className="surfaces-grid">
          {surfaces.map((surface) => (
            <article className="surface" key={surface.name}>
              <div className="surface-head">
                <h3>{surface.name}</h3>
                <span className="surface-state">{surface.state}</span>
              </div>
              <div className="surface-kind">{surface.kind}</div>
              <p>{surface.note}</p>
              {surface.href ? (
                <a
                  className="surface-link"
                  href={surface.href}
                  target="_blank"
                  rel="noreferrer"
                >
                  看源码 <span>→</span>
                </a>
              ) : null}
            </article>
          ))}
        </div>
      </section>

      <section className="section install wrap" id="install">
        <div className="section-head">
          <div>
            <div className="section-label">GET STARTED</div>
            <h2>装上，跑一条命令</h2>
          </div>
          <p>命令与用法逐字取自 CLI 文档。</p>
        </div>

        <div className="install-block">
          <div className="block-label">安装</div>
          <code className="cmd-line">{install.installCmd}</code>
        </div>

        <div className="install-grid">
          <div className="install-block">
            <div className="block-label">用法</div>
            {install.usage.map((line) => (
              <code className="cmd-line" key={line}>
                {line}
              </code>
            ))}
          </div>
          <div className="install-block">
            <div className="block-label">常用</div>
            {install.examples.map((line) => (
              <code className="cmd-line" key={line}>
                {line}
              </code>
            ))}
          </div>
        </div>

        <p className="install-note">{install.note}</p>

        <ul className="flags">
          {install.flags.map((flag) => (
            <li key={flag.flag}>
              <code>{flag.flag}</code>
              <span>{flag.note}</span>
            </li>
          ))}
        </ul>

        <p className="note-box">{install.betweenNote}</p>
      </section>
    </>
  )
}

export default Home
