import { useEffect, useRef, useState } from 'react'
import { useApolloClient } from '@apollo/client/react'
import { MAX_MOD_SIZE, ModsQuery, uploadMod } from '../api/mods'
import { formatBytes } from '../lib/format'

/**
 * Upload one mod file with a progress bar. Apollo isn't involved in the
 * upload itself (it's plain HTTP), so this hook keeps its own state, then
 * asks Apollo to refetch the list once the file is saved.
 */
export function useUploadMod(serverId: string) {
  const client = useApolloClient()
  const [progress, setProgress] = useState<number | null>(null) // null = not uploading
  const [error, setError] = useState<string | null>(null)
  // The controller for the upload in flight, so Cancel (or leaving the
  // page) can stop it. A ref, because changing it shouldn't re-render.
  const controller = useRef<AbortController | null>(null)

  // Leaving the page cancels an upload that's still going.
  useEffect(() => () => controller.current?.abort(), [])

  async function upload(file: File) {
    setError(null)
    if (file.size > MAX_MOD_SIZE) {
      setError(
        `${file.name} is ${formatBytes(file.size)}; the limit is ${formatBytes(MAX_MOD_SIZE)}.`,
      )
      return false
    }

    controller.current = new AbortController()
    setProgress(0)
    try {
      await uploadMod(serverId, file, file.name, {
        onProgress: setProgress,
        signal: controller.current.signal,
      })
      await client.refetchQueries({ include: [ModsQuery] })
      return true
    } catch (err) {
      // Cancelling isn't an error worth showing.
      if (!(err instanceof DOMException && err.name === 'AbortError')) {
        setError(err instanceof Error ? err.message : 'Upload failed.')
      }
      return false
    } finally {
      controller.current = null
      setProgress(null)
    }
  }

  function cancel() {
    controller.current?.abort()
  }

  return { upload, cancel, progress, uploading: progress !== null, error }
}
