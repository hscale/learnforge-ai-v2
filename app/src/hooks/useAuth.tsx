import { createContext, useContext, useState, useCallback, useEffect, type ReactNode } from 'react'
import { gql } from '@apollo/client'
import { client } from '../graphql/client'

const STORAGE_KEY = 'bpms_tokens'

interface Tokens {
  accessToken: { token: string; expiresAt?: string }
  refreshToken: { token: string }
}

interface AuthUser {
  id: string
  email: string
  firstName: string
  lastName: string
  role: string
}

interface AuthCtx {
  isAuthenticated: boolean
  isPlatformAdmin: boolean
  user: AuthUser | null
  tokens: Tokens | null
  login: (email: string, password: string) => Promise<void>
  signup: (email: string, password: string, wsName: string, firstName: string, lastName: string) => Promise<void>
  googleLogin: (idToken: string) => Promise<void>
  logout: () => void
}

const AuthContext = createContext<AuthCtx | null>(null)

const GET_LOGIN_TOKEN = gql`
  mutation($email: String!, $password: String!) {
    getLoginTokenFromCredentials(email: $email, password: $password) {
      loginToken { token }
    }
  }
`

const GET_ACCESS_TOKENS = gql`
  mutation($loginToken: String!) {
    getAccessTokensFromLoginToken(loginToken: $loginToken) {
      tokens { accessToken { token expiresAt } refreshToken { token } }
    }
  }
`

const GOOGLE_LOGIN = gql`
  mutation($idToken: String!) {
    googleLogin(idToken: $idToken) {
      loginToken { token }
    }
  }
`

const SIGN_UP = gql`
  mutation($input: SignUpInput!) {
    signUp(input: $input) {
      loginToken { token }
      workspace { id displayName }
    }
  }
`

const CURRENT_USER = gql`
  query { currentUser { id email firstName lastName role } }
`

function loadTokens(): Tokens | null {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}

function saveTokens(tokens: Tokens) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(tokens))
}

function clearTokens() {
  localStorage.removeItem(STORAGE_KEY)
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [tokens, setTokens] = useState<Tokens | null>(loadTokens)
  const [user, setUser] = useState<AuthUser | null>(null)

  const isAuthenticated = !!tokens?.accessToken?.token

  // Decode isPlatformAdmin from JWT payload
  const isPlatformAdmin = (() => {
    try {
      if (!tokens?.accessToken?.token) return false
      const payload = JSON.parse(atob(tokens.accessToken.token.split('.')[1]))
      return !!payload.isPlatformAdmin
    } catch {
      return false
    }
  })()

  // Fetch current user when tokens are available
  useEffect(() => {
    if (!isAuthenticated) {
      setUser(null)
      return
    }
    client.query({ query: CURRENT_USER, fetchPolicy: 'network-only' })
      .then(({ data }) => setUser(data.currentUser))
      .catch(() => setUser(null))
  }, [isAuthenticated])

  const exchangeLoginToken = useCallback(async (loginToken: string): Promise<Tokens> => {
    const { data } = await client.mutate({
      mutation: GET_ACCESS_TOKENS,
      variables: { loginToken },
    })
    return data.getAccessTokensFromLoginToken.tokens
  }, [])

  const login = useCallback(async (email: string, password: string) => {
    const { data } = await client.mutate({
      mutation: GET_LOGIN_TOKEN,
      variables: { email, password },
    })
    const loginToken = data.getLoginTokenFromCredentials.loginToken.token
    const t = await exchangeLoginToken(loginToken)
    saveTokens(t)
    setTokens(t)
  }, [exchangeLoginToken])

  const googleLogin = useCallback(async (idToken: string) => {
    const { data } = await client.mutate({
      mutation: GOOGLE_LOGIN,
      variables: { idToken },
    })
    const loginToken = data.googleLogin.loginToken.token
    const t = await exchangeLoginToken(loginToken)
    saveTokens(t)
    setTokens(t)
  }, [exchangeLoginToken])

  const signup = useCallback(async (
    email: string, password: string, wsName: string, firstName: string, lastName: string,
  ) => {
    const { data } = await client.mutate({
      mutation: SIGN_UP,
      variables: {
        input: { email, password, workspaceDisplayName: wsName, firstName, lastName },
      },
    })
    const loginToken = data.signUp.loginToken.token
    const t = await exchangeLoginToken(loginToken)
    saveTokens(t)
    setTokens(t)
  }, [exchangeLoginToken])

  const logout = useCallback(() => {
    clearTokens()
    setTokens(null)
    setUser(null)
    client.clearStore()
  }, [])

  return (
    <AuthContext.Provider value={{ isAuthenticated, isPlatformAdmin, user, tokens, login, signup, googleLogin, logout }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth(): AuthCtx {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
