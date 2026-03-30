import { ApolloClient, InMemoryCache, createHttpLink, ApolloLink } from '@apollo/client'
import { setContext } from '@apollo/client/link/context'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

const httpLink = createHttpLink({ uri: `${API_URL}/graphql` })

const authLink = setContext((_, { headers }) => {
  const tokens = localStorage.getItem('bpms_tokens')
  let token = ''
  if (tokens) {
    try { token = JSON.parse(tokens).accessToken?.token || '' } catch {}
  }
  return {
    headers: { ...headers, ...(token ? { authorization: `Bearer ${token}` } : {}) }
  }
})

export const client = new ApolloClient({
  link: ApolloLink.from([authLink, httpLink]),
  cache: new InMemoryCache(),
  defaultOptions: { watchQuery: { fetchPolicy: 'network-only' } },
})

export const metaClient = new ApolloClient({
  link: ApolloLink.from([authLink, createHttpLink({ uri: `${API_URL}/metadata` })]),
  cache: new InMemoryCache(),
})
