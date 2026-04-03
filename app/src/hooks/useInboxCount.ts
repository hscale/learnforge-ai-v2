import { useState, useEffect, useCallback } from 'react'
import { gql } from '@apollo/client'
import { client } from '../graphql/client'
import { useEventStream } from './useEventStream'

const COUNT_QUERY = gql`
  query {
    myTasksCount
  }
`

interface InboxCount {
  total: number
  approvals: number
  tasks: number
  overdue: number
  loading: boolean
}

export function useInboxCount(): InboxCount {
  const [counts, setCounts] = useState<InboxCount>({
    total: 0, approvals: 0, tasks: 0, overdue: 0, loading: true
  })
  const { subscribe } = useEventStream()

  const fetchCounts = useCallback(async () => {
    try {
      const { data } = await client.query({
        query: COUNT_QUERY,
        fetchPolicy: 'network-only',
      })
      const c = data?.myTasksCount
      if (c) {
        setCounts({
          total: c.total || 0,
          approvals: c.approvals || 0,
          tasks: c.tasks || 0,
          overdue: c.overdue || 0,
          loading: false,
        })
      }
    } catch {
      setCounts(prev => ({ ...prev, loading: false }))
    }
  }, [])

  useEffect(() => {
    fetchCounts()
    // Subscribe to task events for real-time updates
    const unsub1 = subscribe('task.created', fetchCounts)
    const unsub2 = subscribe('task.completed', fetchCounts)
    const unsub3 = subscribe('approval.decided', fetchCounts)
    return () => { unsub1(); unsub2(); unsub3() }
  }, [fetchCounts, subscribe])

  return counts
}
