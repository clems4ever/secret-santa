import { createContext, useContext } from 'react'
import type { Api } from './client'
import type { User } from './types'

export const ApiContext = createContext<Api | null>(null)

export function useApi(): Api {
  const api = useContext(ApiContext)
  if (!api) throw new Error('ApiContext missing')
  return api
}

export interface Session {
  user: User
  signOut: () => void
}

export const SessionContext = createContext<Session | null>(null)

export function useSession(): Session {
  const s = useContext(SessionContext)
  if (!s) throw new Error('SessionContext missing')
  return s
}
