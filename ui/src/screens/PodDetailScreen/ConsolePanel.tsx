import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from 'react'
import { Button } from '../../components/Button/Button'
import { Can } from '../../components/Can/Can'
import { Panel } from '../../components/Panel/Panel'
import { useConsole } from '../../hooks/useConsole'
import { useSendCommand } from '../../hooks/useSendCommand'
import { emptyHistory, remember, step } from '../../lib/commandHistory'
import styles from './ConsolePanel.module.css'

type ConsolePanelProps = {
  id: string
  running: boolean
  /** Whether this game takes commands at all (Minecraft does). */
  hasConsole: boolean
}

/** Lines we add ourselves start with a marker, so they can be colored. */
function lineClass(line: string) {
  if (line.startsWith('> ')) return styles.mine
  if (line.startsWith('! ')) return styles.bad
  return undefined
}

/**
 * The pod's live console: its log, kept scrolled to the newest line, and a
 * command line with Up/Down history. Everyone who can see the pod sees the
 * log; sending commands needs server.console.
 */
export function ConsolePanel({ id, running, hasConsole }: ConsolePanelProps) {
  const { lines, append, error } = useConsole(id)
  const { send, sending } = useSendCommand(id)
  const [command, setCommand] = useState('')
  const [history, setHistory] = useState(emptyHistory)

  // A ref reaches the real <pre> element, for scrolling. `stick` remembers
  // whether the reader is at the bottom; it's a ref, not state, because
  // changing it shouldn't re-render anything.
  const logRef = useRef<HTMLPreElement>(null)
  const stick = useRef(true)

  // After new lines are drawn, jump to the bottom, unless the reader has
  // scrolled up to read something.
  useEffect(() => {
    const log = logRef.current
    if (log && stick.current) log.scrollTop = log.scrollHeight
  }, [lines])

  function handleScroll() {
    const log = logRef.current
    if (log) stick.current = log.scrollHeight - log.scrollTop - log.clientHeight < 24
  }

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const text = command.trim()
    if (!text) return

    setCommand('')
    setHistory((h) => remember(h, text))
    stick.current = true
    append(`> ${text}`)

    try {
      const output = (await send(text)).trimEnd()
      if (output) append(...output.split('\n'))
    } catch (err) {
      append(`! ${err instanceof Error ? err.message : 'The command failed.'}`)
    }
  }

  function handleKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key !== 'ArrowUp' && e.key !== 'ArrowDown') return
    e.preventDefault() // don't move the text cursor
    const [next, text] = step(history, e.key === 'ArrowUp' ? -1 : 1)
    setHistory(next)
    setCommand(text)
  }

  return (
    <Panel label="Console" accent={running}>
      {/* role="log" tells screen readers this is a log; aria-live="off"
          stops them reading every new line aloud. */}
      <pre
        ref={logRef}
        className={styles.log}
        role="log"
        aria-live="off"
        aria-label="Console output"
        tabIndex={0}
        onScroll={handleScroll}
      >
        {error && (
          <span className={styles.bad}>
            ! {error.message}
            {'\n'}
          </span>
        )}
        {lines.length === 0 && !error && (
          <span className={styles.empty}>
            {running ? 'Waiting for output...' : 'No output. Start the pod to see its console.'}
          </span>
        )}
        {/* The index works as a key: a line never changes once it's shown. */}
        {lines.map((line, i) => (
          <span key={i} className={lineClass(line)}>
            {line}
            {'\n'}
          </span>
        ))}
      </pre>

      <Can permission="server.console">
        {(allowed) => {
          const why = !allowed
            ? 'Your rank can’t send commands'
            : !hasConsole
              ? 'This game doesn’t take commands'
              : !running
                ? 'Start the pod to send commands'
                : 'Type a command, e.g. say hello. Up and Down go through history.'
          const disabled = !allowed || !hasConsole || !running

          return (
            <form className={styles.prompt} onSubmit={handleSubmit}>
              <span className={styles.caret} aria-hidden="true">
                &gt;
              </span>
              <label htmlFor="console-command" className="sr-only">
                Command
              </label>
              <input
                id="console-command"
                className={styles.input}
                placeholder={why}
                title={why}
                autoComplete="off"
                autoCapitalize="none"
                spellCheck={false}
                disabled={disabled}
                value={command}
                onChange={(e) => setCommand(e.target.value)}
                onKeyDown={handleKeyDown}
              />
              <Button type="submit" disabled={disabled || sending || !command.trim()}>
                Send
              </Button>
            </form>
          )
        }}
      </Can>
    </Panel>
  )
}
