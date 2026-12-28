import type { ServerStatus } from '../../api/gql/graphql'
import { Panel } from '../../components/Panel/Panel'
import { useMemoryPull } from '../../hooks/useMemoryPull'
import { countPods, sonarPosition } from '../../lib/bridge'
import { cx } from '../../lib/cx'
import { STATUS_STYLE } from '../../lib/serverStatus'
import styles from './BridgeScreen.module.css'

type SonarPod = { id: string; status: ServerStatus }

/** Every pod as a blip on a sonar screen, with the counts beside it. */
export function SonarPanel({ pods }: { pods: SonarPod[] }) {
  const counts = countPods(pods.map((pod) => pod.status))
  return (
    <Panel label="Sonar">
      <div className={styles.sonar}>
        {/* Decoration: the counts next to it say the same in words. */}
        <div className={styles.scope} aria-hidden="true">
          <div className={styles.sweep} />
          {pods.map((pod) => (
            <SonarBlip key={pod.id} pod={pod} />
          ))}
        </div>

        <dl className={styles.counts}>
          <dt className={styles.running}>{counts.running}</dt>
          <dd>Running</dd>
          <dt>{counts.stopped}</dt>
          <dd>Stopped</dd>
          {counts.trouble > 0 && (
            <>
              <dt className={styles.trouble}>{counts.trouble}</dt>
              <dd>Need a look</dd>
            </>
          )}
        </dl>
      </div>
    </Panel>
  )
}

const BLIP_TONES = { ok: styles.ok, busy: styles.ok, off: undefined, bad: styles.bad }

/**
 * One pod's blip. It's a component of its own because each blip needs its
 * own useMemoryPull, and hooks can't be called inside map.
 */
function SonarBlip({ pod }: { pod: SonarPod }) {
  const pull = useMemoryPull(pod.id, pod.status === 'RUNNING')
  const { left, top } = sonarPosition(pod.id, pull)

  return (
    <span
      className={cx(styles.blip, BLIP_TONES[STATUS_STYLE[pod.status].tone])}
      style={{ left: `${left}%`, top: `${top}%` }}
    />
  )
}
