import { useState } from 'react'
import { Button } from '../../components/Button/Button'
import { Panel } from '../../components/Panel/Panel'
import type { Handover } from '../../hooks/useCrew'
import styles from './CrewScreen.module.css'

type HandoverPanelProps = {
  handover: Handover
  onDone: () => void
}

/**
 * Shows a new one-time passphrase. Go doesn't keep it, so this is the only
 * chance to copy it. The person changes it in Settings after logging in.
 */
export function HandoverPanel({ handover, onDone }: HandoverPanelProps) {
  const [copied, setCopied] = useState(false)

  async function copy() {
    try {
      await navigator.clipboard.writeText(handover.passphrase)
      setCopied(true)
    } catch {
      // Clipboard access can be refused; the text is still there to select.
    }
  }

  return (
    <Panel label="Passphrase for handover" accent>
      {/* role="status" makes screen readers announce the panel appearing. */}
      <div className={styles.handover} role="status">
        <p className={styles.muted}>
          Send this to <b>{handover.username}</b> privately. It’s shown once and can’t be seen
          again. They can change it in Settings after logging in.
        </p>
        <code className={styles.secret}>{handover.passphrase}</code>
        <div className={styles.actions}>
          <Button onClick={copy}>{copied ? 'Copied' : 'Copy'}</Button>
          <Button variant="ghost" onClick={onDone}>
            Done
          </Button>
        </div>
      </div>
    </Panel>
  )
}
