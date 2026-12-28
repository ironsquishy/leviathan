import type { ServerStatus } from '../api/gql/graphql'

/** How many pods are in each state, for the counts on the Bridge. */
export type PodCounts = { total: number; running: number; stopped: number; trouble: number }

/** Counts pods by state. "Trouble" is anything that needs a look: missing or unreachable. */
export function countPods(statuses: ServerStatus[]): PodCounts {
  const counts: PodCounts = { total: statuses.length, running: 0, stopped: 0, trouble: 0 }
  for (const status of statuses) {
    if (status === 'RUNNING' || status === 'RESTARTING') counts.running++
    else if (status === 'MISSING' || status === 'UNKNOWN') counts.trouble++
    else counts.stopped++
  }
  return counts
}

/**
 * A number from 0 to 1 that looks random but is always the same for the
 * same text and salt. Different salts give unrelated numbers from one id.
 */
function hashToUnit(text: string, salt: number) {
  // FNV-1a: mix each character into the hash.
  let hash = 2166136261 ^ salt
  for (const char of text) {
    hash ^= char.charCodeAt(0)
    hash = Math.imul(hash, 16777619)
  }
  // A final scramble, so ids like "1" and "2" land far apart.
  hash ^= hash >>> 16
  hash = Math.imul(hash, 0x85ebca6b)
  hash ^= hash >>> 13
  hash = Math.imul(hash, 0xc2b2ae35)
  hash ^= hash >>> 16
  // >>> 0 reads the bits as an unsigned number, 0 to 2^32 - 1.
  return (hash >>> 0) / 2 ** 32
}

/** How many recent memory readings the sonar looks at: about 30 seconds. */
const TREND_WINDOW = 30

/** Recent memory readings for one pod, and how hard they pull its blip. */
export type MemoryTrend = { samples: number[]; pull: number }

export const EMPTY_TREND: MemoryTrend = { samples: [], pull: 0 }

/**
 * How hard memory pulls a blip toward the middle, from 0 (not at all) to 1.
 * Two things pull: swinging up and down (unstable), and being close to the
 * pod's memory limit (high). Whichever is stronger wins. A pod without a
 * limit has no "high", so only swings move it.
 */
export function memoryPull(samples: number[], limit: number | null) {
  if (samples.length < 2) return 0

  const mean = samples.reduce((sum, x) => sum + x, 0) / samples.length
  if (mean <= 0) return 0

  // Standard deviation: how far readings stray from the average.
  const variance = samples.reduce((sum, x) => sum + (x - mean) ** 2, 0) / samples.length
  // Swings of 10% of the average or more count as fully unstable.
  const swing = Math.min((Math.sqrt(variance) / mean) * 10, 1)
  const fill = limit ? Math.min(mean / limit, 1) : 0

  return Math.max(swing, fill)
}

/**
 * Adds one memory reading. The pull only moves 4% of the way toward its
 * new target each time, so a blip drifts in small steps instead of
 * jumping, even when memory changes suddenly.
 */
export function nextTrend(trend: MemoryTrend, used: number, limit: number | null): MemoryTrend {
  const samples = [...trend.samples, used].slice(-TREND_WINDOW)
  const target = memoryPull(samples, limit)
  return { samples, pull: trend.pull + (target - trend.pull) * 0.04 }
}

/**
 * Where a pod's blip sits on the sonar, as percentages from the top left.
 * Its direction and home distance look random but come from the pod's id,
 * so a new pod lands somewhere new and the others stay put. Memory pull
 * draws it in from home toward the middle, along the same line.
 */
export function sonarPosition(id: string, pull = 0) {
  const angle = hashToUnit(id, 1) * 2 * Math.PI
  // Home is 22% to 42% from the middle: inside the rim, with room to move in.
  // The square root spreads homes evenly instead of bunching them inward.
  const home = 22 + Math.sqrt(hashToUnit(id, 2)) * 20
  // Full pull brings it a quarter of the way out from the middle.
  const radius = home * (1 - 0.75 * pull)
  return {
    left: 50 + radius * Math.cos(angle),
    top: 50 + radius * Math.sin(angle),
  }
}
