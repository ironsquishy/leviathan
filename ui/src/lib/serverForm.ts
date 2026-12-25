import type { GamesQuery, LimitsInput, SettingInput } from '../api/gql/graphql'

export type Game = GamesQuery['games'][number]
export type GameSetting = Game['settings'][number]

/** Every form value is kept as a string, like the server's settings are. */
export type FormValues = Record<string, string>

/** Same rule as Go's serverNamePattern in internal/service/create.go. */
export const NAME_PATTERN = /^[a-z0-9][a-z0-9-]{0,31}$/

/** Each setting starts at its default. A BOOL with no default starts off. */
export function defaultValues(game: Game): FormValues {
  return Object.fromEntries(
    game.settings.map((s) => [s.key, s.default || (s.type === 'BOOL' ? 'false' : '')]),
  )
}

/** Only the settings that differ from their defaults, as the API asks. */
export function changedSettings(game: Game, values: FormValues): SettingInput[] {
  const defaults = defaultValues(game)
  return game.settings
    .filter((s) => values[s.key] !== defaults[s.key])
    .map((s) => ({ key: s.key, value: values[s.key] }))
}

/**
 * The smallest memory limit Go accepts: 256 MB, or the game's own memory
 * setting (like "2G") plus 512 MB for everything else in the container.
 */
export function minMemoryLimitMB(values: FormValues) {
  const match = /^(\d+)([GM])$/.exec(values.memory ?? '')
  if (!match) return 256
  const gameMB = Number(match[1]) * (match[2] === 'G' ? 1024 : 1)
  return Math.max(256, gameMB + 512)
}

/** '' means no limit; anything else becomes a number. */
export function toLimits(memoryMB: string, cpuCores: string): LimitsInput {
  return {
    memoryMB: memoryMB === '' ? null : Number(memoryMB),
    cpuCores: cpuCores === '' ? null : Number(cpuCores),
  }
}

/**
 * The first problem with the form, in words, or null when it's ready to
 * send. Go checks all of this again; checking here just answers faster.
 */
export function validate(
  game: Game,
  name: string,
  values: FormValues,
  limits: LimitsInput,
): string | null {
  if (!NAME_PATTERN.test(name)) {
    return 'Name: up to 32 lowercase letters, digits or dashes, starting with a letter or digit.'
  }
  for (const s of game.settings) {
    if (s.accept && values[s.key] !== 'true') return `Tick “${s.label}” to continue.`
    if (s.required && values[s.key] === '') return `${s.label} is required.`
  }
  if (limits.memoryMB != null) {
    const min = minMemoryLimitMB(values)
    if (!Number.isInteger(limits.memoryMB) || limits.memoryMB < min) {
      return `Memory limit: at least ${min} MB with these settings.`
    }
  }
  if (limits.cpuCores != null && !(limits.cpuCores >= 0.1)) {
    return 'CPU limit: at least 0.1 cores.'
  }
  return null
}
