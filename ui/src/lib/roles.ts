import type { Role } from '../api/gql/graphql'

/** Display names for each rank, highest first. */
export const ROLE_LABELS: Record<Role, string> = {
  ADMIRAL: 'Admiral',
  CAPTAIN: 'Captain',
  OPERATOR: 'Operator',
  CREW: 'Crew',
  VISITOR: 'Visitor',
}

/** Every rank, highest first. Same order as ROLE_LABELS. */
export const ROLES = Object.keys(ROLE_LABELS) as Role[]

/** True when `a` is a higher rank than `b`. Mirrors Role.Outranks in Go. */
export function outranks(a: Role, b: Role) {
  return ROLES.indexOf(a) < ROLES.indexOf(b)
}

/** The ranks `me` may hand out: every one below their own. */
export function rolesBelow(me: Role) {
  return ROLES.filter((role) => outranks(me, role))
}
