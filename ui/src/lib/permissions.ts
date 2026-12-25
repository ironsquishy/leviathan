// Every permission the server knows, with a plain-English description.
// Keep in sync with internal/service/permissions.go.
//
// The server is the real gate: it refuses anything your rank can't do.
// The UI only uses this to hide controls you couldn't use anyway.
export const PERMISSIONS = {
  'server.view': 'See servers, their status and logs',
  'server.control': 'Start and stop servers',
  'server.console': 'Send console commands',
  'server.create': 'Create servers',
  'server.delete': 'Delete servers',
  'server.config': 'Change game settings',
  'server.mods': 'Upload and delete mods',
  'users.view': 'See dashboard users',
  'users.manage': 'Change users’ ranks',
  'audit.view': 'Read the audit log',
  'host.view': 'See the machine’s CPU, memory and disk',
} as const

/** One of the keys above, such as 'server.control'. */
export type Permission = keyof typeof PERMISSIONS

/** True when `granted` (from `me.permissions`) includes `permission`. */
export function hasPermission(granted: readonly string[] | undefined, permission: Permission) {
  return granted?.includes(permission) ?? false
}
