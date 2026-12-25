import type { ReactNode } from 'react'
import { usePermission } from '../../hooks/usePermission'
import type { Permission } from '../../lib/permissions'

type CanProps = {
  permission: Permission
  /**
   * Either what to show when allowed, or a function that gets `allowed`
   * and always renders, e.g. to disable a button instead of hiding it.
   */
  children: ReactNode | ((allowed: boolean) => ReactNode)
  /** What to show instead when not allowed. Nothing by default. */
  otherwise?: ReactNode
}

/**
 * Can shows its children only to users whose rank has `permission`.
 *
 *   <Can permission="server.delete"><DeleteButton /></Can>
 *   <Can permission="server.control">{(ok) => <Button disabled={!ok}>Start</Button>}</Can>
 */
export function Can({ permission, children, otherwise = null }: CanProps) {
  const allowed = usePermission(permission)

  if (typeof children === 'function') {
    return children(allowed)
  }
  return allowed ? children : otherwise
}
