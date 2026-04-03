import { gql } from '@apollo/client'

// ─── Workflow Status ────────────────────────────────────────

export const WORKFLOW_STATUSES = ['draft', 'active', 'paused', 'archived'] as const
export type WorkflowStatus = (typeof WORKFLOW_STATUSES)[number]

export const STATUS_COLORS: Record<string, { bg: string; text: string }> = {
  draft: { bg: 'var(--neutral-bg, #f1f5f9)', text: 'var(--neutral-text, #64748b)' },
  active: { bg: 'var(--success-bg, #dcfce7)', text: 'var(--success-text, #16a34a)' },
  paused: { bg: 'var(--warning-bg, #fef3c7)', text: 'var(--warning-text, #d97706)' },
  archived: { bg: 'var(--error-bg, #fef2f2)', text: 'var(--error-text, #dc2626)' },
}

// ─── Shared GraphQL Operations ──────────────────────────────

export const LIST_WORKFLOWS = gql`
  query { workflows {
    id name status triggerType version moduleName updatedAt
  } }
`

export const GET_WORKFLOW = gql`
  query($id: String!) { workflow(id: $id) {
    id name description status triggerType triggerConfig definition version createdAt updatedAt
  } }
`

export const CREATE_WORKFLOW = gql`
  mutation($input: CreateWorkflowInput!) { createWorkflow(input: $input) {
    id name status
  } }
`

export const UPDATE_WORKFLOW = gql`
  mutation($id: String!, $input: UpdateWorkflowInput!) { updateWorkflow(id: $id, input: $input) {
    id name status updatedAt
  } }
`

export const DELETE_WORKFLOW = gql`
  mutation($id: String!) { deleteWorkflow(id: $id) { id } }
`
