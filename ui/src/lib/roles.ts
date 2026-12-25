import type { Role } from '../api/gql/graphql'

/** Display names for each rank, highest first. */
export const ROLE_LABELS: Record<Role, string> = {
  ADMIRAL: 'Admiral',
  CAPTAIN: 'Captain',
  OPERATOR: 'Operator',
  CREW: 'Crew',
  VISITOR: 'Visitor',
}
