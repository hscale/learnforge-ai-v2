import { useState, useEffect, useCallback } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { gql } from '@apollo/client'
import { useQuery, useMutation } from '@apollo/client/react'
import { metaClient } from '../graphql/client'
import { IconArrowLeft, IconTable, IconSearch, IconPencil, IconTrash, IconPlus } from '@tabler/icons-react'
import FieldTypePicker from '../components/FieldTypePicker'
import RelationEditor from '../components/RelationEditor'
import { useLocale } from '../hooks/useLocale'

interface FieldPerm {
  field: string
  role: string
  canRead: boolean
  canUpdate: boolean
}

// Cache field permissions per object to avoid refetching when switching fields
const fieldPermCache: Record<string, FieldPerm[]> = {}

function FieldPermissions({ objectName, fieldName }: { objectName: string; fieldName: string }) {
  const [perms, setPerms] = useState<FieldPerm[]>([])
  const [saving, setSaving] = useState<string | null>(null)
  const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
  const roles = ['editor', 'member', 'viewer']

  const getToken = (): string => {
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return ''
    try { return JSON.parse(tokens).accessToken?.token || '' } catch { return '' }
  }

  const metaFetch = useCallback(async (query: string, variables?: Record<string, unknown>) => {
    const res = await fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${getToken()}` },
      body: JSON.stringify({ query, variables }),
    })
    return res.json()
  }, [API_URL])

  useEffect(() => {
    // Use cache if available for this object
    if (fieldPermCache[objectName]) {
      setPerms(fieldPermCache[objectName].filter(p => p.field === fieldName))
      return
    }
    metaFetch('{ fieldPermissions }', { object: objectName }).then(res => {
      const all: FieldPerm[] = res?.data?.fieldPermissions || []
      fieldPermCache[objectName] = all
      setPerms(all.filter(p => p.field === fieldName))
    })
  }, [objectName, fieldName, metaFetch])

  const getPermValue = (role: string, type: 'canRead' | 'canUpdate'): boolean => {
    const p = perms.find(x => x.role === role)
    if (!p) return true // Default: allowed
    return p[type]
  }

  const handleToggle = async (role: string, type: 'canRead' | 'canUpdate') => {
    const current = getPermValue(role, type)
    const key = `${role}:${type}`
    setSaving(key)
    const vars: Record<string, unknown> = { object: objectName, field: fieldName, role }
    vars[type] = !current
    // Preserve the other value
    if (type === 'canRead') vars.canUpdate = getPermValue(role, 'canUpdate')
    else vars.canRead = getPermValue(role, 'canRead')
    await metaFetch('mutation { updateFieldPermission }', vars)
    delete fieldPermCache[objectName] // Invalidate cache
    setPerms(prev => {
      const existing = prev.find(p => p.role === role)
      if (existing) {
        return prev.map(p => p.role === role ? { ...p, [type]: !current } : p)
      }
      return [...prev, { field: fieldName, role, canRead: type === 'canRead' ? !current : true, canUpdate: type === 'canUpdate' ? !current : true }]
    })
    setSaving(null)
  }

  return (
    <div style={{ borderTop: '1px solid var(--border)', paddingTop: 16 }}>
      <div style={{ fontSize: 13, fontWeight: 600, marginBottom: 8 }}>Field Permissions</div>
      <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 8 }}>
        Admin and Owner always have full access. Configure visibility and editability for other roles.
      </div>
      <table style={{ width: '100%', fontSize: 12, borderCollapse: 'collapse' }}>
        <thead>
          <tr style={{ borderBottom: '1px solid var(--border)' }}>
            <th style={{ padding: '4px 8px', textAlign: 'left', color: 'var(--text-light)' }}>Role</th>
            <th style={{ padding: '4px 8px', textAlign: 'center', color: 'var(--text-light)' }}>Can View</th>
            <th style={{ padding: '4px 8px', textAlign: 'center', color: 'var(--text-light)' }}>Can Edit</th>
          </tr>
        </thead>
        <tbody>
          {roles.map(role => (
            <tr key={role} style={{ borderBottom: '1px solid var(--border)' }}>
              <td style={{ padding: '4px 8px', textTransform: 'capitalize' }}>{role}</td>
              <td style={{ padding: '4px 8px', textAlign: 'center' }}>
                <input type="checkbox" checked={getPermValue(role, 'canRead')}
                  onChange={() => handleToggle(role, 'canRead')}
                  disabled={saving === `${role}:canRead`}
                  style={{ accentColor: 'var(--primary)', cursor: 'pointer' }} />
              </td>
              <td style={{ padding: '4px 8px', textAlign: 'center' }}>
                <input type="checkbox" checked={getPermValue(role, 'canUpdate')}
                  onChange={() => handleToggle(role, 'canUpdate')}
                  disabled={saving === `${role}:canUpdate`}
                  style={{ accentColor: 'var(--primary)', cursor: 'pointer' }} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

const OBJECTS_QUERY = gql`
  query {
    objects {
      edges {
        node {
          id nameSingular namePlural labelSingular labelPlural description isCustom isActive moduleName
          fields { edges { node { id name label type isCustom isNullable isUnique isActive isSystem } } }
        }
      }
    }
  }
`
const CREATE_FIELD = gql`mutation($input: CreateFieldInput!) { createOneField(input: $input) { id name } }`
const UPDATE_OBJECT = gql`mutation($idToUpdate: UUID!, $input: UpdateObjectInput!) { updateOneObject(idToUpdate: $idToUpdate, input: $input) { id } }`
const DELETE_OBJECT = gql`mutation($idToDelete: UUID!) { deleteOneObject(idToDelete: $idToDelete) { id } }`

interface FieldNode { id: string; name: string; label: string; type: string; isCustom: boolean; isNullable: boolean; isUnique: boolean; isActive: boolean; isSystem: boolean }
interface ObjectNode { id: string; nameSingular: string; namePlural: string; labelSingular: string; labelPlural: string; description: string | null; isCustom: boolean; isActive: boolean; moduleName: string | null; fields: { edges: { node: FieldNode }[] } }

const TYPE_COLORS: Record<string, string> = { TEXT:'#3b82f6', NUMBER:'#f59e0b', BOOLEAN:'#10b981', DATE_TIME:'#8b5cf6', EMAIL:'#ec4899', PHONE:'#6366f1', LINK:'#06b6d4', CURRENCY:'#f97316', RELATION:'#ef4444', UUID:'#6b7280', RATING:'#eab308', SELECT:'#14b8a6', MULTI_SELECT:'#a855f7', INTEGER:'#f59e0b', PERCENT:'#f59e0b', JSON:'#6b7280' }

type ViewMode = 'list' | 'pick-type' | 'configure-field' | 'relation-editor' | 'field-detail'

export default function DataModelDetailPage() {
  const { objectName } = useParams<{ objectName: string }>()
  const navigate = useNavigate()
  const { t } = useLocale()
  const { data, loading, error, refetch } = useQuery(OBJECTS_QUERY, { client: metaClient })
  const [activeTab, setActiveTab] = useState<'fields' | 'settings'>('fields')
  const [fieldSearch, setFieldSearch] = useState('')
  const [viewMode, setViewMode] = useState<ViewMode>('list')
  const [selectedType, setSelectedType] = useState<string>('TEXT')
  const [editingField, setEditingField] = useState<FieldNode | null>(null)
  const [editingRelation, setEditingRelation] = useState<FieldNode | null>(null)
  const [newField, setNewField] = useState({ name: '', label: '', description: '' })
  const [settings, setSettings] = useState<{ labelSingular: string; labelPlural: string; description: string } | null>(null)
  const [saving, setSaving] = useState(false)

  const [createField] = useMutation(CREATE_FIELD, { client: metaClient })
  const [updateObject] = useMutation(UPDATE_OBJECT, { client: metaClient })
  const [deleteObject] = useMutation(DELETE_OBJECT, { client: metaClient })

  const objects: ObjectNode[] = (data?.objects?.edges || []).map((e: { node: ObjectNode }) => e.node)
  const obj = objects.find(o => o.nameSingular === objectName)

  // Initialize settings from object on first load
  if (obj && !settings) {
    setSettings({ labelSingular: obj.labelSingular, labelPlural: obj.labelPlural, description: obj.description || '' })
  }

  if (loading) return <div className="page-loading">{t('loading')}</div>
  if (error) return <div className="error-msg">{error.message}</div>
  if (!obj) return <div className="error-msg">Object "{objectName}" not found</div>

  const allFields: FieldNode[] = obj.fields.edges.map(e => e.node).filter(f => f.isActive)
  const relationFields = allFields.filter(f => f.type === 'RELATION' || f.name.endsWith('Id') || f.name.endsWith('_id'))
  const regularFields = allFields.filter(f => f.type !== 'RELATION' && !f.name.endsWith('Id') && !f.name.endsWith('_id'))
  const filteredFields = fieldSearch ? regularFields.filter(f => f.label.toLowerCase().includes(fieldSearch.toLowerCase()) || f.name.toLowerCase().includes(fieldSearch.toLowerCase())) : regularFields

  const availableTargets = objects.filter(o => o.nameSingular !== objectName && o.isActive)
  const allObjectsMeta = objects.filter(o => o.isActive).map(o => ({ nameSingular: o.nameSingular, labelPlural: o.labelPlural }))

  const handleTypeSelected = (type: string) => {
    setSelectedType(type)
    if (type === 'RELATION') {
      setViewMode('relation-editor')
      setEditingRelation(null)
    } else {
      setNewField({ name: '', label: '', description: '' })
      setViewMode('configure-field')
    }
  }

  const handleAddField = async () => {
    if (!newField.name || !newField.label) return
    try {
      await createField({ variables: { input: { objectMetadataId: obj.id, name: newField.name, label: newField.label, type: selectedType } } })
      setViewMode('list')
      setNewField({ name: '', label: '', description: '' })
      refetch()
    } catch (err) { console.error('Create field failed:', err) }
  }

  const handleRelationSave = async (data: { name: string; relationType: string; targetObject: string; fieldOnDestination: string; description: string }) => {
    try {
      const fieldName = data.name.replace(/\s+/g, '').replace(/^./, c => c.toLowerCase()) + 'Id'
      await createField({ variables: { input: { objectMetadataId: obj.id, name: fieldName, label: data.name, type: 'RELATION' } } })
      setViewMode('list')
      setEditingRelation(null)
      refetch()
    } catch (err) { console.error('Create relation failed:', err) }
  }

  const handleSaveSettings = async () => {
    if (!settings) return
    setSaving(true)
    try {
      await updateObject({ variables: { idToUpdate: obj.id, input: { labelSingular: settings.labelSingular, labelPlural: settings.labelPlural, description: settings.description || null } } })
      refetch()
    } catch (err) { console.error('Update object failed:', err) }
    setSaving(false)
  }

  const handleDeleteObject = async () => {
    if (!confirm(`Delete "${obj.labelPlural}"? This will drop the database table and all data.`)) return
    try {
      await deleteObject({ variables: { idToDelete: obj.id } })
      navigate('/settings/data-model')
    } catch (err) { console.error('Delete object failed:', err) }
  }

  const handleFieldRowClick = (f: FieldNode) => {
    setEditingField(f)
    setViewMode('field-detail')
  }

  const handleRelationRowClick = (f: FieldNode) => {
    const target = f.name.replace(/_id$/, '').replace(/Id$/, '')
    setEditingRelation(f)
    setViewMode('relation-editor')
  }

  const goBackToList = () => {
    setViewMode('list')
    setEditingField(null)
    setEditingRelation(null)
  }

  // ──────── Sub-views ────────

  // Step 1: Field Type Picker
  if (viewMode === 'pick-type') {
    return (
      <div style={{ padding: '16px 24px', maxWidth: 900 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 20 }}>
          <button className="btn btn-ghost" style={{ padding: '4px 8px' }} onClick={goBackToList}>
            <IconArrowLeft size={16} stroke={1.5} />
          </button>
          <IconTable size={20} stroke={1.5} style={{ color: 'var(--text-light)' }} />
          <h2 style={{ fontSize: 20, fontWeight: 500, margin: 0 }}>{obj.labelPlural}</h2>
        </div>
        <FieldTypePicker onSelect={handleTypeSelected} onCancel={goBackToList} />
      </div>
    )
  }

  // Step 2a: Configure non-relation field
  if (viewMode === 'configure-field') {
    return (
      <div style={{ padding: '16px 24px', maxWidth: 900 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 20 }}>
          <button className="btn btn-ghost" style={{ padding: '4px 8px' }} onClick={() => setViewMode('pick-type')}>
            <IconArrowLeft size={16} stroke={1.5} />
          </button>
          <h2 style={{ fontSize: 20, fontWeight: 500, margin: 0 }}>New {selectedType.replace(/_/g, ' ')} Field</h2>
        </div>
        <div style={{ maxWidth: 480, display: 'flex', flexDirection: 'column', gap: 16 }}>
          <div>
            <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('label')}</div>
            <input
              type="text"
              style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none' }}
              value={newField.label}
              onChange={e => {
                const l = e.target.value
                setNewField({ ...newField, label: l, name: l.replace(/\s+/g, '').replace(/^./, c => c.toLowerCase()) })
              }}
              placeholder="e.g. Revenue"
              autoFocus
            />
          </div>
          <div>
            <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('api_name_label')}</div>
            <input
              type="text"
              style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none' }}
              value={newField.name}
              onChange={e => setNewField({ ...newField, name: e.target.value })}
            />
          </div>
          <div>
            <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('description')}</div>
            <textarea
              style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 13, outline: 'none', resize: 'vertical', minHeight: 60, fontFamily: 'inherit' }}
              value={newField.description}
              onChange={e => setNewField({ ...newField, description: e.target.value })}
              placeholder={t('describe_field')}
            />
          </div>
          <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
            <button className="btn btn-ghost" onClick={goBackToList}>{t('cancel')}</button>
            <button className="btn btn-primary" onClick={handleAddField} disabled={!newField.name || !newField.label}>{t('create_field')}</button>
          </div>
        </div>
      </div>
    )
  }

  // Step 2b: Relation editor (new or editing)
  if (viewMode === 'relation-editor') {
    const initialData = editingRelation ? {
      name: editingRelation.label,
      relationType: editingRelation.isNullable ? 'BELONGS_TO_ONE' : 'HAS_MANY',
      targetObject: editingRelation.name.replace(/_id$/, '').replace(/Id$/, ''),
      fieldOnDestination: objectName,
    } : undefined

    return (
      <div style={{ padding: '16px 24px', maxWidth: 900 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 20 }}>
          <button className="btn btn-ghost" style={{ padding: '4px 8px' }} onClick={goBackToList}>
            <IconArrowLeft size={16} stroke={1.5} />
          </button>
          <IconTable size={20} stroke={1.5} style={{ color: 'var(--text-light)' }} />
          <h2 style={{ fontSize: 20, fontWeight: 500, margin: 0 }}>{obj.labelPlural}</h2>
        </div>
        <RelationEditor
          objectName={objectName || ''}
          objectLabel={obj.labelPlural}
          allObjects={allObjectsMeta}
          initialData={initialData}
          onSave={handleRelationSave}
          onCancel={goBackToList}
        />
      </div>
    )
  }

  // Field detail inline panel
  if (viewMode === 'field-detail' && editingField) {
    return (
      <div style={{ padding: '16px 24px', maxWidth: 900 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 20 }}>
          <button className="btn btn-ghost" style={{ padding: '4px 8px' }} onClick={goBackToList}>
            <IconArrowLeft size={16} stroke={1.5} />
          </button>
          <IconTable size={20} stroke={1.5} style={{ color: 'var(--text-light)' }} />
          <h2 style={{ fontSize: 20, fontWeight: 500, margin: 0 }}>{obj.labelPlural}</h2>
          <span style={{ color: 'var(--text-light)', fontSize: 13 }}>/</span>
          <span style={{ fontSize: 15, fontWeight: 500 }}>{editingField.label}</span>
        </div>

        <div style={{ maxWidth: 480, display: 'flex', flexDirection: 'column', gap: 16 }}>
          <div>
            <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('label')}</div>
            <input
              type="text"
              style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none', opacity: editingField.isCustom ? 1 : 0.6 }}
              defaultValue={editingField.label}
              disabled={!editingField.isCustom}
            />
          </div>
          <div>
            <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('api_name_label')}</div>
            <input
              type="text"
              style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none', opacity: 0.5 }}
              value={editingField.name}
              disabled
            />
          </div>
          <div>
            <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('type')}</div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <span style={{ color: TYPE_COLORS[editingField.type] || 'var(--text-light)', background: 'var(--primary-light)', padding: '2px 10px', borderRadius: 10, fontSize: 12, fontWeight: 500 }}>
                {editingField.type}
              </span>
            </div>
          </div>
          <div>
            <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('description')}</div>
            <textarea
              style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 13, outline: 'none', resize: 'vertical', minHeight: 60, fontFamily: 'inherit', opacity: editingField.isCustom ? 1 : 0.6 }}
              placeholder={t('add_description')}
              disabled={!editingField.isCustom}
            />
          </div>
          <div style={{ display: 'flex', gap: 16, fontSize: 13 }}>
            <label style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 0 }}>
              <input type="checkbox" checked={editingField.isNullable} disabled /> {t('nullable')}
            </label>
            <label style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 0 }}>
              <input type="checkbox" checked={editingField.isUnique} disabled /> {t('unique_label')}
            </label>
            <label style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 0 }}>
              <input type="checkbox" checked={editingField.isSystem} disabled /> {t('system_label')}
            </label>
          </div>
          <FieldPermissions objectName={obj.nameSingular} fieldName={editingField.name} />
          <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
            <button className="btn btn-ghost" onClick={goBackToList}>{t('back_to_fields')}</button>
          </div>
        </div>
      </div>
    )
  }

  // ──────── Main list view ────────
  return (
    <div style={{ padding: '16px 24px', maxWidth: 900 }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 4 }}>
        <button className="btn btn-ghost" style={{ padding: '4px 8px' }} onClick={() => navigate('/settings/data-model')}>
          <IconArrowLeft size={16} stroke={1.5} />
        </button>
        <IconTable size={20} stroke={1.5} style={{ color: 'var(--text-light)' }} />
        <h2 style={{ fontSize: 20, fontWeight: 500, margin: 0 }}>{obj.labelPlural}</h2>
        {obj.isCustom && <span style={{ background: 'var(--purple-bg)', color: 'var(--purple-text)', fontSize: 11, padding: '1px 6px', borderRadius: 3 }}>{t('custom')}</span>}
      </div>
      <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 20, marginLeft: 44 }}>
        API: <code style={{ background: 'var(--primary-light)', padding: '1px 4px', borderRadius: 2 }}>{obj.nameSingular}</code>
        &nbsp;·&nbsp; {allFields.length} {t('fields_tab')} &nbsp;·&nbsp; {t('module_label')}: {obj.moduleName || t('custom')}
      </div>

      {/* Tabs */}
      <div style={{ borderBottom: '1px solid var(--border)', marginBottom: 16, display: 'flex' }}>
        {(['fields', 'settings'] as const).map(tab => (
          <button key={tab} onClick={() => setActiveTab(tab)} style={{ padding: '8px 16px', border: 'none', background: 'none', borderBottom: activeTab === tab ? '2px solid var(--text-heading)' : '2px solid transparent', fontWeight: activeTab === tab ? 500 : 400, fontSize: 13, color: activeTab === tab ? 'var(--text-heading)' : 'var(--text-light)', cursor: 'pointer' }}>{t(tab === 'fields' ? 'fields_tab' : 'settings_tab')}</button>
        ))}
      </div>

      {/* FIELDS TAB */}
      {activeTab === 'fields' && (
        <>
          {/* Relations */}
          <div style={{ marginBottom: 24 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 4 }}>
              <div style={{ fontSize: 14, fontWeight: 500 }}>{t('relations')}</div>
              <button className="btn btn-ghost" style={{ fontSize: 12, padding: '4px 8px', display: 'flex', alignItems: 'center', gap: 4 }} onClick={() => { setEditingRelation(null); setViewMode('pick-type') }}>
                <IconPlus size={12} stroke={2} /> {t('add_relation')}
              </button>
            </div>
            <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 12 }}>{t('relations_desc')}</div>

            {relationFields.length === 0 ? (
              <div style={{ padding: 16, textAlign: 'center', color: 'var(--border)', fontSize: 13, border: '1px solid var(--border)', borderRadius: 8 }}>{t('no_relations')}</div>
            ) : (
              <div style={{ border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden' }}>
                <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                  <thead><tr style={{ background: 'var(--bg-sidebar)', borderBottom: '1px solid var(--border)' }}>
                    <th style={{ textAlign: 'left', padding: '6px 12px', fontSize: 11, fontWeight: 500, color: 'var(--text-light)' }}>{t('name_col')}</th>
                    <th style={{ textAlign: 'left', padding: '6px 12px', fontSize: 11, fontWeight: 500, color: 'var(--text-light)' }}>{t('target_col')}</th>
                    <th style={{ textAlign: 'left', padding: '6px 12px', fontSize: 11, fontWeight: 500, color: 'var(--text-light)' }}>{t('type')}</th>
                  </tr></thead>
                  <tbody>
                    {relationFields.map(f => {
                      const target = f.name.replace(/_id$/, '').replace(/Id$/, '')
                      return (
                        <tr key={f.id} style={{ borderBottom: '1px solid var(--border)' }} className="clickable-row" onClick={() => handleRelationRowClick(f)}>
                          <td style={{ padding: '8px 12px', fontSize: 13, display: 'flex', alignItems: 'center', gap: 8 }}>
                            <IconTable size={14} stroke={1.5} style={{ color: 'var(--border)' }} />
                            {f.label}
                          </td>
                          <td style={{ padding: '8px 12px', fontSize: 12 }}>
                            <code style={{ background: 'var(--primary-light)', padding: '1px 4px', borderRadius: 2 }}>{target}</code>
                          </td>
                          <td style={{ padding: '8px 12px' }}>
                            <span style={{ color: 'var(--error-text)', background: 'var(--error-bg)', padding: '1px 8px', borderRadius: 10, fontSize: 11, fontWeight: 500 }}>
                              {f.isNullable ? t('belongs_to_one') : t('has_many')}
                            </span>
                          </td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
            )}
          </div>

          {/* Fields */}
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 12 }}>
            <div>
              <div style={{ fontSize: 14, fontWeight: 500, marginBottom: 2 }}>{t('fields')}</div>
              <div style={{ fontSize: 12, color: 'var(--text-light)' }}>{t('customize_fields_desc')}</div>
            </div>
            <button className="btn btn-primary" style={{ fontSize: 12, padding: '6px 12px' }} onClick={() => setViewMode('pick-type')}>{t('new_field')}</button>
          </div>

          <div style={{ position: 'relative', marginBottom: 12 }}>
            <IconSearch size={14} stroke={1.5} style={{ position: 'absolute', left: 10, top: 9, color: 'var(--text-light)' }} />
            <input
              type="text"
              style={{ width: '100%', paddingLeft: 30, padding: '8px 12px 8px 30px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 13, outline: 'none' }}
              placeholder={t('search_field')}
              value={fieldSearch}
              onChange={e => setFieldSearch(e.target.value)}
            />
          </div>

          <div style={{ border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead><tr style={{ background: 'var(--bg-sidebar)', borderBottom: '1px solid var(--border)' }}>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 11, fontWeight: 500, color: 'var(--text-light)' }}>{t('name_col')}</th>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 11, fontWeight: 500, color: 'var(--text-light)' }}>{t('api_name_label')}</th>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 11, fontWeight: 500, color: 'var(--text-light)' }}>{t('type')}</th>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 11, fontWeight: 500, color: 'var(--text-light)' }}>{t('source')}</th>
                <th style={{ width: 40 }}></th>
              </tr></thead>
              <tbody>
                {filteredFields.map(f => (
                  <tr key={f.id} style={{ borderBottom: '1px solid var(--border)' }} className="clickable-row" onClick={() => handleFieldRowClick(f)}>
                    <td style={{ padding: '8px 12px', fontSize: 13 }}>{f.label}</td>
                    <td style={{ padding: '8px 12px', fontSize: 12 }}><code style={{ background: 'var(--primary-light)', padding: '1px 4px', borderRadius: 2, color: 'var(--text)' }}>{f.name}</code></td>
                    <td style={{ padding: '8px 12px' }}>
                      <span style={{ color: TYPE_COLORS[f.type] || 'var(--text-light)', background: 'var(--primary-light)', padding: '1px 8px', borderRadius: 10, fontSize: 11, fontWeight: 500 }}>{f.type}</span>
                    </td>
                    <td style={{ padding: '8px 12px', fontSize: 12 }}>
                      {f.isCustom ? <span style={{ color: 'var(--purple-text)' }}>{t('custom')}</span> : <span style={{ color: 'var(--info-text)' }}>{t('managed')}</span>}
                    </td>
                    <td style={{ padding: '8px 12px' }}>
                      <IconPencil size={13} stroke={1.5} style={{ color: 'var(--border)' }} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}

      {/* SETTINGS TAB */}
      {activeTab === 'settings' && settings && (
        <div style={{ maxWidth: 500 }}>
          <div style={{ fontSize: 14, fontWeight: 500, marginBottom: 16 }}>{t('general')}</div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
            <div>
              <label style={{ fontSize: 12, color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>{t('label_singular')}</label>
              <input type="text" style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none' }} value={settings.labelSingular} onChange={e => setSettings({ ...settings, labelSingular: e.target.value })} />
            </div>
            <div>
              <label style={{ fontSize: 12, color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>{t('label_plural')}</label>
              <input type="text" style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none' }} value={settings.labelPlural} onChange={e => setSettings({ ...settings, labelPlural: e.target.value })} />
            </div>
            <div>
              <label style={{ fontSize: 12, color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>{t('description')}</label>
              <input type="text" style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none' }} value={settings.description} onChange={e => setSettings({ ...settings, description: e.target.value })} placeholder={t('describe_object')} />
            </div>
            <div>
              <label style={{ fontSize: 12, color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>{t('api_name_readonly')}</label>
              <input type="text" style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none', opacity: 0.5 }} value={obj.nameSingular} disabled />
            </div>
          </div>

          <div style={{ marginTop: 20, display: 'flex', gap: 8 }}>
            <button className="btn btn-primary" style={{ fontSize: 12 }} onClick={handleSaveSettings} disabled={saving}>
              {saving ? t('saving') : t('save_changes')}
            </button>
          </div>

          {/* Danger zone */}
          <div style={{ marginTop: 32, paddingTop: 20, borderTop: '1px solid var(--border)' }}>
            <div style={{ fontSize: 14, fontWeight: 500, marginBottom: 4, color: 'var(--danger)' }}>{t('danger_zone')}</div>
            <p style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 12 }}>
              {obj.isCustom
                ? t('delete_object_warning')
                : t('delete_standard_warning')}
            </p>
            <button className="btn btn-danger" style={{ fontSize: 12 }} onClick={handleDeleteObject} disabled={!obj.isCustom}>
              <IconTrash size={14} stroke={1.5} /> {t('delete_object')}
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
