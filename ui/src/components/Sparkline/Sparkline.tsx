import styles from './Sparkline.module.css'

type SparklineProps = {
  label: string
  values: number[]
  /** Turns a number into text, e.g. formatBytes. */
  format: (value: number) => string
  /** The top of the chart. Defaults to the biggest value. */
  max?: number
}

// The SVG draws in its own 100 × 32 box and stretches to fit; the line
// keeps its width thanks to vector-effect in the markup.
const W = 100
const H = 32

/**
 * A small line chart with no axes: the shape over time, plus the latest
 * and highest values in words.
 */
export function Sparkline({ label, values, format, max }: SparklineProps) {
  if (values.length < 2) {
    return (
      <figure className={styles.chart}>
        <figcaption className={styles.head}>
          <span className={styles.label}>{label}</span>
        </figcaption>
        <div className={styles.empty}>Not enough history yet</div>
      </figure>
    )
  }

  const peak = Math.max(...values)
  const top = Math.max(max ?? peak, 1e-9) // never divide by zero
  const step = W / (values.length - 1)
  const points = values.map((v, i) => `${i * step},${H - (Math.min(v, top) / top) * H}`)
  const line = points.join(' ')
  const area = `0,${H} ${line} ${W},${H}`

  return (
    <figure className={styles.chart}>
      <figcaption className={styles.head}>
        <span className={styles.label}>{label}</span>
        <span>
          now {format(values[values.length - 1])} · peak {format(peak)}
        </span>
      </figcaption>
      <svg
        className={styles.svg}
        viewBox={`0 0 ${W} ${H}`}
        preserveAspectRatio="none"
        role="img"
        aria-label={`${label}: now ${format(values[values.length - 1])}, peak ${format(peak)}`}
      >
        <polygon className={styles.area} points={area} />
        <polyline className={styles.line} points={line} vectorEffect="non-scaling-stroke" />
      </svg>
    </figure>
  )
}
