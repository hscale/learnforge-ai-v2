/**
 * BPMS Workflow Property Editors
 *
 * Metadata-aware editors for BPMS trigger, action, and human node types.
 * Registered with DuraDX builder via registerEditors().
 */

import React from 'react'
import { registerEditors } from '@duradx/workflow-builder-react'
import { useWorkspaceObjects } from './useWorkspaceObjects'

// ─── Shared Styles ─────────────────────────────────────────

const inputStyle: React.CSSProperties = {
  width: '100%', padding: '7px 10px', borderRadius: 8,
  border: '1px solid var(--border, #e2e8f0)', background: 'var(--bg-input, #fff)',
  color: 'var(--text, #1a202c)', fontSize: 13, outline: 'none', fontFamily: 'inherit',
}

const labelStyle: React.CSSProperties = {
  display: 'block', fontSize: 12, fontWeight: 500,
  color: 'var(--text-light, #718096)', marginBottom: 4,
}

const fieldStyle: React.CSSProperties = { marginBottom: 12 }

const helpStyle: React.CSSProperties = {
  fontSize: 11, color: 'var(--text-light, #a0aec0)', marginTop: 2,
}

// ─── Shared Object Picker ──────────────────────────────────

function ObjectPicker({ value, onChange, label = 'Object' }: {
  value: string; onChange: (v: string) => void; label?: string
}) {
  const { objects, loading } = useWorkspaceObjects()
  return (
    <div style={fieldStyle}>
      <label style={labelStyle}>{label}</label>
      <select style={inputStyle} value={value} onChange={e => onChange(e.target.value)}>
        <option value="">{loading ? 'Loading...' : 'Select object...'}</option>
        {objects.map(o => (
          <option key={o.nameSingular} value={o.nameSingular}>{o.labelSingular}</option>
        ))}
      </select>
    </div>
  )
}

function FieldPicker({ objectName, value, onChange, label = 'Field', filterTypes }: {
  objectName: string; value: string; onChange: (v: string) => void
  label?: string; filterTypes?: string[]
}) {
  const { getFieldsForObject } = useWorkspaceObjects()
  let fields = getFieldsForObject(objectName)
  if (filterTypes) fields = fields.filter(f => filterTypes.includes(f.type))
  return (
    <div style={fieldStyle}>
      <label style={labelStyle}>{label}</label>
      <select style={inputStyle} value={value} onChange={e => onChange(e.target.value)}>
        <option value="">{objectName ? 'Select field...' : 'Select object first'}</option>
        {fields.map(f => (
          <option key={f.name} value={f.name}>{f.label} ({f.type})</option>
        ))}
      </select>
    </div>
  )
}

// ─── Trigger Editors ───────────────────────────────────────

function RecordTriggerEditor({ config, onChange }: EditorProps) {
  return (
    <div>
      <ObjectPicker value={config.objectName || ''} onChange={v => onChange({ ...config, objectName: v })} />
      <p style={helpStyle}>Workflow will trigger when a record of this type is created/updated/deleted.</p>
    </div>
  )
}

function FieldChangedEditor({ config, onChange }: EditorProps) {
  return (
    <div>
      <ObjectPicker value={config.objectName || ''} onChange={v => onChange({ ...config, objectName: v })} />
      <FieldPicker
        objectName={config.objectName || ''}
        value={config.fieldName || ''}
        onChange={v => onChange({ ...config, fieldName: v })}
      />
      <div style={fieldStyle}>
        <label style={labelStyle}>From Value (optional)</label>
        <input style={inputStyle} value={config.fromValue || ''} onChange={e => onChange({ ...config, fromValue: e.target.value })} placeholder="Any value" />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>To Value (optional)</label>
        <input style={inputStyle} value={config.toValue || ''} onChange={e => onChange({ ...config, toValue: e.target.value })} placeholder="Any value" />
      </div>
    </div>
  )
}

function StageChangedEditor({ config, onChange }: EditorProps) {
  const { getSelectOptions } = useWorkspaceObjects()
  const stages = config.objectName && config.stageField
    ? getSelectOptions(config.objectName, config.stageField) : []
  return (
    <div>
      <ObjectPicker value={config.objectName || ''} onChange={v => onChange({ ...config, objectName: v })} />
      <FieldPicker
        objectName={config.objectName || ''}
        value={config.stageField || ''}
        onChange={v => onChange({ ...config, stageField: v })}
        label="Stage Field"
        filterTypes={['SELECT']}
      />
      {stages.length > 0 && (
        <>
          <div style={fieldStyle}>
            <label style={labelStyle}>From Stage (optional)</label>
            <select style={inputStyle} value={config.fromStage || ''} onChange={e => onChange({ ...config, fromStage: e.target.value })}>
              <option value="">Any stage</option>
              {stages.map(s => <option key={s} value={s}>{s}</option>)}
            </select>
          </div>
          <div style={fieldStyle}>
            <label style={labelStyle}>To Stage (optional)</label>
            <select style={inputStyle} value={config.toStage || ''} onChange={e => onChange({ ...config, toStage: e.target.value })}>
              <option value="">Any stage</option>
              {stages.map(s => <option key={s} value={s}>{s}</option>)}
            </select>
          </div>
        </>
      )}
    </div>
  )
}

function ScheduleEditor({ config, onChange }: EditorProps) {
  const SCHEDULES = [
    { value: 'every_hour', label: 'Every Hour' },
    { value: 'every_day', label: 'Every Day (9am)' },
    { value: 'every_week', label: 'Every Monday (9am)' },
    { value: 'every_month', label: 'First of Month (9am)' },
    { value: 'custom', label: 'Custom Cron' },
  ]
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Schedule</label>
        <select style={inputStyle} value={config.schedule || 'every_day'} onChange={e => onChange({ ...config, schedule: e.target.value })}>
          {SCHEDULES.map(s => <option key={s.value} value={s.value}>{s.label}</option>)}
        </select>
      </div>
      {config.schedule === 'custom' && (
        <div style={fieldStyle}>
          <label style={labelStyle}>Cron Expression</label>
          <input style={inputStyle} value={config.cronExpression || ''} onChange={e => onChange({ ...config, cronExpression: e.target.value })} placeholder="0 9 * * MON" />
          <p style={helpStyle}>Standard cron format: minute hour day month weekday</p>
        </div>
      )}
    </div>
  )
}

// ─── Action Editors ────────────────────────────────────────

function CreateRecordEditor({ config, onChange }: EditorProps) {
  const { getFieldsForObject } = useWorkspaceObjects()
  const fields = getFieldsForObject(config.objectName || '')
  const fieldValues = (config.fields || {}) as Record<string, string>
  return (
    <div>
      <ObjectPicker value={config.objectName || ''} onChange={v => onChange({ ...config, objectName: v, fields: {} })} />
      {fields.filter(f => f.name !== 'id' && !f.name.endsWith('Id')).map(f => (
        <div key={f.name} style={fieldStyle}>
          <label style={labelStyle}>{f.label}</label>
          <input
            style={inputStyle}
            value={fieldValues[f.name] || ''}
            onChange={e => onChange({ ...config, fields: { ...fieldValues, [f.name]: e.target.value } })}
            placeholder={`{{record.${f.name}}} or static value`}
          />
        </div>
      ))}
      {config.objectName && fields.length === 0 && <p style={helpStyle}>No fields found for this object.</p>}
      <p style={helpStyle}>Use {'{{record.fieldName}}'} to reference trigger record values.</p>
    </div>
  )
}

function UpdateRecordEditor({ config, onChange }: EditorProps) {
  const TARGETS = [
    { value: 'trigger_record', label: 'Trigger Record' },
    { value: 'related_record', label: 'Related Record' },
    { value: 'specific_record', label: 'Specific Record' },
  ]
  const { getFieldsForObject } = useWorkspaceObjects()
  const fields = getFieldsForObject(config.objectName || '')
  const fieldValues = (config.fields || {}) as Record<string, string>
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Target</label>
        <select style={inputStyle} value={config.target || 'trigger_record'} onChange={e => onChange({ ...config, target: e.target.value })}>
          {TARGETS.map(t => <option key={t.value} value={t.value}>{t.label}</option>)}
        </select>
      </div>
      {config.target !== 'trigger_record' && (
        <ObjectPicker value={config.objectName || ''} onChange={v => onChange({ ...config, objectName: v, fields: {} })} />
      )}
      {(config.objectName || config.target === 'trigger_record') && (
        <div>
          <label style={{ ...labelStyle, marginBottom: 8, marginTop: 8 }}>Fields to Update</label>
          {fields.filter(f => f.name !== 'id').slice(0, 10).map(f => (
            <div key={f.name} style={fieldStyle}>
              <label style={labelStyle}>{f.label}</label>
              <input
                style={inputStyle}
                value={fieldValues[f.name] || ''}
                onChange={e => {
                  const updated = { ...fieldValues }
                  if (e.target.value) updated[f.name] = e.target.value
                  else delete updated[f.name]
                  onChange({ ...config, fields: updated })
                }}
                placeholder={`Leave empty to skip`}
              />
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

function SendEmailEditor({ config, onChange }: EditorProps) {
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>To</label>
        <input style={inputStyle} value={config.to || ''} onChange={e => onChange({ ...config, to: e.target.value })} placeholder="{{record.emailsPrimaryEmail}} or user@example.com" />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Subject</label>
        <input style={inputStyle} value={config.subject || ''} onChange={e => onChange({ ...config, subject: e.target.value })} placeholder="Re: {{record.name}}" />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Body</label>
        <textarea
          style={{ ...inputStyle, minHeight: 100, resize: 'vertical' }}
          value={config.body || ''}
          onChange={e => onChange({ ...config, body: e.target.value })}
          placeholder="Hi {{record.nameFirstName}},&#10;&#10;..."
        />
      </div>
      <p style={helpStyle}>Use {'{{record.fieldName}}'} for dynamic values from the trigger record.</p>
    </div>
  )
}

function CreateTaskEditor({ config, onChange }: EditorProps) {
  const ASSIGN_TO = [
    { value: 'record_owner', label: 'Record Owner' },
    { value: 'creator', label: 'Record Creator' },
    { value: 'specific_user', label: 'Specific User' },
  ]
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Task Title</label>
        <input style={inputStyle} value={config.title || ''} onChange={e => onChange({ ...config, title: e.target.value })} placeholder="Follow up with {{record.name}}" />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Assign To</label>
        <select style={inputStyle} value={config.assignTo || 'record_owner'} onChange={e => onChange({ ...config, assignTo: e.target.value })}>
          {ASSIGN_TO.map(a => <option key={a.value} value={a.value}>{a.label}</option>)}
        </select>
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Due In (days)</label>
        <input style={inputStyle} type="number" min={0} value={config.dueInDays ?? 3} onChange={e => onChange({ ...config, dueInDays: parseInt(e.target.value) || 0 })} />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Initial Status</label>
        <select style={inputStyle} value={config.status || 'TODO'} onChange={e => onChange({ ...config, status: e.target.value })}>
          <option value="TODO">To Do</option>
          <option value="IN_PROGRESS">In Progress</option>
        </select>
      </div>
    </div>
  )
}

function NotificationEditor({ config, onChange }: EditorProps) {
  const TARGETS = [
    { value: 'record_owner', label: 'Record Owner' },
    { value: 'creator', label: 'Record Creator' },
    { value: 'specific_user', label: 'Specific User' },
    { value: 'role', label: 'Role' },
  ]
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Notify</label>
        <select style={inputStyle} value={config.target || 'record_owner'} onChange={e => onChange({ ...config, target: e.target.value })}>
          {TARGETS.map(t => <option key={t.value} value={t.value}>{t.label}</option>)}
        </select>
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Message</label>
        <textarea
          style={{ ...inputStyle, minHeight: 60, resize: 'vertical' }}
          value={config.message || ''}
          onChange={e => onChange({ ...config, message: e.target.value })}
          placeholder="New {{record.name}} requires attention"
        />
      </div>
    </div>
  )
}

function AddNoteEditor({ config, onChange }: EditorProps) {
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Note Title</label>
        <input style={inputStyle} value={config.title || ''} onChange={e => onChange({ ...config, title: e.target.value })} placeholder="Auto-generated note" />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Note Body</label>
        <textarea
          style={{ ...inputStyle, minHeight: 80, resize: 'vertical' }}
          value={config.body || ''}
          onChange={e => onChange({ ...config, body: e.target.value })}
          placeholder="Workflow triggered at {{timestamp}}. Record: {{record.name}}"
        />
      </div>
    </div>
  )
}

function AssignOwnerEditor({ config, onChange }: EditorProps) {
  const STRATEGIES = [
    { value: 'specific_user', label: 'Specific User' },
    { value: 'round_robin', label: 'Round Robin' },
    { value: 'least_busy', label: 'Least Busy' },
    { value: 'manager', label: 'Manager' },
  ]
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Assignment Strategy</label>
        <select style={inputStyle} value={config.strategy || 'specific_user'} onChange={e => onChange({ ...config, strategy: e.target.value })}>
          {STRATEGIES.map(s => <option key={s.value} value={s.value}>{s.label}</option>)}
        </select>
      </div>
      {config.strategy === 'specific_user' && (
        <div style={fieldStyle}>
          <label style={labelStyle}>User ID</label>
          <input style={inputStyle} value={config.userId || ''} onChange={e => onChange({ ...config, userId: e.target.value })} placeholder="User UUID" />
        </div>
      )}
    </div>
  )
}

// ─── Human Editors ─────────────────────────────────────────

function ApprovalEditor({ config, onChange }: EditorProps) {
  const APPROVERS = [
    { value: 'manager', label: 'Manager' },
    { value: 'specific_user', label: 'Specific User' },
    { value: 'role', label: 'Role' },
  ]
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Approver</label>
        <select style={inputStyle} value={config.approver || 'manager'} onChange={e => onChange({ ...config, approver: e.target.value })}>
          {APPROVERS.map(a => <option key={a.value} value={a.value}>{a.label}</option>)}
        </select>
      </div>
      {config.approver !== 'manager' && (
        <div style={fieldStyle}>
          <label style={labelStyle}>{config.approver === 'role' ? 'Role Name' : 'User ID'}</label>
          <input style={inputStyle} value={config.approverId || ''} onChange={e => onChange({ ...config, approverId: e.target.value })} placeholder={config.approver === 'role' ? 'e.g. sales_manager' : 'User UUID'} />
        </div>
      )}
      <div style={fieldStyle}>
        <label style={labelStyle}>Timeout (hours)</label>
        <input style={inputStyle} type="number" min={1} value={config.timeoutHours ?? 48} onChange={e => onChange({ ...config, timeoutHours: parseInt(e.target.value) || 48 })} />
        <p style={helpStyle}>Workflow continues to reject branch if timeout expires.</p>
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Escalate To (on timeout)</label>
        <input style={inputStyle} value={config.escalateTo || ''} onChange={e => onChange({ ...config, escalateTo: e.target.value })} placeholder="User or role to escalate to" />
      </div>
    </div>
  )
}

function ManualTaskEditor({ config, onChange }: EditorProps) {
  const ASSIGN_TO = [
    { value: 'record_owner', label: 'Record Owner' },
    { value: 'specific_user', label: 'Specific User' },
    { value: 'role', label: 'Role' },
  ]
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Task Title</label>
        <input style={inputStyle} value={config.title || ''} onChange={e => onChange({ ...config, title: e.target.value })} placeholder="Review and confirm..." />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Instructions</label>
        <textarea
          style={{ ...inputStyle, minHeight: 80, resize: 'vertical' }}
          value={config.description || ''}
          onChange={e => onChange({ ...config, description: e.target.value })}
          placeholder="Please review the record and confirm the details are correct."
        />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Assign To</label>
        <select style={inputStyle} value={config.assignTo || 'record_owner'} onChange={e => onChange({ ...config, assignTo: e.target.value })}>
          {ASSIGN_TO.map(a => <option key={a.value} value={a.value}>{a.label}</option>)}
        </select>
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Timeout (hours)</label>
        <input style={inputStyle} type="number" min={1} value={config.timeoutHours ?? 72} onChange={e => onChange({ ...config, timeoutHours: parseInt(e.target.value) || 72 })} />
      </div>
    </div>
  )
}

// ─── Types ─────────────────────────────────────────────────

// eslint-disable-next-line @typescript-eslint/no-explicit-any
interface EditorProps { config: any; onChange: (config: any) => void }

// ─── Registration ──────────────────────────────────────────

let editorsRegistered = false

/**
 * Register all BPMS property editors with the DuraDX builder.
 * Call once before rendering any builder components.
 */
export function registerBpmsEditors(): void {
  if (editorsRegistered) return
  editorsRegistered = true

  registerEditors({
    // Triggers
    recordCreated: RecordTriggerEditor,
    recordUpdated: RecordTriggerEditor,
    recordDeleted: RecordTriggerEditor,
    fieldChanged: FieldChangedEditor,
    stageChanged: StageChangedEditor,
    scheduled: ScheduleEditor,
    manual: () => <p style={helpStyle}>This workflow is started manually. No configuration needed.</p>,

    // Actions
    createRecord: CreateRecordEditor,
    updateRecord: UpdateRecordEditor,
    deleteRecord: RecordTriggerEditor, // same UI: just pick object
    sendEmail: SendEmailEditor,
    sendNotification: NotificationEditor,
    createTask: CreateTaskEditor,
    addNote: AddNoteEditor,
    assignOwner: AssignOwnerEditor,

    // Human
    approval: ApprovalEditor,
    manualTask: ManualTaskEditor,
  })
}
