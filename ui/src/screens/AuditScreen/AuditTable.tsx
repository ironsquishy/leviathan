import { Button } from '../../components/Button/Button'
import { Panel } from '../../components/Panel/Panel'
import { useAuditLog, type AuditFilter } from '../../hooks/useAuditLog'
import { auditTone } from '../../lib/audit'
import { cx } from '../../lib/cx'
import { formatDateTime } from '../../lib/time'
import styles from './AuditScreen.module.css'

/** The events matching `filter`, newest first, with Load more at the bottom. */
export function AuditTable({ filter }: { filter: AuditFilter }) {
  const { events, loading, error, hasMore, loadMore, loadingMore } = useAuditLog(filter)
  const tones = { danger: styles.danger, warn: styles.warn, normal: undefined }

  return (
    <Panel label="Events">
      {error ? (
        <p className={styles.error} role="alert">
          {error.message}
        </p>
      ) : loading && events.length === 0 ? (
        <p className={styles.muted}>Loading events...</p>
      ) : events.length === 0 ? (
        <p className={styles.muted}>Nothing matches. Try clearing the filter.</p>
      ) : (
        <>
          <div className={styles.scroll}>
            <table className={styles.table}>
              <thead>
                <tr>
                  <th scope="col">When</th>
                  <th scope="col">Who</th>
                  <th scope="col">Action</th>
                  <th scope="col">Target</th>
                  <th scope="col">Detail</th>
                  <th scope="col">IP</th>
                </tr>
              </thead>
              <tbody>
                {events.map((event) => (
                  <tr key={event.id}>
                    <td className={styles.when}>
                      {/* <time> marks it as a date for browsers and screen readers. */}
                      <time dateTime={event.at}>{formatDateTime(event.at)}</time>
                    </td>
                    <td className={styles.actor}>{event.actor}</td>
                    <td>
                      <span className={cx(styles.action, tones[auditTone(event.action)])}>
                        {event.action}
                      </span>
                    </td>
                    <td>{event.target}</td>
                    <td className={styles.detail}>{event.detail}</td>
                    <td className={styles.ip}>{event.ip}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {hasMore && (
            <div className={styles.more}>
              <Button variant="ghost" onClick={loadMore} disabled={loadingMore}>
                {loadingMore ? 'Loading...' : 'Load older events'}
              </Button>
            </div>
          )}
        </>
      )}
    </Panel>
  )
}
