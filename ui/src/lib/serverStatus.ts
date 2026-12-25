import type { ServerStatus } from '../api/gql/graphql'

/** How each status looks: a short label and a color for the light. */
export const STATUS_STYLE: Record<ServerStatus, { label: string; tone: Tone }> = {
  RUNNING: { label: 'Running', tone: 'ok' },
  RESTARTING: { label: 'Working', tone: 'busy' },
  STOPPED: { label: 'Stopped', tone: 'off' },
  NOT_CREATED: { label: 'Not created', tone: 'off' },
  MISSING: { label: 'Container missing', tone: 'bad' },
  UNKNOWN: { label: 'Docker unreachable', tone: 'bad' },
}

export type Tone = 'ok' | 'busy' | 'off' | 'bad'

/** Only a stopped server can be started (the others have no container to start). */
export function canStart(status: ServerStatus) {
  return status === 'STOPPED'
}

/** A server that's up, or on its way up, can be stopped. */
export function canStop(status: ServerStatus) {
  return status === 'RUNNING' || status === 'RESTARTING'
}
