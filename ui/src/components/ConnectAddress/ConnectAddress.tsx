import { useGameHost } from '../../hooks/useGameHost'
import { connectAddress } from '../../lib/connect'
import { CopyButton } from '../CopyButton/CopyButton'
import styles from './ConnectAddress.module.css'

type ConnectAddressProps = {
  /** The pod's ports. Games are joined on the first one. */
  ports: ReadonlyArray<{ hostPort: number }>
}

/** What a player types into the game to join, with a Copy button. */
export function ConnectAddress({ ports }: ConnectAddressProps) {
  const host = useGameHost()
  const port = ports[0]?.hostPort

  if (port == null) return <span className={styles.hint}>No ports</span>

  if (host == null) {
    return (
      <span className={styles.connect}>
        <code className={styles.address}>Port {port}</code>
        <span className={styles.hint}>
          Players also need this machine’s address. Set public_address in Leviathan’s config to show
          it here.
        </span>
      </span>
    )
  }

  const address = connectAddress(host, port)

  return (
    <span className={styles.connect}>
      <code className={styles.address}>{address}</code>
      <CopyButton text={address} what={`address ${address}`} />
    </span>
  )
}
