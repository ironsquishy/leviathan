import { gameHost } from '../lib/connect'
import { useServerInfo } from './useServerInfo'

/**
 * The host players connect to, from the server's public_address setting
 * or the address this page was opened at. Apollo caches the server info,
 * so every pod on screen shares one request.
 */
export function useGameHost() {
  const { info } = useServerInfo()
  return gameHost(info?.publicAddress, window.location.hostname)
}
