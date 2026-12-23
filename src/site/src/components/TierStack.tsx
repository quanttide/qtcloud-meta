import { tiers } from '../content'

function TierStack() {
  return (
    <div className="tier-stack" aria-label="三层极简架构：L3 范式层、L2 本体层、L1 主数据层">
      {tiers.map((tier) => (
        <div className="tier" key={tier.level}>
          <div className="tier-head">
            <span className="tier-level">{tier.level}</span>
            <h3>{tier.name}</h3>
          </div>
          <p>{tier.note}</p>
        </div>
      ))}
      <div className="tier-base">
        一台机器 · 一个 SQLite 文件 · 全部本地运行，无需 Docker、Kafka、Neo4j、DataHub
      </div>
    </div>
  )
}

export default TierStack
