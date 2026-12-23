import type { Grid } from '../models'

export default function GridTable({ grid }: { grid: Grid }) {
  return (
    <section className="cat__grid" aria-label={grid.title}>
      <div className="cat__grid-head">
        <h2 className="cat__grid-title">{grid.title}</h2>
        <span className="cat__grid-dims">
          {grid.rowDim} × {grid.colDim}
        </span>
      </div>
      <div className="cat__row cat__row--header">
        <div className="cat__corner" />
        {grid.cols.map((col) => (
          <div key={col} className="cat__cell cat__cell--col">
            <span className="cat__col-label">{col}</span>
          </div>
        ))}
      </div>
      {grid.rows.map((row, r) => (
        <div key={row} className="cat__row">
          <div className="cat__corner">
            <span className="cat__row-label">{row}</span>
          </div>
          {grid.cells[r].map((cell) => (
            <div key={cell.name} className="cat__cell">
              <span className="cat__cell-name">{cell.name}</span>
              <span className="cat__cell-label">{cell.label}</span>
            </div>
          ))}
        </div>
      ))}
    </section>
  )
}
