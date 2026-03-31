import { useState } from 'react'
import { IconTable, IconArrowRight } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'

interface RelationData {
  name: string
  relationType: string
  targetObject: string
  fieldOnDestination: string
  description: string
}

interface RelationEditorProps {
  objectName: string
  objectLabel: string
  allObjects: { nameSingular: string; labelPlural: string }[]
  initialData?: Partial<RelationData>
  onSave: (data: RelationData) => void
  onCancel: () => void
}

const RELATION_TYPE_KEYS = [
  { value: 'HAS_MANY', key: 'has_many' },
  { value: 'BELONGS_TO_ONE', key: 'belongs_to_one' },
  { value: 'MANY_TO_MANY', key: 'many_to_many' },
]

export default function RelationEditor({ objectName, objectLabel, allObjects, initialData, onSave, onCancel }: RelationEditorProps) {
  const { t } = useLocale()

  const RELATION_TYPES = RELATION_TYPE_KEYS.map(rt => ({ value: rt.value, label: t(rt.key) }))
  const [name, setName] = useState(initialData?.name || '')
  const [relationType, setRelationType] = useState(initialData?.relationType || 'HAS_MANY')
  const [targetObject, setTargetObject] = useState(initialData?.targetObject || '')
  const [fieldOnDestination, setFieldOnDestination] = useState(initialData?.fieldOnDestination || objectName)
  const [description, setDescription] = useState(initialData?.description || '')

  const targetLabel = allObjects.find(o => o.nameSingular === targetObject)?.labelPlural || targetObject || t('select_target')
  const relationLabel = RELATION_TYPES.find(r => r.value === relationType)?.label || relationType

  const handleSave = () => {
    if (!name || !targetObject) return
    onSave({ name, relationType, targetObject, fieldOnDestination, description })
  }

  return (
    <div className="relation-editor">
      {/* Top bar with Cancel / Save */}
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24 }}>
        <h3 style={{ margin: 0, fontSize: 18, fontWeight: 600 }}>
          {initialData?.name ? t('edit_relation') : t('new_relation')}
        </h3>
        <div style={{ display: 'flex', gap: 8 }}>
          <button className="btn btn-ghost" style={{ fontSize: 12, padding: '6px 12px' }} onClick={onCancel}>{t('cancel')}</button>
          <button className="btn btn-primary" style={{ fontSize: 12, padding: '6px 12px' }} onClick={handleSave} disabled={!name || !targetObject}>{t('save')}</button>
        </div>
      </div>

      {/* Icon and Name */}
      <div style={{ marginBottom: 24 }}>
        <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--text-light)', marginBottom: 8 }}>{t('icon_and_name')}</div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <div style={{ width: 36, height: 36, background: 'var(--primary-light)', borderRadius: 6, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
            <IconTable size={18} stroke={1.5} style={{ color: 'var(--text-light)' }} />
          </div>
          <input
            type="text"
            style={{ flex: 1, padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none' }}
            value={name}
            onChange={e => {
              setName(e.target.value)
              if (!initialData?.name) {
                setFieldOnDestination(e.target.value.replace(/\s+/g, '').replace(/^./, c => c.toLowerCase()))
              }
            }}
            placeholder={t('relation_name_placeholder')}
            autoFocus
          />
        </div>
      </div>

      {/* Preview */}
      <div style={{ marginBottom: 24 }}>
        <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--text-light)', marginBottom: 8 }}>{t('preview_label')}</div>
        <div className="relation-preview">
          <div className="relation-preview-card">
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 8 }}>
              <IconTable size={16} stroke={1.5} style={{ color: 'var(--text-light)' }} />
              <span style={{ fontWeight: 600, fontSize: 13 }}>{objectLabel}</span>
              <span style={{ fontSize: 10, background: 'var(--info-bg)', color: 'var(--info-text)', padding: '1px 6px', borderRadius: 10 }}>{t('source_label')}</span>
            </div>
            <div style={{ fontSize: 12, color: 'var(--text-light)', padding: '4px 8px', background: 'var(--bg-sidebar)', borderRadius: 4 }}>
              {name || 'field_name'} <span style={{ color: 'var(--border)' }}>({relationLabel})</span>
            </div>
          </div>

          <div className="relation-preview-arrow">
            <IconArrowRight size={20} stroke={1.5} style={{ color: 'var(--border)' }} />
          </div>

          <div className="relation-preview-card">
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 8 }}>
              <IconTable size={16} stroke={1.5} style={{ color: 'var(--text-light)' }} />
              <span style={{ fontWeight: 600, fontSize: 13 }}>{targetLabel}</span>
              <span style={{ fontSize: 10, background: 'var(--success-bg)', color: 'var(--success-text)', padding: '1px 6px', borderRadius: 10 }}>{t('target_label')}</span>
            </div>
            <div style={{ fontSize: 12, color: 'var(--text-light)', padding: '4px 8px', background: 'var(--bg-sidebar)', borderRadius: 4 }}>
              {fieldOnDestination || 'field_name'} <span style={{ color: 'var(--border)' }}>{t('inverse_label')}</span>
            </div>
          </div>
        </div>
      </div>

      {/* Relation type */}
      <div style={{ marginBottom: 16 }}>
        <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('relation_type_label')}</div>
        <select
          style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 13, outline: 'none', background: 'var(--bg-card)' }}
          value={relationType}
          onChange={e => setRelationType(e.target.value)}
        >
          {RELATION_TYPES.map(rt => (
            <option key={rt.value} value={rt.value}>{rt.label}</option>
          ))}
        </select>
      </div>

      {/* Object destination */}
      <div style={{ marginBottom: 16 }}>
        <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('object_destination')}</div>
        <select
          style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 13, outline: 'none', background: 'var(--bg-card)' }}
          value={targetObject}
          onChange={e => setTargetObject(e.target.value)}
        >
          <option value="">{t('select_target')}</option>
          {allObjects.filter(o => o.nameSingular !== objectName).map(o => (
            <option key={o.nameSingular} value={o.nameSingular}>{o.labelPlural}</option>
          ))}
        </select>
      </div>

      {/* Field on destination */}
      <div style={{ marginBottom: 16 }}>
        <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('field_on_destination')}</div>
        <input
          type="text"
          style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 13, outline: 'none' }}
          value={fieldOnDestination}
          onChange={e => setFieldOnDestination(e.target.value)}
          placeholder="e.g. companyId"
        />
      </div>

      {/* Description */}
      <div style={{ marginBottom: 16 }}>
        <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('description')}</div>
        <textarea
          style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 13, outline: 'none', resize: 'vertical', minHeight: 60, fontFamily: 'inherit' }}
          value={description}
          onChange={e => setDescription(e.target.value)}
          placeholder={t('describe_relation')}
        />
      </div>
    </div>
  )
}
