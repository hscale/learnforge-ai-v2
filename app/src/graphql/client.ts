import { ApolloClient, InMemoryCache, createHttpLink, ApolloLink } from '@apollo/client'
import { setContext } from '@apollo/client/link/context'
import { onError } from '@apollo/client/link/error'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

const STORAGE_KEY = 'bpms_tokens'

const httpLink = createHttpLink({ uri: `${API_URL}/graphql` })

const authLink = setContext((_, { headers }) => {
  const tokens = localStorage.getItem(STORAGE_KEY)
  let token = ''
  if (tokens) {
    try {
      const parsed = JSON.parse(tokens)
      // Check if token is expired before sending
      const expiresAt = parsed.accessToken?.expiresAt
      if (expiresAt && new Date(expiresAt) < new Date()) {
        handleExpiredToken()
        return { headers }
      }
      token = parsed.accessToken?.token || ''
    } catch { /* ignore */ }
  }
  return {
    headers: { ...headers, ...(token ? { authorization: `Bearer ${token}` } : {}) }
  }
})

// Intercept UNAUTHENTICATED errors from any Apollo query/mutation
const errorLink = onError(({ graphQLErrors }) => {
  if (graphQLErrors) {
    for (const err of graphQLErrors) {
      if (err.extensions?.code === 'UNAUTHENTICATED' || err.message?.includes('token is expired')) {
        handleExpiredToken()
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
export { STORAGE_KEY, handleExpiredToken }
