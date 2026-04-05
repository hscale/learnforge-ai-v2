import { ApolloClient, InMemoryCache, createHttpLink, ApolloLink } from '@apollo/client'
import { setContext } from '@apollo/client/link/context'
import { onError } from '@apollo/client/link/error'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

const STORAGE_KEY = 'bpms_tokens'

// ─── Token Refresh ─────────────────────────────────────────
// Silently refresh the access token using the stored refresh token.
// Returns the new access token string, or '' on failure (which triggers logout).

let refreshPromise: Promise<string> | null = null

async function refreshAccessToken(): Promise<string> {
  // Deduplicate concurrent refresh attempts
  if (refreshPromise) return refreshPromise
  refreshPromise = (async () => {
    try {
      const stored = localStorage.getItem(STORAGE_KEY)
      if (!stored) return ''
      const parsed = JSON.parse(stored)
      const refreshToken = parsed.refreshToken?.token
      if (!refreshToken) return ''

      const res = await fetch(`${API_URL}/graphql`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          query: 'mutation($appToken: String!) { renewToken(appToken: $appToken) { tokens { accessToken { token expiresAt } refreshToken { token } } } }',
          variables: { appToken: refreshToken },
        }),
      })
      if (!res.ok) return ''
      const json = await res.json()
      const tokens = json?.data?.renewToken?.tokens
      if (!tokens?.accessToken?.token) return ''

      // Persist refreshed tokens
      const newStored = {
        accessToken: tokens.accessToken,
        refreshToken: tokens.refreshToken || parsed.refreshToken,
      }
      localStorage.setItem(STORAGE_KEY, JSON.stringify(newStored))
      return tokens.accessToken.token as string
    } catch {
      return ''
    } finally {
      refreshPromise = null
    }
  })()
  return refreshPromise
}

/** Check if the stored access token is expired or about to expire (within 60s buffer). */
function isTokenExpired(): boolean {
  try {
    const stored = localStorage.getItem(STORAGE_KEY)
    if (!stored) return true
    const parsed = JSON.parse(stored)
    const expiresAt = parsed.accessToken?.expiresAt
    if (!expiresAt) return true
    // Refresh 60s before actual expiry to avoid race conditions
    return new Date(expiresAt).getTime() - Date.now() < 60_000
  } catch { return true }
}

/**
 * Get a valid access token — refreshes automatically if expired.
 * Used by raw fetch callers (AI chat, workflow API, etc.).
 */
async function getValidToken(): Promise<string> {
  if (!isTokenExpired()) {
    try {
      const parsed = JSON.parse(localStorage.getItem(STORAGE_KEY) || '{}')
      return parsed.accessToken?.token || ''
    } catch { return '' }
  }
  const newToken = await refreshAccessToken()
  if (!newToken) {
    handleExpiredToken()
    return ''
  }
  return newToken
}

// ─── Apollo Links ──────────────────────────────────────────

const httpLink = createHttpLink({ uri: `${API_URL}/graphql` })

const authLink = setContext(async (_, { headers }) => {
  const token = await getValidToken()
  return {
    headers: { ...headers, ...(token ? { authorization: `Bearer ${token}` } : {}) }
  }
})

// Intercept UNAUTHENTICATED errors — attempt refresh before giving up
const errorLink = onError(({ graphQLErrors, forward, operation }) => {
  if (graphQLErrors) {
    for (const err of graphQLErrors) {
      if (err.extensions?.code === 'UNAUTHENTICATED' || err.message?.includes('token is expired')) {
        // Try refresh once, then retry the failed operation
        refreshAccessToken().then(newToken => {
          if (newToken) {
            // Retry will happen on next query — Apollo doesn't support inline retry from onError easily
            // The authLink will pick up the new token on the next request
          } else {
            handleExpiredToken()
          }
        })
        break
      }
    }
  }
})

function handleExpiredToken() {
  localStorage.removeItem(STORAGE_KEY)
  // Redirect to login if not already there
  if (!window.location.pathname.startsWith('/login')) {
    window.location.href = '/login'
  }
}

export const client = new ApolloClient({
  link: ApolloLink.from([errorLink, authLink, httpLink]),
  cache: new InMemoryCache(),
  defaultOptions: { watchQuery: { fetchPolicy: 'network-only' } },
})

export const metaClient = new ApolloClient({
  link: ApolloLink.from([errorLink, authLink, createHttpLink({ uri: `${API_URL}/metadata` })]),
  cache: new InMemoryCache(),
})

// Export for use by raw fetch helpers (workflow/api.ts, etc.)
export { STORAGE_KEY, handleExpiredToken, getValidToken }
