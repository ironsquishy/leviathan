/** Addresses a browser uses for this computer, which mean nothing to a friend. */
const LOCAL_HOSTS = new Set(['localhost', '127.0.0.1', '::1', '[::1]'])

/**
 * The host players should type into a game. The configured public address
 * wins. Otherwise the address the dashboard was opened at is a good guess,
 * unless that's this computer itself (as through an SSH tunnel). Null when
 * there's no good answer.
 */
export function gameHost(publicAddress: string | null | undefined, pageHost: string) {
  if (publicAddress) return publicAddress
  if (pageHost && !LOCAL_HOSTS.has(pageHost)) return pageHost
  return null
}

/** host:port, with brackets around an IPv6 address as games expect. */
export function connectAddress(host: string, port: number) {
  return host.includes(':') ? `[${host}]:${port}` : `${host}:${port}`
}

/** A line to send a friend: what the pod is and where to join it. */
export function inviteText(podName: string, gameName: string, address: string) {
  return `Join ${podName} (${gameName}) at ${address}`
}
