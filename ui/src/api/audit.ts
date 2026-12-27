import { graphql } from './gql'

// One page of the audit log, newest first. `before` is the id of the last
// event already shown, to get the page after it. Needs audit.view.
const auditLogQuery = /* GraphQL */ `
  query AuditLog($limit: Int!, $before: ID, $action: String, $actor: String) {
    auditLog(limit: $limit, before: $before, action: $action, actor: $actor) {
      id
      at
      actor
      action
      target
      detail
      ip
    }
  }
`

// Every action name the log uses, for the filter dropdown.
const auditActionsQuery = /* GraphQL */ `
  query AuditActions {
    auditActions
  }
`

export const AuditLogQuery = graphql(auditLogQuery)
export const AuditActionsQuery = graphql(auditActionsQuery)

/** Events per page. */
export const AUDIT_PAGE_SIZE = 50
