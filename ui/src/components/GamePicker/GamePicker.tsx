import type { Game } from '../../lib/serverForm'
import styles from './GamePicker.module.css'

type GamePickerProps = {
  games: Game[]
  value: string | null
  onChange: (key: string) => void
}

/**
 * A grid of game tiles. Underneath they're radio buttons in a fieldset, so
 * arrow keys move between them and screen readers say "1 of 3".
 */
export function GamePicker({ games, value, onChange }: GamePickerProps) {
  return (
    <fieldset className={styles.picker}>
      <legend className={styles.legend}>Game</legend>
      {games.map((game) => (
        <label key={game.key} className={styles.tile}>
          <input
            type="radio"
            name="game"
            className={styles.radio}
            value={game.key}
            checked={value === game.key}
            onChange={() => onChange(game.key)}
          />
          <span className={styles.name}>{game.name}</span>
          <span className={styles.meta}>{game.settings.length} settings</span>
        </label>
      ))}
    </fieldset>
  )
}
