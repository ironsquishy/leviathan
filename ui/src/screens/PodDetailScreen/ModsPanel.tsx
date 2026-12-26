import { useState, type ChangeEvent } from 'react'
import { Button } from '../../components/Button/Button'
import buttonStyles from '../../components/Button/Button.module.css'
import { Can } from '../../components/Can/Can'
import { Panel } from '../../components/Panel/Panel'
import { useDeleteMod, useMods } from '../../hooks/useMods'
import { useUploadMod } from '../../hooks/useUploadMod'
import { cx } from '../../lib/cx'
import { formatBytes } from '../../lib/format'
import { formatDateTime } from '../../lib/time'
import detailStyles from './PodDetailScreen.module.css'
import styles from './ModsPanel.module.css'

type ModsPanelProps = {
  id: string
  running: boolean
  /** Which files belong here, from the game, e.g. "Mod .jar files...". */
  help: string
}

/**
 * The pod's mods folder: the files in it, an upload box with a progress
 * bar, and Delete on each file. Everyone who can see the pod sees the
 * list; changing it needs server.mods. Changes apply at the next start.
 */
export function ModsPanel({ id, running, help }: ModsPanelProps) {
  const { mods, loading, error } = useMods(id)
  const { upload, cancel, progress, uploading, error: uploadError } = useUploadMod(id)
  const { remove, deleting, error: deleteError } = useDeleteMod(id)
  // The file whose Delete was pressed once and is waiting for Confirm.
  const [confirming, setConfirming] = useState<string | null>(null)
  const [changed, setChanged] = useState(false)

  async function handleFile(e: ChangeEvent<HTMLInputElement>) {
    const input = e.target
    const file = input.files?.[0]
    if (!file) return
    if (await upload(file)) setChanged(true)
    // Clear the input so picking the same file again still fires onChange.
    input.value = ''
  }

  async function handleDelete(name: string) {
    setConfirming(null)
    if (await remove(name)) setChanged(true)
  }

  return (
    <Panel label="Mods">
      <p className={detailStyles.muted}>{help}</p>

      {loading && mods.length === 0 && <p className={detailStyles.muted}>Loading mods...</p>}
      {error && (
        <p className={detailStyles.error} role="alert">
          {error.message}
        </p>
      )}
      {!loading && !error && mods.length === 0 && (
        <p className={cx(detailStyles.muted, detailStyles.footnote)}>No mods yet.</p>
      )}

      {mods.length > 0 && (
        <ul className={styles.list}>
          {mods.map((mod) => (
            <li key={mod.name} className={styles.item}>
              <div className={styles.file}>
                <span className={styles.name}>{mod.name}</span>
                <span className={styles.meta}>
                  {formatBytes(mod.size)} · {formatDateTime(mod.modifiedAt)}
                </span>
              </div>

              <Can permission="server.mods">
                <div className={styles.rowActions}>
                  {confirming === mod.name ? (
                    <>
                      <Button variant="ghost" onClick={() => setConfirming(null)}>
                        Keep
                      </Button>
                      <Button
                        variant="danger"
                        disabled={deleting}
                        onClick={() => handleDelete(mod.name)}
                        aria-label={`Confirm delete ${mod.name}`}
                      >
                        Confirm
                      </Button>
                    </>
                  ) : (
                    <Button
                      variant="ghost"
                      onClick={() => setConfirming(mod.name)}
                      aria-label={`Delete ${mod.name}`}
                    >
                      Delete
                    </Button>
                  )}
                </div>
              </Can>
            </li>
          ))}
        </ul>
      )}

      {deleteError && (
        <p className={detailStyles.error} role="alert">
          {deleteError.message}
        </p>
      )}

      <Can permission="server.mods">
        <div className={styles.upload}>
          {uploading ? (
            <div className={styles.uploadRow}>
              {/* A real <progress> element, so screen readers announce it. */}
              <progress
                className={styles.progress}
                value={progress ?? 0}
                max={1}
                aria-label="Upload progress"
              />
              <span className={styles.meta}>{Math.round((progress ?? 0) * 100)}%</span>
              <Button variant="ghost" onClick={cancel}>
                Cancel
              </Button>
            </div>
          ) : (
            <div>
              {/* The browser's file input can't be styled, so it's hidden and
                  its label wears the button style instead. */}
              <input
                id="mod-file"
                type="file"
                className={cx('sr-only', styles.input)}
                onChange={handleFile}
              />
              <label
                htmlFor="mod-file"
                className={cx(buttonStyles.button, buttonStyles.primary, styles.pick)}
              >
                Upload a mod
              </label>
            </div>
          )}
          <span className={styles.meta}>
            One file at a time, up to 256 MB. A file with the same name is replaced.
          </span>
          {uploadError && (
            <p className={detailStyles.error} role="alert">
              {uploadError}
            </p>
          )}
        </div>
      </Can>

      {changed && running && (
        <p className={cx(detailStyles.muted, detailStyles.footnote)} role="status">
          Restart the pod to load the changes.
        </p>
      )}
    </Panel>
  )
}
