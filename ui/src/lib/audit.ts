/** How loud an audit event should look in the table. */
export type AuditTone = 'danger' | 'warn' | 'normal'

/**
 * Failed logins and things that remove or weaken something stand out, so
 * they're easy to spot when scanning the log. Plain function, no React.
 */
export function auditTone(action: string): AuditTone {
  if (action.endsWith('_failed')) return 'danger'
  if (/\.(delete|disable|reset)$/.test(action) || action.endsWith('passphrase_reset')) return 'warn'
  return 'normal'
}
