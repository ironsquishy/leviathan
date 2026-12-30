import { useEffect, useState } from 'react'
import { cx } from '../../lib/cx'
import styles from './CopyButton.module.css'

type CopyState = 'idle' | 'copied' | 'failed'

type CopyButtonProps = {
  text: string
  /** What's being copied, for screen readers: "Copy {what}". */
  what: string
  /** The button's text before it's clicked. */
  label?: string
}

/** Copies text to the clipboard and says so for two seconds. */
export function CopyButton({ text, what, label = 'Copy' }: CopyButtonProps) {
  const [state, setState] = useState<CopyState>('idle')

  // Go back to "Copy" after a moment. The cleanup cancels the timer if the
  // button is clicked again or disappears first.
  useEffect(() => {
    if (state === 'idle') return
    const timer = setTimeout(() => setState('idle'), 2000)
    return () => clearTimeout(timer)
  }, [state])

  async function copy() {
    try {
      await navigator.clipboard.writeText(text)
      setState('copied')
    } catch {
      // Refused, or not over HTTPS. The text is still there to select.
      setState('failed')
    }
  }

  return (
    <button
      type="button"
      className={cx(styles.copy, styles[state])}
      onClick={copy}
      aria-label={state === 'idle' ? `${label} ${what}` : undefined}
      aria-live="polite"
    >
      {state === 'copied' ? 'Copied' : state === 'failed' ? 'Copy failed' : label}
    </button>
  )
}
