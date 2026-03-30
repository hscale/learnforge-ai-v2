import { useState } from 'react'
import { IconTable, IconArrowRight } from '@tabler/icons-react'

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

const RELATION_TYPES = [
  { value: 'HAS_MANY', label: 'Has many' },
  { value: 'BELONGS_TO_ONE', label: 'Belongs to one' },
  { value: 'MANY_TO_MANY', label: 'Many to many' },
]

export default function RelationEditor({ objectName, objectLabel, allObjects, initialData, onSave, onCancel }: RelationEditorProps) {
  const [name, setName] = useState(initialData?.name || '')
  const [relationType, setRelationType] = useState(initialData?.relationType || 'HAS_MANY')
  const [targetObject, setTargetObject] = useState(initialData?.targetObject || '')
  const [fieldOnDestination, setFieldOnDestination] = useState(initialData?.fieldOnDestination || objectName)
  const [description, setDescription] = useState(initialData?.description || '')

  const targetLabel = allObjects.find(o => o.nameSingular === targetObject)?.labelPlural || targetObject || '(select target)'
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
          {initialData?.name ? 'Edit Relation' : 'New Relation'}
        </h3>
        <div style={{ display: 'flex', gap: 8 }}>
          <button className="btn btn-ghost" style={{ fontSize: 12, padding: '6px 12px' }} onClick={onCancel}>Cancel</button>
          <button className="btn btn-primary" style={{ fontSize: 12, padding: '6px 12px' }} onClick={handleSave} disabled={!name || !targetObject}>Save</button>
        </div>
      </div>

      {/* Icon and Name */}
      <div style={{ marginBottom: 24 }}>
        <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--text-light)', marginBottom: 8 }}>Icon and Name</div>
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
            placeholder="Relation name..."
            autoFocus
          />
        </div>
      </div>

      {/* Preview */}
      <div style={{ marginBottom: 24 }}>
        <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--text-light)', marginBottom: 8 }}>Preview</div>
        <div className="relation-preview">
          <div className="relation-preview-card">
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 8 }}>
              <IconTable size={16} stroke={1.5} style={{ color: 'var(--text-light)' }} />
              <span style={{ fontWeight: 600, fontSize: 13 }}>{objectLabel}</span>
              <span style={{ fontSize: 10, background: '#dbeafe', color: '#1d4ed8', padding: '1px 6px', borderRadius: 10 }}>Source</span>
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
              <span style={{ fontSize: 10, background: '#d1fae5', color: '#065f46', padding: '1px 6px', borderRadius: 10 }}>Target</span>
            </div>
            <div style={{ fontSize: 12, color: 'var(--text-light)', padding: '4px 8px', background: 'var(--bg-sidebar)', borderRadius: 4 }}>
              {fieldOnDestination || 'field_name'} <span style={{ color: 'var(--border)' }}>(inverse)</span>
            </div>
          </div>
        </div>
      </div>

      {/* Relation type */}
      <div style={{ marginBottom: 16 }}>
        <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>Relation type</div>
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
        <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>Object destination</div>
        <select
          style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 13, outline: 'none', background: 'var(--bg-card)' }}
          value={targetObject}
          onChange={e => setTargetObject(e.target.value)}
        >
          <option value="">Select target object...</option>
          {allObjects.filter(o => o.nameSingular !== objectName).map(o => (
            <option key={o.nameSingular} value={o.nameSingular}>{o.labelPlural}</option>
          ))}
        </select>
      </div>

      {/* Field on destination */}
      <div style={{ marginBottom: 16 }}>
        <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>Field on destination</div>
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
        <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>Description</div>
        <textarea
          style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 13, outline: 'none', resize: 'vertical', minHeight: 60, fontFamily: 'inherit' }}
          value={description}
          onChange={e => setDescription(e.target.value)}
          placeholder="Describe this relation..."
        />
      </div>
    </div>
  )
}
