import { Panel } from '../../components/Panel/Panel'
import { RoleBadge } from '../../components/RoleBadge/RoleBadge'
import type { Role } from '../../api/gql/graphql'
import { PERMISSIONS, type Permission } from '../../lib/permissions'
import styles from './CrewScreen.module.css'

type RanksPanelProps = {
  roles: { role: Role; permissions: string[] }[]
}

/**
 * What each rank may do: one row per permission, one column per rank. The
 * ticks come from Go's `roles` query, so this table can't drift from the
 * real rules; the descriptions come from lib/permissions.
 */
export function RanksPanel({ roles }: RanksPanelProps) {
  const permissions = Object.keys(PERMISSIONS) as Permission[]

  return (
    <Panel label="Ranks">
      <div className={styles.scroll}>
        <table className={styles.table}>
          <thead>
            <tr>
              <th scope="col">Permission</th>
              {roles.map(({ role }) => (
                <th key={role} scope="col" className={styles.center}>
                  <RoleBadge role={role} />
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {permissions.map((permission) => (
              <tr key={permission}>
                <th scope="row" className={styles.permission}>
                  {PERMISSIONS[permission]}
                </th>
                {roles.map(({ role, permissions: granted }) => (
                  <td key={role} className={styles.center}>
                    {granted.includes(permission) ? (
                      <span className={styles.yes} aria-label="Yes">
                        ✓
                      </span>
                    ) : (
                      <span className={styles.no} aria-label="No">
                        –
                      </span>
                    )}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Panel>
  )
}
