// Login and logout are plain REST endpoints on the Go server, not GraphQL,
// because they set and clear the session cookie.

export type LoginInput = {
    username: string
    password: string
    /** 6-digit app code or a recovery code, only for accounts with 2FA. */
    code?: string
}

export type LoginResult = 
  | { kind: 'ok'; username: string }
  | { kind: 'needCode'; message: string }
  | { kind: 'wrongCode'; message: string }
  | { kind: 'invalid'; message: string }
  | { kind: 'rateLimited'; message: string; retryAfterSeconds: number }
  | { kind: 'error'; message: string }

type ErrorBody = {error?: string; twoFactorRequired?: boolean }

/**
 * login sends the credentials to POST /api/login. On success the server
 * sets an HttpOnly session cookie; JavaScript never sees the token.
 *
 * baseUrl is '' on the web (same origin). A React Native app would pass
 * the server's full address.
 */
export async function login(input: LoginInput, baseUrl = ''): Promise<LoginResult> {
    let res: Response

    try {
        res = await fetch(`${baseUrl}/api/login`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json'},
            credentials: 'same-origin',
            body: JSON.stringify(input)
        })
    } catch {
        return { kind: 'error', message: 'Cannot reach server'}
    }

    if (res.ok) {
        const body = (await res.json()) as {username: string}
        return {kind: "ok", username: body.username}
    }

    const body = (await res.json().catch(() => ({}))) as ErrorBody
    const message = body.error ?? `Login failed (${res.status})`

    if (res.status === 429) {
        const retryAfterSeconds = Number(res.headers.get('Retry-After')) || 60
        return { kind: 'rateLimited', message, retryAfterSeconds}
    }

    if(res.status === 401 && body.twoFactorRequired) {
        // The passphrase was right. No code sent yet means "ask for one";
        // a code that was sent and refused means "wrong code".

        return input.code
            ? { kind: 'wrongCode', message}
            : { kind: 'needCode', message}
    }
    if (res.status === 401) {
        return { kind: 'invalid', message }
    }
    return {kind: 'error', message }
}

/** logout ends the session on the server and clears the cookie. */
export async function logout(baseUrl = ''): Promise<void> {
  await fetch(`${baseUrl}/api/logout`, { method: 'POST', credentials: 'same-origin' })
}
