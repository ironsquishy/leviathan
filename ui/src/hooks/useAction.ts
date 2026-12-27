import { useState } from 'react'

/**
 * Busy and error state for one async action, like a form submit. `run`
 * returns true when the action worked, and keeps Go's error message when
 * it threw.
 */
export function useAction() {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function run(action: () => Promise<unknown>) {
    setBusy(true)
    setError(null)
    try {
      await action()
      return true
    } catch (err) {
      setError(err instanceof Error ? err.message : 'That didn’t work.')
      return false
    } finally {
      setBusy(false)
    }
  }

  return { run, busy, error }
}
