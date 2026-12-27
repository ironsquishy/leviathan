import { useState } from 'react'
import { Button } from '../../components/Button/Button'
import styles from './Account.module.css'

type RecoveryCodesProps = {
  codes: string[]
  onDone: () => void
}

/**
 * The ten recovery codes, shown once. Each one logs you in a single time if
 * your phone is lost. Go only keeps their hashes, so it can't show them again.
 */
export function RecoveryCodes({ codes, onDone }: RecoveryCodesProps) {
  const [copied, setCopied] = useState(false)

  async function copy() {
    try {
      await navigator.clipboard.writeText(codes.join('\n'))
      setCopied(true)
    } catch {
      // Refused: the codes are still on screen to select by hand.
    }
  }

  return (
    <div className={styles.form} role="status">
      <p className={styles.muted}>
        Two-factor login is on. Save these recovery codes somewhere safe, like a password manager.
        Each works once if you lose your phone. They won’t be shown again.
      </p>
      <ul className={styles.codes}>
        {codes.map((code) => (
          <li key={code}>{code}</li>
        ))}
      </ul>
      <div className={styles.actions}>
        <Button onClick={copy}>{copied ? 'Copied' : 'Copy all'}</Button>
        <Button variant="ghost" onClick={onDone}>
          I’ve saved them
        </Button>
      </div>
    </div>
  )
}
