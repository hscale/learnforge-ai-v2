/**
 * Hook to fetch workspace objects and fields from the metadata API.
 * Used by BPMS workflow editors for object/field picker dropdowns.
 */

import { useState, useEffect, useCallback } from 'react'
import { metaClient } from '../graphql/client'
import { gql } from '@apollo/client'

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

const OBJECTS_QUERY = gql`
  query { objects { edges { node {
    id nameSingular namePlural labelSingular labelPlural icon
    fields { edges { node { id name label type options } } }
  } } } }
`

export function useWorkspaceObjects() {
  const [objects, setObjects] = useState<WorkspaceObject[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    metaClient
      .query({ query: OBJECTS_QUERY, fetchPolicy: 'cache-first' })
      .then(({ data }) => {
        const objs: WorkspaceObject[] = (data?.objects?.edges || []).map(
          (e: { node: Record<string, unknown> }) => {
            const n = e.node as Record<string, unknown>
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
        setObjects(objs)
      })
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
