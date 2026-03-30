/**
 * Hook to fetch workspace objects and fields from the metadata API.
 * Uses raw fetch (not Apollo) because our custom GraphQL handler
 * doesn't return __typename fields, which causes Apollo cache errors.
 */

import { useState, useEffect, useCallback } from 'react'
import { STORAGE_KEY, handleExpiredToken } from '../graphql/client'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

export interface ObjectField {
  id: string
  name: string
  label: string
  type: string
  options?: Record<string, unknown>
}

export interface WorkspaceObject {
  id: string
  nameSingular: string
  namePlural: string
  labelSingular: string
  labelPlural: string
  icon?: string
  fields: ObjectField[]
}

const OBJECTS_QUERY = `{ objects { edges { node {
  id nameSingular namePlural labelSingular labelPlural icon
  fields { edges { node { id name label type options } } }
} } } }`

// Module-level cache so we don't re-fetch on every editor mount
let cachedObjects: WorkspaceObject[] | null = null

function getAuthToken(): string {
  try {
    const tokens = localStorage.getItem(STORAGE_KEY)
    if (tokens) {
      const parsed = JSON.parse(tokens)
      const expiresAt = parsed.accessToken?.expiresAt
      if (expiresAt && new Date(expiresAt) < new Date()) {
        handleExpiredToken()
        return ''
      }
      return parsed.accessToken?.token || ''
    }
  } catch { /* ignore */ }
  return ''
}

async function fetchObjects(): Promise<WorkspaceObject[]> {
  if (cachedObjects) return cachedObjects

  const token = getAuthToken()
  if (!token) return []

  const res = await fetch(`${API_URL}/metadata`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify({ query: OBJECTS_QUERY }),
  })

  if (!res.ok) return []

  const json = await res.json()
  const edges = json?.data?.objects?.edges || []

  const objs: WorkspaceObject[] = edges.map(
    (e: { node: Record<string, unknown> }) => {
      const n = e.node
      const fieldEdges = (n.fields as Record<string, unknown>)?.edges as
        | Array<{ node: Record<string, unknown> }>
        | undefined
      return {
        id: n.id,
        nameSingular: n.nameSingular,
        namePlural: n.namePlural,
        labelSingular: n.labelSingular,
        labelPlural: n.labelPlural,
        icon: n.icon,
        fields: (fieldEdges || []).map((fe) => ({
          id: fe.node.id,
          name: fe.node.name,
          label: fe.node.label,
          type: fe.node.type,
          options: fe.node.options as Record<string, unknown> | undefined,
        })),
      } as WorkspaceObject
    }
  )

  cachedObjects = objs
  return objs
}

export function useWorkspaceObjects() {
  const [objects, setObjects] = useState<WorkspaceObject[]>(cachedObjects || [])
  const [loading, setLoading] = useState(!cachedObjects)

  useEffect(() => {
    if (cachedObjects) {
      setObjects(cachedObjects)
      setLoading(false)
      return
    }
    fetchObjects()
      .then((objs) => setObjects(objs))
      .catch((err) => console.warn('Failed to load workspace objects:', err))
      .finally(() => setLoading(false))
  }, [])

  const getFieldsForObject = useCallback(
    (objectName: string): ObjectField[] => {
      const obj = objects.find((o) => o.nameSingular === objectName)
      return obj?.fields || []
    },
    [objects]
  )

  const getSelectOptions = useCallback(
    (objectName: string, fieldName: string): string[] => {
      const fields = getFieldsForObject(objectName)
      const field = fields.find((f) => f.name === fieldName)
      const opts = field?.options as Record<string, unknown> | undefined
      return (opts?.values as string[]) || []
    },
    [getFieldsForObject]
  )

  return { objects, loading, getFieldsForObject, getSelectOptions }
}
