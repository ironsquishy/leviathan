/**
 * Shell-style history for the command box: Up goes back through earlier
 * commands, Down comes forward, and past the newest you get an empty box.
 * Plain functions on plain data, so this has nothing to do with React.
 */
export type History = {
  /** Oldest first. */
  entries: string[]
  /** Where Up/Down has got to; entries.length means "not browsing". */
  cursor: number
}

export const emptyHistory: History = { entries: [], cursor: 0 }

/** Remember a command that was just sent. Repeats in a row are kept once. */
export function remember(history: History, command: string): History {
  const entries =
    history.entries.at(-1) === command ? history.entries : [...history.entries, command].slice(-50)
  return { entries, cursor: entries.length }
}

/** Move back (-1) or forward (+1). Returns the new history and the text to show. */
export function step(history: History, by: -1 | 1): [History, string] {
  const cursor = Math.min(Math.max(history.cursor + by, 0), history.entries.length)
  return [{ ...history, cursor }, history.entries[cursor] ?? '']
}
