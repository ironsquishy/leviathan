import type { ReactNode } from 'react'
import { cx } from '../../lib/cx'
import styles from './Panel.module.css'

type PanelProps = {
  /** Small mono label at the top, e.g. "REACTOR STATUS". */
  label?: string
  /** Draw the border in the accent color. */
  accent?: boolean
  children: ReactNode
}

export function Panel({ label, accent = false, children }: PanelProps) {
  return (
    <section className={cx(styles.frame, accent && styles.accent)}>
      <div className={styles.body}>
        {label && <span className={styles.label}>{label}</span>}
        {children}
      </div>
    </section>
  )
}
