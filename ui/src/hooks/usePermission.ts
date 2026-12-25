import { hasPermission, type Permission } from '../lib/permissions'
import { useAuth } from './useAuth'

/** True when the logged-in user's rank includes `permission`. */
export function usePermission(permission: Permission) {
  const { user } = useAuth()
  return hasPermission(user?.permissions, permission)
}
