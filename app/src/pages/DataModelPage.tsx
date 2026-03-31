import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { gql } from '@apollo/client'
import { useQuery, useMutation } from '@apollo/client/react'
import { metaClient } from '../graphql/client'
import { IconDatabase, IconTable, IconChevronRight, IconSearch } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'

const OBJECTS_QUERY = gql`
  query {
    objects {
      edges {
        node {
          id
          nameSingular
          namePlural
          labelSingular
          labelPlural
          isCustom
          isActive
          moduleName
          fields {
            edges {
              node { id }
            }
          }
        }
      }
    }
  }
`

const CREATE_OBJECT = gql`
  mutation CreateOneObject($input: CreateObjectInput!) {
    createOneObject(input: $input) {
      id
      nameSingular
    }
  }
`

interface ObjectNode {
  id: string
  nameSingular: string
  namePlural: string
  labelSingular: string
  labelPlural: string
  isCustom: boolean
  isActive: boolean
  moduleName: string | null
  fields: { edges: { node: { id: string } }[] }
}

export default function DataModelPage() {
  const navigate = useNavigate()
  const { t } = useLocale()
  const { data, loading, error, refetch } = useQuery(OBJECTS_QUERY, { client: metaClient })
  const [search, setSearch] = useState('')
  const [showAdd, setShowAdd] = useState(false)
  const [newObj, setNewObj] = useState({ nameSingular: '', namePlural: '', labelSingular: '', labelPlural: '' })
  const [createObject] = useMutation(CREATE_OBJECT, { client: metaClient })

  const objects: ObjectNode[] = (data?.objects?.edges || []).map(
    (e: { node: ObjectNode }) => e.node
  ).filter((o: ObjectNode) => o.isActive)

  const filtered = search
    ? objects.filter(o => o.labelPlural.toLowerCase().includes(search.toLowerCase()) || o.nameSingular.toLowerCase().includes(search.toLowerCase()))
    : objects

  const handleAddObject = async () => {
    if (!newObj.nameSingular || !newObj.labelSingular) return
    try {
      await createObject({ variables: { input: newObj } })
      setShowAdd(false)
      setNewObj({ nameSingular: '', namePlural: '', labelSingular: '', labelPlural: '' })
      refetch()
    } catch (err) {
      console.error('Failed to create object:', err)
    }
  }

  return (
    <div style={{ padding: '16px 24px', maxWidth: 900 }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 }}>
        <div>
          <h2 style={{ fontSize: 20, fontWeight: 500, margin: 0, display: 'flex', alignItems: 'center', gap: 8 }}>
            <IconDatabase size={20} stroke={1.5} /> {t('data_model')}
          </h2>
        </div>
        <button className="btn btn-primary" style={{ fontSize: 12, padding: '6px 12px' }} onClick={() => setShowAdd(true)}>
          {t('add_object')}
        </button>
      </div>

      {loading && <div className="page-loading">{t('loading')}</div>}
      {error && <div className="error-msg">{error.message}</div>}

      {/* Add Object modal */}
      {showAdd && (
        <div className="modal-overlay" onClick={() => setShowAdd(false)}>
          <div className="modal" onClick={e => e.stopPropagation()} style={{ maxWidth: 420 }}>
            <h3 style={{ marginBottom: 16 }}>{t('create_new_object')}</h3>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
              <div>
                <label style={{ fontSize: 12, color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>{t('label_singular')}</label>
                <input className="input" value={newObj.labelSingular} onChange={e => {
                  const label = e.target.value
                  const name = label.toLowerCase().replace(/\s+/g, '_')
                  setNewObj({ ...newObj, labelSingular: label, nameSingular: name })
                }} placeholder="e.g. Invoice" />
              </div>
              <div>
                <label style={{ fontSize: 12, color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>{t('label_plural')}</label>
                <input className="input" value={newObj.labelPlural} onChange={e => {
                  const label = e.target.value
                  const name = label.toLowerCase().replace(/\s+/g, '_')
                  setNewObj({ ...newObj, labelPlural: label, namePlural: name })
                }} placeholder="e.g. Invoices" />
              </div>
              <div>
                <label style={{ fontSize: 12, color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>{t('api_name_singular')}</label>
                <input className="input" value={newObj.nameSingular} onChange={e => setNewObj({ ...newObj, nameSingular: e.target.value })} placeholder="e.g. invoice" />
              </div>
              <div>
                <label style={{ fontSize: 12, color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>{t('api_name_plural')}</label>
                <input className="input" value={newObj.namePlural} onChange={e => setNewObj({ ...newObj, namePlural: e.target.value })} placeholder="e.g. invoices" />
              </div>
            </div>
            <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: 16 }}>
              <button className="btn btn-ghost" onClick={() => setShowAdd(false)}>{t('cancel')}</button>
              <button className="btn btn-primary" onClick={handleAddObject} disabled={!newObj.nameSingular || !newObj.labelSingular}>{t('create')}</button>
            </div>
          </div>
        </div>
      )}

      {/* Existing objects */}
      <div style={{ marginBottom: 16, fontSize: 14, fontWeight: 500 }}>{t('existing_objects')}</div>

      {/* Search */}
      <div style={{ position: 'relative', marginBottom: 16 }}>
        <IconSearch size={14} stroke={1.5} style={{ position: 'absolute', left: 10, top: 9, color: 'var(--text-light)' }} />
        <input
          className="input"
          style={{ paddingLeft: 30, fontSize: 13 }}
          placeholder={t('search_object')}
          value={search}
          onChange={e => setSearch(e.target.value)}
        />
      </div>

      {/* Table */}
      <div style={{ border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead>
            <tr style={{ background: 'var(--bg-sidebar)', borderBottom: '1px solid var(--border)' }}>
              <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>{t('name_col')}</th>
              <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>{t('app_col')}</th>
              <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>{t('fields_col')}</th>
              <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}></th>
            </tr>
          </thead>
          <tbody>
            {filtered.map(obj => (
              <tr
                key={obj.id}
                style={{ borderBottom: '1px solid var(--border)', cursor: 'pointer' }}
                onClick={() => navigate(`/settings/data-model/${obj.nameSingular}`)}
                className="clickable-row"
              >
                <td style={{ padding: '10px 12px', fontSize: 13, display: 'flex', alignItems: 'center', gap: 8 }}>
                  <IconTable size={16} stroke={1.5} style={{ color: 'var(--text-light)' }} />
                  {obj.labelPlural}
                </td>
                <td style={{ padding: '10px 12px', fontSize: 12 }}>
                  <span style={{
                    background: obj.moduleName ? 'var(--info-bg)' : 'var(--purple-bg)',
                    color: obj.moduleName ? 'var(--info-text)' : 'var(--purple-text)',
                    padding: '1px 6px', borderRadius: 3, fontSize: 11, fontWeight: 500
                  }}>
                    {obj.moduleName || t('custom')}
                  </span>
                </td>
                <td style={{ padding: '10px 12px', fontSize: 13, color: 'var(--text)' }}>{obj.fields.edges.length}</td>
                <td style={{ padding: '10px 12px', textAlign: 'right' }}>
                  <IconChevronRight size={14} stroke={1.5} style={{ color: 'var(--border)' }} />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}
