/**
 * BPMS Workflow Node Types — Registration & Dynamic Loading
 *
 * Registers BPMS-specific categories, built-in node types, and editors
 * with the DuraDX workflow builder via its extension API.
 *
 * Module-contributed types are loaded dynamically from the backend API.
 */

import {
  registerNodeTypes,
  registerNodeCategories,
  type NodeTypeInfo,
} from '@duradx/workflow-builder-react'

// ─── BPMS Node Categories ──────────────────────────────────

const BPMS_CATEGORIES = {
  trigger: { label: 'Triggers', description: 'Events that start a workflow' },
  action: { label: 'Actions', description: 'Operations performed by the workflow' },
  human: { label: 'Human Tasks', description: 'Steps requiring human input or approval' },
}

// ─── Built-in BPMS Node Types ──────────────────────────────

const BUILTIN_TRIGGERS: Record<string, NodeTypeInfo> = {
  recordCreated: {
    type: 'recordCreated',
    label: 'Record Created',
    description: 'Fires when a new record is created',
    icon: 'M12 9v6m3-3H9m12 0a9 9 0 11-18 0 9 9 0 0118 0z',
    category: 'trigger',
    color: 'green',
    colorHex: '#22c55e',
    defaultConfig: () => ({ objectName: '' }) as any,
  },
  recordUpdated: {
    type: 'recordUpdated',
    label: 'Record Updated',
    description: 'Fires when a record is updated',
    icon: 'M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z',
    category: 'trigger',
    color: 'blue',
    colorHex: '#3b82f6',
    defaultConfig: () => ({ objectName: '', fieldName: '' }) as any,
  },
  recordDeleted: {
    type: 'recordDeleted',
    label: 'Record Deleted',
    description: 'Fires when a record is deleted',
    icon: 'M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16',
    category: 'trigger',
    color: 'red',
    colorHex: '#ef4444',
    defaultConfig: () => ({ objectName: '' }) as any,
  },
  fieldChanged: {
    type: 'fieldChanged',
    label: 'Field Changed',
    description: 'Fires when a specific field changes value',
    icon: 'M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z',
    category: 'trigger',
    color: 'indigo',
    colorHex: '#6366f1',
    defaultConfig: () => ({ objectName: '', fieldName: '', fromValue: '', toValue: '' }) as any,
  },
  stageChanged: {
    type: 'stageChanged',
    label: 'Stage Changed',
    description: 'Fires when a pipeline stage changes',
    icon: 'M13 7h8m0 0v8m0-8l-8 8-4-4-6 6',
    category: 'trigger',
    color: 'amber',
    colorHex: '#f59e0b',
    defaultConfig: () => ({ objectName: '', stageField: '', fromStage: '', toStage: '' }) as any,
  },
  scheduled: {
    type: 'scheduled',
    label: 'Scheduled',
    description: 'Fires on a recurring schedule',
    icon: 'M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z',
    category: 'trigger',
    color: 'teal',
    colorHex: '#14b8a6',
    defaultConfig: () => ({ schedule: 'every_day', cronExpression: '' }) as any,
  },
  manual: {
    type: 'manual',
    label: 'Manual Trigger',
    description: 'Started manually by a user or button click',
    icon: 'M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z',
    category: 'trigger',
    color: 'slate',
    colorHex: '#64748b',
    defaultConfig: () => ({}) as any,
  },
  channelMessage: {
    type: 'channelMessage',
    label: 'Channel Message Received',
    description: 'Fires when a message arrives from Telegram, Slack, or another channel',
    icon: 'M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z',
    category: 'trigger',
    color: 'sky',
    colorHex: '#0ea5e9',
    defaultConfig: () => ({ channelType: 'any', filter: '' }) as any,
  },
}

const BUILTIN_ACTIONS: Record<string, NodeTypeInfo> = {
  createRecord: {
    type: 'createRecord',
    label: 'Create Record',
    description: 'Create a new record in any object',
    icon: 'M12 4v16m8-8H4',
    category: 'action',
    color: 'emerald',
    colorHex: '#10b981',
    defaultConfig: () => ({ objectName: '', fields: {} }) as any,
  },
  updateRecord: {
    type: 'updateRecord',
    label: 'Update Record',
    description: 'Update fields on the triggering or related record',
    icon: 'M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15',
    category: 'action',
    color: 'blue',
    colorHex: '#3b82f6',
    defaultConfig: () => ({ target: 'trigger_record', objectName: '', fields: {} }) as any,
  },
  deleteRecord: {
    type: 'deleteRecord',
    label: 'Delete Record',
    description: 'Soft-delete a record',
    icon: 'M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16',
    category: 'action',
    color: 'red',
    colorHex: '#ef4444',
    defaultConfig: () => ({ target: 'trigger_record' }) as any,
  },
  sendEmail: {
    type: 'sendEmail',
    label: 'Send Email',
    description: 'Send an email notification',
    icon: 'M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z',
    category: 'action',
    color: 'cyan',
    colorHex: '#06b6d4',
    defaultConfig: () => ({ to: '', subject: '', body: '' }) as any,
  },
  sendNotification: {
    type: 'sendNotification',
    label: 'Send Notification',
    description: 'Send an in-app notification',
    icon: 'M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9',
    category: 'action',
    color: 'violet',
    colorHex: '#8b5cf6',
    defaultConfig: () => ({ target: 'record_owner', message: '' }) as any,
  },
  createTask: {
    type: 'createTask',
    label: 'Create Task',
    description: 'Create a task linked to the record',
    icon: 'M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-6 9l2 2 4-4',
    category: 'action',
    color: 'purple',
    colorHex: '#a855f7',
    defaultConfig: () => ({ title: '', assignTo: 'record_owner', dueInDays: 3, status: 'TODO' }) as any,
  },
  addNote: {
    type: 'addNote',
    label: 'Add Note',
    description: 'Add a note to the record activity timeline',
    icon: 'M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z',
    category: 'action',
    color: 'orange',
    colorHex: '#f97316',
    defaultConfig: () => ({ title: '', body: '' }) as any,
  },
  assignOwner: {
    type: 'assignOwner',
    label: 'Assign Owner',
    description: 'Change record ownership',
    icon: 'M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z',
    category: 'action',
    color: 'pink',
    colorHex: '#ec4899',
    defaultConfig: () => ({ strategy: 'specific_user', userId: '' }) as any,
  },
  sendChannel: {
    type: 'sendChannel',
    label: 'Send Channel Message',
    description: 'Send a message via Telegram, Slack, Email, or other configured channels',
    icon: 'M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z',
    category: 'action',
    color: 'sky',
    colorHex: '#0ea5e9',
    defaultConfig: () => ({ channelType: '', recipient: '', message: '', subject: '' }) as any,
  },
}

const BUILTIN_HUMAN: Record<string, NodeTypeInfo> = {
  approval: {
    type: 'approval',
    label: 'Approval',
    description: 'Pause workflow and wait for approval',
    icon: 'M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z',
    category: 'human',
    color: 'amber',
    colorHex: '#f59e0b',
    defaultConfig: () => ({ approver: 'manager', approverId: '', timeoutHours: 48, escalateTo: '' }) as any,
  },
  manualTask: {
    type: 'manualTask',
    label: 'Manual Task',
    description: 'Create a task that must be completed before continuing',
    icon: 'M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2',
    category: 'human',
    color: 'rose',
    colorHex: '#f43f5e',
    defaultConfig: () => ({ title: '', description: '', assignTo: 'record_owner', timeoutHours: 72 }) as any,
  },
}

// ─── Registration ──────────────────────────────────────────

let registered = false

/**
 * Register all built-in BPMS node types with the DuraDX builder.
 * Call once before rendering any builder components. Safe to call multiple times.
 */
export function registerBpmsNodes(): void {
  if (registered) return
  registered = true

  registerNodeCategories(BPMS_CATEGORIES)
  registerNodeTypes({
    ...BUILTIN_TRIGGERS,
    ...BUILTIN_ACTIONS,
    ...BUILTIN_HUMAN,
  })
}

// ─── Dynamic Loading from API ──────────────────────────────

import { handleExpiredToken, getValidToken } from '../graphql/client'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

let dynamicTypesLoaded = false

/**
 * Fetch module-contributed node types from the backend and register them.
 * Uses raw fetch (not Apollo) to avoid __typename cache issues.
 * Safe to call multiple times — only fetches once.
 */
export async function loadAndRegisterNodeTypes(): Promise<void> {
  if (dynamicTypesLoaded) return

  try {
    const token = await getValidToken()
    if (!token) return

    const res = await fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify({
        query: '{ workflowNodeTypes { type category label description icon color colorHex configSchema moduleName } }',
      }),
    })
    if (!res.ok) return

    const json = await res.json()
    if (json.errors?.length) {
      const err = json.errors[0]
      if (err.extensions?.code === 'UNAUTHENTICATED' || err.message?.includes('token is expired')) {
        handleExpiredToken()
      }
      return
    }
    const types = json?.data?.workflowNodeTypes || []

    const newTypes: Record<string, NodeTypeInfo> = {}
    const allBuiltin = { ...BUILTIN_TRIGGERS, ...BUILTIN_ACTIONS, ...BUILTIN_HUMAN }

    for (const nt of types) {
      if (allBuiltin[nt.type]) continue

      if (nt.category && !BPMS_CATEGORIES[nt.category as keyof typeof BPMS_CATEGORIES]) {
        registerNodeCategories({
          [nt.category]: {
            label: nt.category.charAt(0).toUpperCase() + nt.category.slice(1),
            description: `${nt.moduleName || 'Module'} nodes`,
          },
        })
      }

      newTypes[nt.type] = {
        type: nt.type,
        label: nt.label,
        description: nt.description || '',
        icon: nt.icon || 'M13 10V3L4 14h7v7l9-11h-7z',
        category: nt.category,
        color: nt.color || 'slate',
        colorHex: nt.colorHex || '#64748b',
        defaultConfig: () => ({}) as any,
      }
    }

    if (Object.keys(newTypes).length > 0) {
      registerNodeTypes(newTypes)
    }

    dynamicTypesLoaded = true
  } catch (e) {
    console.warn('Failed to load module workflow node types:', e)
  }
}
