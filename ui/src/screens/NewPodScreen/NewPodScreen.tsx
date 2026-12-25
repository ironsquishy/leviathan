import { useState } from 'react'
import { GamePicker } from '../../components/GamePicker/GamePicker'
import { useGames } from '../../hooks/useGames'
import { PodForm } from './PodForm'
import styles from './NewPodScreen.module.css'

/** Pick a game, then fill in a form built from that game's settings. */
export function NewPodScreen() {
  const { games, loading, error } = useGames()
  const [gameKey, setGameKey] = useState<string | null>(null)
  const game = games.find((g) => g.key === gameKey)

  return (
    <section className={styles.screen}>
      <h1 style={{ fontSize: 36 }}>New pod</h1>

      {loading && <p className={styles.muted}>Loading games...</p>}
      {error && (
        <p className={styles.error} role="alert">
          Couldn’t load the games: {error.message}
        </p>
      )}

      {games.length > 0 && <GamePicker games={games} value={gameKey} onChange={setGameKey} />}

      {/* key: a different game means a brand-new form, not the old one reused. */}
      {game && <PodForm key={game.key} game={game} />}
    </section>
  )
}
