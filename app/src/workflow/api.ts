/**
 * Simple API helper for workflow operations via /metadata endpoint.
 * Uses raw fetch instead of Apollo to avoid __typename cache issues
 * with our custom GraphQL handler.
 */

import { STORAGE_KEY, handleExpiredToken } from '../graphql/client'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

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

async function metadataQuery(query: string, variables?: Record<string, unknown>): Promise<Record<string, unknown>> {
  const token = getAuthToken()
  if (!token) throw new Error('Not authenticated')

  const res = await fetch(`${API_URL}/metadata`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
    },
    body: JSON.stringify({ query, variables }),
  })
  if (!res.ok) throw new Error(`API error: ${res.status}`)
  const json = await res.json()
  if (json.errors?.length) {
    const err = json.errors[0]
    if (err.extensions?.code === 'UNAUTHENTICATED' || err.message?.includes('token is expired')) {
      handleExpiredToken()
    }
    throw new Error(err.message)
  }
  return json.data || {}
}

// ─── Workflow CRUD ──────────────────────────────────────────

export interface WorkflowData {
  id: string
  name: string
  description?: string
  status: string
  triggerType?: string
  triggerConfig?: unknown
  definition?: unknown
  version: number
  moduleName?: string
  createdAt?: string
  updatedAt?: string
}

export async function listWorkflows(): Promise<WorkflowData[]> {
  const data = await metadataQuery(`{ workflows { id name status triggerType version moduleName updatedAt } }`)
  return (data.workflows as WorkflowData[]) || []
}

export async function getWorkflow(id: string): Promise<WorkflowData | null> {
  const data = await metadataQuery(
    `query($id: String!) { workflow(id: $id) { id name description status triggerType triggerConfig definition version createdAt updatedAt } }`,
    { id }
  )
  return (data.workflow as WorkflowData) || null
}

export async function createWorkflow(input: { name: string; description?: string; definition?: unknown }): Promise<WorkflowData> {
  const data = await metadataQuery(
    `mutation($input: CreateWorkflowInput!) { createWorkflow(input: $input) { id name status } }`,
    { input }
  )
  return data.createWorkflow as WorkflowData
}

export async function updateWorkflow(id: string, input: Record<string, unknown>): Promise<WorkflowData> {
  const data = await metadataQuery(
    `mutation($id: String!, $input: UpdateWorkflowInput!) { updateWorkflow(id: $id, input: $input) { id name status updatedAt } }`,
    { id, input }
  )
  return data.updateWorkflow as WorkflowData
}

export async function deleteWorkflow(id: string): Promise<void> {
  await metadataQuery(
    `mutation($id: String!) { deleteWorkflow(id: $id) { id } }`,
    { id }
  )
}
