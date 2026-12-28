import { Link } from 'react-router'
import { Panel } from '../../components/Panel/Panel'
import { useRecentActivity } from '../../hooks/useRecentActivity'
import { formatDateTime } from '../../lib/time'
import styles from './BridgeScreen.module.css'

/** The last five things that happened, from the audit log. */
export function ActivityPanel() {
  const { events, loading, error } = useRecentActivity()

  return (
    <Panel label="Recent activity">
      {error ? (
        <p className={styles.error} role="alert">
          {error.message}
        </p>
      ) : loading && events.length === 0 ? (
        <p className={styles.muted}>Loading...</p>
      ) : events.length === 0 ? (
        <p className={styles.muted}>Nothing yet.</p>
      ) : (
        <ul className={styles.list}>
          {events.map((event) => (
            <li key={event.id} className={styles.event}>
              <time className={styles.when} dateTime={event.at}>
                {formatDateTime(event.at)}
              </time>
              <strong className={styles.who}>{event.actor}</strong>
              <span className={styles.what}>
                {event.action}
                {event.target && ` · ${event.target}`}
                {event.detail && ` · ${event.detail}`}
              </span>
            </li>
          ))}
        </ul>
      )}
      <Link className={styles.more} to="/audit">
        Full audit log ›
      </Link>
    </Panel>
  )
}
