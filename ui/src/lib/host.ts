/** How worried a meter should look. */
export type MeterTone = 'normal' | 'warn' | 'danger'

/** used of total as 0 to 100. A total of 0 (no swap, say) counts as 0%. */
export function percentOf(used: number, total: number) {
  return total > 0 ? (used / total) * 100 : 0
}

/** Amber from 75%, red from 90%. Plain function, no React. */
export function meterTone(percent: number): MeterTone {
  if (percent >= 90) return 'danger'
  if (percent >= 75) return 'warn'
  return 'normal'
}
