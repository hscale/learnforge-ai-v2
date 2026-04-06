/**
 * BPMS Workflow Property Editors
 *
 * Metadata-aware editors for BPMS trigger, action, and human node types.
 * Registered with DuraDX builder via registerEditors().
 */

import React from 'react'
import { registerEditors } from '@duradx/workflow-builder-react'
import { useWorkspaceObjects } from './useWorkspaceObjects'
import { useLocale } from '../hooks/useLocale'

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

function ObjectPicker({ value, onChange, label }: {
  value: string; onChange: (v: string) => void; label?: string
}) {
  const { objects, loading } = useWorkspaceObjects()
  const { t } = useLocale()
  return (
    <div style={fieldStyle}>
      <label style={labelStyle}>{label || t('object')}</label>
      <select style={inputStyle} value={value} onChange={e => onChange(e.target.value)}>
        <option value="">{loading ? t('loading') : t('select_object')}</option>
        {objects.map(o => (
          <option key={o.nameSingular} value={o.nameSingular}>{o.labelSingular}</option>
        ))}
      </select>
    </div>
  )
}

function FieldPicker({ objectName, value, onChange, label, filterTypes }: {
  objectName: string; value: string; onChange: (v: string) => void
  label?: string; filterTypes?: string[]
}) {
  const { getFieldsForObject } = useWorkspaceObjects()
  const { t } = useLocale()
  let fields = getFieldsForObject(objectName)
  if (filterTypes) fields = fields.filter(f => filterTypes.includes(f.type))
  return (
    <div style={fieldStyle}>
      <label style={labelStyle}>{label || t('field')}</label>
      <select style={inputStyle} value={value} onChange={e => onChange(e.target.value)}>
        <option value="">{objectName ? t('select_field') : t('select_object_first')}</option>
        {fields.map(f => (
          <option key={f.name} value={f.name}>{f.label} ({f.type})</option>
        ))}
      </select>
    </div>
  )
}

// ─── Trigger Editors ───────────────────────────────────────

function RecordTriggerEditor({ config, onChange }: EditorProps) {
  const { t } = useLocale()
  return (
    <div>
      <ObjectPicker value={config.objectName || ''} onChange={v => onChange({ ...config, objectName: v })} />
      <p style={helpStyle}>{t('trigger_record_help')}</p>
    </div>
  )
}

function FieldChangedEditor({ config, onChange }: EditorProps) {
  const { t } = useLocale()
  return (
    <div>
      <ObjectPicker value={config.objectName || ''} onChange={v => onChange({ ...config, objectName: v })} />
      <FieldPicker
        objectName={config.objectName || ''}
        value={config.fieldName || ''}
        onChange={v => onChange({ ...config, fieldName: v })}
      />
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('from_value')}</label>
        <input style={inputStyle} value={config.fromValue || ''} onChange={e => onChange({ ...config, fromValue: e.target.value })} placeholder={t('any_value')} />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('to_value')}</label>
        <input style={inputStyle} value={config.toValue || ''} onChange={e => onChange({ ...config, toValue: e.target.value })} placeholder={t('any_value')} />
      </div>
    </div>
  )
}

function StageChangedEditor({ config, onChange }: EditorProps) {
  const { getSelectOptions } = useWorkspaceObjects()
  const { t } = useLocale()
  const stages = config.objectName && config.stageField
    ? getSelectOptions(config.objectName, config.stageField) : []
  return (
    <div>
      <ObjectPicker value={config.objectName || ''} onChange={v => onChange({ ...config, objectName: v })} />
      <FieldPicker
        objectName={config.objectName || ''}
        value={config.stageField || ''}
        onChange={v => onChange({ ...config, stageField: v })}
        label={t('stage_field')}
        filterTypes={['SELECT']}
      />
      {stages.length > 0 && (
        <>
          <div style={fieldStyle}>
            <label style={labelStyle}>{t('from_stage')}</label>
            <select style={inputStyle} value={config.fromStage || ''} onChange={e => onChange({ ...config, fromStage: e.target.value })}>
              <option value="">{t('any_stage')}</option>
              {stages.map(s => <option key={s} value={s}>{s}</option>)}
            </select>
          </div>
          <div style={fieldStyle}>
            <label style={labelStyle}>{t('to_stage')}</label>
            <select style={inputStyle} value={config.toStage || ''} onChange={e => onChange({ ...config, toStage: e.target.value })}>
              <option value="">{t('any_stage')}</option>
              {stages.map(s => <option key={s} value={s}>{s}</option>)}
            </select>
          </div>
        </>
      )}
    </div>
  )
}

function ScheduleEditor({ config, onChange }: EditorProps) {
  const { t } = useLocale()
  const SCHEDULES = [
    { value: 'every_hour', label: t('schedule_hourly') },
    { value: 'every_day', label: t('schedule_daily') },
    { value: 'every_week', label: t('schedule_weekly') },
    { value: 'every_month', label: t('schedule_monthly') },
    { value: 'custom', label: t('schedule_custom') },
  ]
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('schedule')}</label>
        <select style={inputStyle} value={config.schedule || 'every_day'} onChange={e => onChange({ ...config, schedule: e.target.value })}>
          {SCHEDULES.map(s => <option key={s.value} value={s.value}>{s.label}</option>)}
        </select>
      </div>
      {config.schedule === 'custom' && (
        <div style={fieldStyle}>
          <label style={labelStyle}>{t('cron_expression')}</label>
          <input style={inputStyle} value={config.cronExpression || ''} onChange={e => onChange({ ...config, cronExpression: e.target.value })} placeholder="0 9 * * MON" />
          <p style={helpStyle}>{t('cron_help')}</p>
        </div>
      )}
    </div>
  )
}

// ─── Action Editors ────────────────────────────────────────

function CreateRecordEditor({ config, onChange }: EditorProps) {
  const { getFieldsForObject } = useWorkspaceObjects()
  const { t } = useLocale()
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
      {config.objectName && fields.length === 0 && <p style={helpStyle}>{t('no_fields_found')}</p>}
      <p style={helpStyle}>{t('template_hint')}</p>
    </div>
  )
}

function UpdateRecordEditor({ config, onChange }: EditorProps) {
  const { getFieldsForObject } = useWorkspaceObjects()
  const { t } = useLocale()
  const TARGETS = [
    { value: 'trigger_record', label: t('target_trigger') },
    { value: 'related_record', label: t('target_related') },
    { value: 'specific_record', label: t('target_specific') },
  ]
  const fields = getFieldsForObject(config.objectName || '')
  const fieldValues = (config.fields || {}) as Record<string, string>
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('target_label')}</label>
        <select style={inputStyle} value={config.target || 'trigger_record'} onChange={e => onChange({ ...config, target: e.target.value })}>
          {TARGETS.map(tgt => <option key={tgt.value} value={tgt.value}>{tgt.label}</option>)}
        </select>
      </div>
      {config.target !== 'trigger_record' && (
        <ObjectPicker value={config.objectName || ''} onChange={v => onChange({ ...config, objectName: v, fields: {} })} />
      )}
      {(config.objectName || config.target === 'trigger_record') && (
        <div>
          <label style={{ ...labelStyle, marginBottom: 8, marginTop: 8 }}>{t('fields_to_update')}</label>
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
                placeholder={t('leave_empty_to_skip')}
              />
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

function SendEmailEditor({ config, onChange }: EditorProps) {
  const { t } = useLocale()
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('email_to')}</label>
        <input style={inputStyle} value={config.to || ''} onChange={e => onChange({ ...config, to: e.target.value })} placeholder="{{record.emailsPrimaryEmail}} or user@example.com" />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('email_subject')}</label>
        <input style={inputStyle} value={config.subject || ''} onChange={e => onChange({ ...config, subject: e.target.value })} placeholder="Re: {{record.name}}" />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('email_body')}</label>
        <textarea
          style={{ ...inputStyle, minHeight: 100, resize: 'vertical' }}
          value={config.body || ''}
          onChange={e => onChange({ ...config, body: e.target.value })}
          placeholder="Hi {{record.nameFirstName}},&#10;&#10;..."
        />
      </div>
      <p style={helpStyle}>{t('template_hint')}</p>
    </div>
  )
}

function CreateTaskEditor({ config, onChange }: EditorProps) {
  const { t } = useLocale()
  const ASSIGN_TO = [
    { value: 'record_owner', label: t('record_owner') },
    { value: 'creator', label: t('record_creator') },
    { value: 'specific_user', label: t('specific_user') },
  ]
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('task_title')}</label>
        <input style={inputStyle} value={config.title || ''} onChange={e => onChange({ ...config, title: e.target.value })} placeholder="Follow up with {{record.name}}" />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('assign_to')}</label>
        <select style={inputStyle} value={config.assignTo || 'record_owner'} onChange={e => onChange({ ...config, assignTo: e.target.value })}>
          {ASSIGN_TO.map(a => <option key={a.value} value={a.value}>{a.label}</option>)}
        </select>
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('due_in_days')}</label>
        <input style={inputStyle} type="number" min={0} value={config.dueInDays ?? 3} onChange={e => onChange({ ...config, dueInDays: parseInt(e.target.value) || 0 })} />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('initial_status')}</label>
        <select style={inputStyle} value={config.status || 'TODO'} onChange={e => onChange({ ...config, status: e.target.value })}>
          <option value="TODO">{t('status_todo')}</option>
          <option value="IN_PROGRESS">{t('status_in_progress')}</option>
        </select>
      </div>
    </div>
  )
}

function NotificationEditor({ config, onChange }: EditorProps) {
  const { t } = useLocale()
  const TARGETS = [
    { value: 'record_owner', label: t('record_owner') },
    { value: 'creator', label: t('record_creator') },
    { value: 'specific_user', label: t('specific_user') },
    { value: 'role', label: t('role') },
  ]
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('notify')}</label>
        <select style={inputStyle} value={config.target || 'record_owner'} onChange={e => onChange({ ...config, target: e.target.value })}>
          {TARGETS.map(tgt => <option key={tgt.value} value={tgt.value}>{tgt.label}</option>)}
        </select>
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('message')}</label>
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
  const { t } = useLocale()
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('note_title_label')}</label>
        <input style={inputStyle} value={config.title || ''} onChange={e => onChange({ ...config, title: e.target.value })} placeholder={t('auto_generated_note')} />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('note_body_label')}</label>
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
  const { t } = useLocale()
  const STRATEGIES = [
    { value: 'specific_user', label: t('specific_user') },
    { value: 'round_robin', label: t('assign_round_robin') },
    { value: 'least_busy', label: t('assign_least_busy') },
    { value: 'manager', label: t('assign_manager') },
  ]
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('assignment_strategy')}</label>
        <select style={inputStyle} value={config.strategy || 'specific_user'} onChange={e => onChange({ ...config, strategy: e.target.value })}>
          {STRATEGIES.map(s => <option key={s.value} value={s.value}>{s.label}</option>)}
        </select>
      </div>
      {config.strategy === 'specific_user' && (
        <div style={fieldStyle}>
          <label style={labelStyle}>{t('user_id')}</label>
          <input style={inputStyle} value={config.userId || ''} onChange={e => onChange({ ...config, userId: e.target.value })} placeholder="User UUID" />
        </div>
      )}
    </div>
  )
}

// ─── Human Editors ─────────────────────────────────────────

function ApprovalEditor({ config, onChange }: EditorProps) {
  const { t } = useLocale()
  const APPROVERS = [
    { value: 'manager', label: t('assign_manager') },
    { value: 'specific_user', label: t('specific_user') },
    { value: 'role', label: t('role') },
  ]
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('approver')}</label>
        <select style={inputStyle} value={config.approver || 'manager'} onChange={e => onChange({ ...config, approver: e.target.value })}>
          {APPROVERS.map(a => <option key={a.value} value={a.value}>{a.label}</option>)}
        </select>
      </div>
      {config.approver !== 'manager' && (
        <div style={fieldStyle}>
          <label style={labelStyle}>{config.approver === 'role' ? t('role_name') : t('user_id')}</label>
          <input style={inputStyle} value={config.approverId || ''} onChange={e => onChange({ ...config, approverId: e.target.value })} placeholder={config.approver === 'role' ? 'e.g. sales_manager' : 'User UUID'} />
        </div>
      )}
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('timeout_hours')}</label>
        <input style={inputStyle} type="number" min={1} value={config.timeoutHours ?? 48} onChange={e => onChange({ ...config, timeoutHours: parseInt(e.target.value) || 48 })} />
        <p style={helpStyle}>{t('timeout_reject_help')}</p>
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('escalate_to')}</label>
        <input style={inputStyle} value={config.escalateTo || ''} onChange={e => onChange({ ...config, escalateTo: e.target.value })} placeholder={t('escalate_placeholder')} />
      </div>
    </div>
  )
}

function ManualTaskEditor({ config, onChange }: EditorProps) {
  const { t } = useLocale()
  const ASSIGN_TO = [
    { value: 'record_owner', label: t('record_owner') },
    { value: 'specific_user', label: t('specific_user') },
    { value: 'role', label: t('role') },
  ]
  return (
    <div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('task_title')}</label>
        <input style={inputStyle} value={config.title || ''} onChange={e => onChange({ ...config, title: e.target.value })} placeholder={t('review_and_confirm')} />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('instructions')}</label>
        <textarea
          style={{ ...inputStyle, minHeight: 80, resize: 'vertical' }}
          value={config.description || ''}
          onChange={e => onChange({ ...config, description: e.target.value })}
          placeholder={t('instructions_placeholder')}
        />
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('assign_to')}</label>
        <select style={inputStyle} value={config.assignTo || 'record_owner'} onChange={e => onChange({ ...config, assignTo: e.target.value })}>
          {ASSIGN_TO.map(a => <option key={a.value} value={a.value}>{a.label}</option>)}
        </select>
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('timeout_hours')}</label>
        <input style={inputStyle} type="number" min={1} value={config.timeoutHours ?? 72} onChange={e => onChange({ ...config, timeoutHours: parseInt(e.target.value) || 72 })} />
      </div>
    </div>
  )
}

// ─── Types ─────────────────────────────────────────────────

// eslint-disable-next-line @typescript-eslint/no-explicit-any
interface EditorProps { config: any; onChange: (config: any) => void }

// ─── Channel Editors ──────────────────────────────────────

const CHANNEL_OPTIONS = [
  { value: 'telegram', label: 'Telegram' },
  { value: 'zalo_oa', label: 'Zalo OA' },
  { value: 'zalo_zns', label: 'Zalo ZNS' },
  { value: 'zalo_personal', label: 'Zalo Personal' },
  { value: 'slack', label: 'Slack' },
  { value: 'discord', label: 'Discord' },
  { value: 'whatsapp', label: 'WhatsApp' },
  { value: 'email_channel', label: 'Email' },
  { value: 'lark', label: 'Lark / Feishu' },
  { value: 'dingtalk', label: 'DingTalk' },
  { value: 'wecom', label: 'WeCom' },
  { value: 'mattermost', label: 'Mattermost' },
  { value: 'signal', label: 'Signal' },
  { value: 'webhook', label: 'Webhook' },
]

function SendChannelEditor({ config, onChange }: EditorProps) {
  const { t } = useLocale()
  return (
    <>
      <div style={fieldStyle}>
        <label style={labelStyle}>{t('channels_type')}</label>
        <select style={inputStyle} value={config.channelType || ''} onChange={e => onChange({ ...config, channelType: e.target.value })}>
          <option value="">-- Select channel --</option>
          {CHANNEL_OPTIONS.map(ch => (
            <option key={ch.value} value={ch.value}>{ch.label}</option>
          ))}
        </select>
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Recipient</label>
        <input style={inputStyle} value={config.recipient || ''} placeholder="{{record.email}} or chat ID" onChange={e => onChange({ ...config, recipient: e.target.value })} />
        <div style={helpStyle}>Use {'{{record.fieldName}}'} for dynamic values</div>
      </div>
      {config.channelType === 'email' && (
        <div style={fieldStyle}>
          <label style={labelStyle}>Subject</label>
          <input style={inputStyle} value={config.subject || ''} placeholder="{{record.name}} notification" onChange={e => onChange({ ...config, subject: e.target.value })} />
        </div>
      )}
      <div style={fieldStyle}>
        <label style={labelStyle}>Message</label>
        <textarea style={{ ...inputStyle, minHeight: 80, resize: 'vertical' }} value={config.message || ''} placeholder="Hello! Your record {{record.name}} has been updated." onChange={e => onChange({ ...config, message: e.target.value })} />
        <div style={helpStyle}>Supports {'{{record.fieldName}}'} and {'{{var.key}}'} templates</div>
      </div>
    </>
  )
}

function ChannelMessageTriggerEditor({ config, onChange }: EditorProps) {
  return (
    <>
      <div style={fieldStyle}>
        <label style={labelStyle}>From Channel</label>
        <select style={inputStyle} value={config.channelType || 'any'} onChange={e => onChange({ ...config, channelType: e.target.value })}>
          <option value="any">Any channel</option>
          {CHANNEL_OPTIONS.map(ch => (
            <option key={ch.value} value={ch.value}>{ch.label}</option>
          ))}
        </select>
      </div>
      <div style={fieldStyle}>
        <label style={labelStyle}>Message contains (optional)</label>
        <input style={inputStyle} value={config.filter || ''} placeholder="e.g. help, order, urgent" onChange={e => onChange({ ...config, filter: e.target.value })} />
        <div style={helpStyle}>Leave empty to trigger on all messages</div>
      </div>
    </>
  )
}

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
    manual: function ManualEditor() { const { t } = useLocale(); return <p style={helpStyle}>{t('manual_trigger_desc')}</p> },
    channelMessage: ChannelMessageTriggerEditor,

    // Actions
    createRecord: CreateRecordEditor,
    updateRecord: UpdateRecordEditor,
    deleteRecord: RecordTriggerEditor, // same UI: just pick object
    sendEmail: SendEmailEditor,
    sendNotification: NotificationEditor,
    createTask: CreateTaskEditor,
    addNote: AddNoteEditor,
    assignOwner: AssignOwnerEditor,
    sendChannel: SendChannelEditor,

    // Human
    approval: ApprovalEditor,
    manualTask: ManualTaskEditor,
  })
}
