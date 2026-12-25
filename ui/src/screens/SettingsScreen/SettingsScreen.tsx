import { Panel } from '../../components/Panel/Panel'
import { RoleBadge } from '../../components/RoleBadge/RoleBadge'
import { useAuth } from '../../hooks/useAuth'
import { cx } from '../../lib/cx'
import { hasPermission, PERMISSIONS, type Permission } from '../../lib/permissions'
import styles from './SettingsScreen.module.css'

// Object.entries always types keys as plain strings; we know they're
// Permissions because they come straight from PERMISSIONS.
const ALL = Object.entries(PERMISSIONS) as [Permission, string][]

export function SettingsScreen() {
  const { user } = useAuth()

  return (
    <section style={{ display: 'grid', gap: 24 }}>
      <h1 style={{ fontSize: 36 }}>Settings</h1>

      <Panel label="Clearance">
        {user && (
          <p style={{ margin: '0 0 16px' }}>
            What the <RoleBadge role={user.role} /> rank allows:
          </p>
        )}
        <ul className={styles.list}>
          {ALL.map(([permission, description]) => {
            const granted = hasPermission(user?.permissions, permission)
            return (
              <li
                key={permission}
                className={cx(styles.item, granted ? styles.granted : styles.denied)}
              >
                <span className={styles.mark} aria-hidden="true">
                  {granted ? '✓' : '—'}
                </span>
                <span className={styles.text}>
                  {description}
                  <span className="sr-only">{granted ? ' (allowed)' : ' (not allowed)'}</span>
                </span>
                <code className={styles.name}>{permission}</code>
              </li>
            )
          })}
        </ul>
      </Panel>

      <Panel label="Coming soon">
        <p style={{ margin: 0, color: 'var(--color-muted)' }}>
          Your passphrase and two-factor login. Built in F13.
        </p>
      </Panel>
    </section>
  )
}
