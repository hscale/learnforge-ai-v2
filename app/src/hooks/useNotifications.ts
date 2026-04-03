import { useState, useEffect, useCallback } from 'react'
import { gql } from '@apollo/client'
import { client } from '../graphql/client'
import { useEventStream } from './useEventStream'

const NOTIFICATIONS_QUERY = gql`
  query($limit: Int) {
    myNotifications(limit: $limit) {
      id type title body link isRead createdAt
    }
  }
`

const COUNT_QUERY = gql`
  query {
    notificationCount { unread }
  }
`

const MARK_READ_MUTATION = gql`
  mutation($id: String!) {
    markNotificationRead(id: $id) { id isRead }
  }
`

const MARK_ALL_READ_MUTATION = gql`
  mutation {
    markAllNotificationsRead { success }
  }
`

export interface NotificationItem {
  id: string
  type: string
  title: string
  body: string
  link: string
  isRead: boolean
  createdAt: string
}

export function useNotifications() {
  const [unread, setUnread] = useState(0)
  const [notifications, setNotifications] = useState<NotificationItem[]>([])
  const [loading, setLoading] = useState(true)
  const { subscribe } = useEventStream()

  const fetchCount = useCallback(async () => {
    try {
      const { data } = await client.query({
        query: COUNT_QUERY,
        fetchPolicy: 'network-only',
      })
      setUnread(data?.notificationCount?.unread || 0)
    } catch {
      // ignore
    }
  }, [])

  const fetchNotifications = useCallback(async () => {
    try {
      const { data } = await client.query({
        query: NOTIFICATIONS_QUERY,
        variables: { limit: 10 },
        fetchPolicy: 'network-only',
      })
      setNotifications(data?.myNotifications || [])
      setLoading(false)
    } catch {
      setLoading(false)
    }
  }, [])

  const refetch = useCallback(() => {
    fetchCount()
    fetchNotifications()
  }, [fetchCount, fetchNotifications])

  const markRead = useCallback(async (id: string) => {
    try {
      await client.mutate({
        mutation: MARK_READ_MUTATION,
        variables: { id },
      })
      setNotifications(prev => prev.map(n => n.id === id ? { ...n, isRead: true } : n))
      setUnread(prev => Math.max(0, prev - 1))
    } catch {
      // ignore
    }
  }, [])

  const markAllRead = useCallback(async () => {
    try {
      await client.mutate({ mutation: MARK_ALL_READ_MUTATION })
      setNotifications(prev => prev.map(n => ({ ...n, isRead: true })))
      setUnread(0)
    } catch {
      // ignore
    }
  }, [])

  useEffect(() => {
    fetchCount()
    fetchNotifications()

    // Subscribe to SSE events for real-time updates
    const unsub1 = subscribe('task.created', refetch)
    const unsub2 = subscribe('approval.pending', refetch)
    const unsub3 = subscribe('workflow.completed', refetch)
    const unsub4 = subscribe('workflow.failed', refetch)
    return () => { unsub1(); unsub2(); unsub3(); unsub4() }
  }, [fetchCount, fetchNotifications, refetch, subscribe])

  return { unread, notifications, loading, markRead, markAllRead, refetch }
}
