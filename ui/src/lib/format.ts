const UNITS = ['B', 'KB', 'MB', 'GB', 'TB']

/** 1536 → "1.5 KB". Uses 1024 per step, like Docker and most OS tools. */
export function formatBytes(bytes: number) {
  let value = bytes
  let unit = 0
  while (value >= 1024 && unit < UNITS.length - 1) {
    value /= 1024
    unit++
  }
  // One decimal for small numbers, none once it's 10 or more.
  return `${value.toFixed(value < 10 && unit > 0 ? 1 : 0)} ${UNITS[unit]}`
}

/** 0.4567 → "0.46 cores", 1 → "1.00 core". */
export function formatCores(cores: number) {
  return `${cores.toFixed(2)} ${cores === 1 ? 'core' : 'cores'}`
}

/** 2048 → "2.0 KB/s". For network speeds, which Go sends in bytes per second. */
export function formatRate(bytesPerSecond: number) {
  return `${formatBytes(bytesPerSecond)}/s`
}

/** 42.345 → "42%". */
export function formatPercent(percent: number) {
  return `${Math.round(percent)}%`
}
