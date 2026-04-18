import { useState, useMemo, useCallback, useRef, useEffect } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { gql } from '@apollo/client'
import { useQuery, useMutation } from '@apollo/client/react'
import { client, metaClient } from '../graphql/client'
import RecordForm from '../components/RecordForm'
import FilterBar, { type FilterCondition, type SortCondition } from '../components/FilterBar'
import KanbanBoard from '../components/KanbanBoard'
import SidePanel from '../components/SidePanel'
import EditableCell from '../components/EditableCell'
import { snakeToLabel, pluralToSingular, camelToSnake, capitalize } from '../utils/strings'
import { useLocale } from '../hooks/useLocale'
import { useAuth } from '../hooks/useAuth'
import ProcessBadge from '../components/ProcessBadge'
import { useToast } from '../components/Toast'

// Convert camelCase field name to snake_case i18n key
function fieldToKey(s: string): string {
  return s.replace(/([A-Z])/g, '_$1').toLowerCase().replace(/^_/, '')
}

// Translate a metadata label: try i18n key first, fallback to snakeToLabel
function translateField(col: string, t: (k: string) => string): string {
  const key = fieldToKey(col)
  const translated = t(key)
  return translated !== key ? translated : snakeToLabel(col)
}

// Translate object name from namePlural
function translateObject(namePlural: string, labelPlural: string, t: (k: string) => string): string {
  const key = fieldToKey(namePlural)
  const translated = t(key)
  return translated !== key ? translated : labelPlural
}
import { IconLayoutList, IconLayoutKanban, IconTable, IconPlus } from '@tabler/icons-react'

import type { RelationTarget } from '../components/EditableCell'

const OBJECTS_QUERY = gql`
  query {
    objects {
      edges {
        node {
          nameSingular
          namePlural
          labelSingular
          labelPlural
          labelField
          fields {
            edges {
              node { id name label type options relationDefinition }
            }
          }
        }
      }
    }
  }
`

// Fields that typically indicate a kanban-able stage
const STAGE_FIELDS = ['stage', 'status', 'pipeline_stage', 'deal_stage']

export default function RecordListPage() {
  const { plural } = useParams<{ plural: string }>()
  const navigate = useNavigate()
  const { t } = useLocale()
  const toast = useToast()
  const { user } = useAuth()
  const userRole = user?.role || 'admin'
  const canCreate = userRole !== 'viewer'
  const canEdit = userRole !== 'viewer'
  const [showCreate, setShowCreate] = useState(false)
  const [viewMode, setViewMode] = useState<'table' | 'kanban'>('table')
  const [filters, setFilters] = useState<FilterCondition[]>([])
  const [sort, setSort] = useState<SortCondition | null>(null)
  const [selectedRecordId, setSelectedRecordId] = useState<string | null>(null)
  const [columnOrder, setColumnOrder] = useState<string[] | null>(null)
  const [dragCol, setDragCol] = useState<string | null>(null)
  const [inlineAddRow, setInlineAddRow] = useState(false)
  const [inlineValues, setInlineValues] = useState<Record<string, string>>({})
  const [columnWidths, setColumnWidths] = useState<Record<string, number>>({})
  const [undoData, setUndoData] = useState<{id: string, field: string, oldValue: string} | null>(null)
  const resizingCol = useRef<string | null>(null)
  const resizeStartX = useRef(0)

  // Reset state when navigating between object types
  useEffect(() => {
    setViewMode('table')
    setFilters([])
    setSort(null)
    setSelectedRecordId(null)
    setColumnOrder(null)
    setInlineAddRow(false)
    setInlineValues({})
    setColumnWidths({})
  }, [plural])
  const resizeStartW = useRef(0)

  // Fetch metadata to get field definitions
  const { data: metaData } = useQuery(OBJECTS_QUERY, { client: metaClient })

  const objectMeta = metaData?.objects?.edges?.find(
    (e: { node: { namePlural: string } }) => e.node.namePlural === plural,
  )?.node

  const singular = objectMeta?.nameSingular || pluralToSingular(plural || '')

  // Build filter and orderBy variables from state
  const filterVar = useMemo(() => {
    if (filters.length === 0) return undefined
    const f: Record<string, Record<string, string>> = {}
    for (const cond of filters) {
      f[cond.field] = { [cond.operator]: cond.value }
    }
    return f
  }, [filters])

  const orderByVar = useMemo(() => {
    if (!sort) return undefined
    return [{ [sort.field]: sort.direction }]
  }, [sort])

  // Build the dynamic list query with filter/orderBy support
  const listQuery = useMemo(() => {
    const cap = capitalize(singular)
    const params: string[] = []
    const args: string[] = []
    if (filterVar) {
      params.push(`$filter: ${cap}FilterInput`)
      args.push('filter: $filter')
    }
    if (orderByVar) {
      params.push(`$orderBy: [${cap}OrderByInput]`)
      args.push('orderBy: $orderBy')
    }
    const paramStr = params.length > 0 ? `(${params.join(', ')})` : ''
    const argStr = args.length > 0 ? `(${args.join(', ')})` : ''
    return gql`
      query${paramStr} {
        ${plural}${argStr} {
          totalCount
          edges {
            node
          }
        }
      }
    `
  }, [plural, singular, filterVar, orderByVar])

  const variables: Record<string, unknown> = {}
  if (filterVar) variables.filter = filterVar
  if (orderByVar) variables.orderBy = orderByVar

  const { data, loading, error, refetch } = useQuery(listQuery, {
    client,
    skip: !plural,
    variables,
  })

  // The response wraps in SINGULAR name: data.company, data.person, etc.
  const wrapper = data?.[singular]
  const totalCount: number = wrapper?.totalCount ?? 0
  const records: Record<string, unknown>[] = (wrapper?.edges || []).map(
    (e: { node: Record<string, unknown> }) => e.node,
  )

  // Build create mutation
  const createMutation = gql`
    mutation($data: ${capitalize(singular)}CreateInput!) {
      create${capitalize(singular)}(data: $data)
    }
  `

  const [createRecord] = useMutation(createMutation, { client })

  // Build update mutation for inline editing
  const updateMutation = gql`
    mutation($id: UUID!, $data: ${capitalize(singular)}UpdateInput!) {
      update${capitalize(singular)}(id: $id, data: $data)
    }
  `
  const [updateRecord] = useMutation(updateMutation, { client })

  const handleCellSave = async (recordId: string, field: string, value: string) => {
    try {
      await updateRecord({ variables: { id: recordId, data: { [field]: value || null } } })
      refetch()
    } catch (err) {
      console.error('Failed to update:', err)
      toast.error(t('update_failed') || 'Failed to save')
    }
  }

  const handleStageChange = async (recordId: string, newStage: string, oldStage: string) => {
    try {
      setUndoData({ id: recordId, field: stageField!, oldValue: oldStage })
      await updateRecord({ variables: { id: recordId, data: { [stageField!]: newStage } } })
      refetch()
    } catch (err) {
      console.error('Stage change failed:', err)
      setUndoData(null)
    }
  }

  const handleUndo = async () => {
    if (!undoData) return
    try {
      await updateRecord({ variables: { id: undoData.id, data: { [undoData.field]: undoData.oldValue } } })
      setUndoData(null)
      refetch()
    } catch (err) {
      console.error('Undo failed:', err)
    }
  }

  // Determine visible columns
  const SYSTEM_COLS = ['__typename', 'id', 'created_at', 'updated_at', 'deleted_at', 'position', 'search_vector']
  // Field types whose values render badly in narrow table cells (e.g. JSON
  // blobs that can be tens of KB and break layout). Still editable via the
  // side panel — just not shown by default in the list.
  const HIDDEN_TYPES = new Set(['JSON'])
  const PRIORITY_COLS = ['name', 'name_first_name', 'name_last_name', 'title', 'emails_primary_email', 'domain_name', 'stage', 'status', 'amount', 'body']
  // Quick column → type lookup from metadata (avoids huge JSON columns ending
  // up in the default columns slice). Built inline to avoid relying on the
  // memoized `fieldTypeMap` defined below the columns logic.
  const earlyFieldDefs = (objectMeta?.fields?.edges || []).map(
    (e: { node: { name: string; type: string } }) => e.node,
  )
  const colTypeLookup: Record<string, string> = {}
  for (const f of earlyFieldDefs) {
    colTypeLookup[f.name] = f.type
    colTypeLookup[camelToSnake(f.name)] = f.type
  }
  const allKeys = records.length > 0
    ? Object.keys(records[0]).filter(k => !SYSTEM_COLS.includes(k) && !HIDDEN_TYPES.has(colTypeLookup[k] || ''))
    : []
  const prioritized = PRIORITY_COLS.filter(k => allKeys.includes(k))
  const rest = allKeys.filter(k => !prioritized.includes(k))
  const defaultColumns = [...prioritized, ...rest]
  const columns = columnOrder || defaultColumns

  // Detect if this object has a stage field for kanban
  const stageField = columns.find(c => STAGE_FIELDS.includes(c))

  const handleCreate = async (values: Record<string, string>) => {
    const data: Record<string, string> = {}
    for (const [k, v] of Object.entries(values)) {
      if (v.trim()) data[k] = v
    }
    await createRecord({ variables: { data } })
    setShowCreate(false)
    refetch()
    toast.success(t('create_success') || 'Created successfully')
  }

  // Inline add row
  const handleInlineCreate = async () => {
    const data: Record<string, string> = {}
    for (const [k, v] of Object.entries(inlineValues)) {
      if (v && v.trim()) data[k] = v
    }
    if (Object.keys(data).length === 0) {
      setInlineAddRow(false)
      return
    }
    try {
      await createRecord({ variables: { data } })
      setInlineAddRow(false)
      setInlineValues({})
      refetch()
      toast.success(t('create_success') || 'Created successfully')
    } catch (err) {
      console.error('Inline create failed:', err)
      toast.error(t('create_failed') || 'Failed to create')
    }
  }

  // Get field defs from metadata
  const fieldDefs = objectMeta?.fields?.edges?.map(
    (e: { node: { name: string; label: string; type: string; options?: Record<string, unknown> } }) => e.node,
  ) || [] as { name: string; label: string; type: string; options?: Record<string, unknown> }[]

  // Build field type map, options, and relation targets from metadata (memoized)
  const { fieldTypeMap, fieldOptionsMap, relationTargetMap } = useMemo(() => {
    const ftMap: Record<string, string> = {}
    const foMap: Record<string, string[]> = {}
    const rtMap: Record<string, RelationTarget> = {}
    for (const f of fieldDefs) {
      const snakeKey = camelToSnake(f.name)
      ftMap[snakeKey] = f.type
      ftMap[f.name] = f.type
      if (f.type === 'SELECT' && f.options && Array.isArray((f.options as Record<string, unknown>).values)) {
        foMap[snakeKey] = (f.options as Record<string, string[]>).values
        foMap[f.name] = (f.options as Record<string, string[]>).values
      }
      if (f.type === 'RELATION' && f.relationDefinition?.targetObject) {
        const tgt = f.relationDefinition.targetObject
        const rt: RelationTarget = {
          singular: tgt.nameSingular,
          plural: tgt.namePlural,
          labelField: tgt.labelField || 'name',
        }
        rtMap[snakeKey] = rt
        rtMap[f.name] = rt
      }
    }
    return { fieldTypeMap: ftMap, fieldOptionsMap: foMap, relationTargetMap: rtMap }
  }, [fieldDefs])

  const createFields = fieldDefs
    .filter((f: { name: string; type: string }) =>
      f.name !== 'id' &&
      f.name !== 'createdAt' &&
      f.name !== 'updatedAt' &&
      f.name !== 'deletedAt',
    )
    .map((f: { name: string; label: string; type: string; options?: Record<string, unknown>; relationDefinition?: Record<string, unknown> }) => {
      const snakeKey = camelToSnake(f.name)
      return {
        name: f.name,
        label: f.label,
        type: f.type,
        options: fieldOptionsMap[snakeKey] || fieldOptionsMap[f.name],
        relationTarget: relationTargetMap[snakeKey] || relationTargetMap[f.name],
      }
    })

  // Column resize handlers
  const handleResizeStart = useCallback((col: string, e: React.MouseEvent) => {
    e.preventDefault()
    e.stopPropagation()
    resizingCol.current = col
    resizeStartX.current = e.clientX
    resizeStartW.current = columnWidths[col] || 150

    const handleMouseMove = (ev: MouseEvent) => {
      if (!resizingCol.current) return
      const diff = ev.clientX - resizeStartX.current
      const newWidth = Math.max(60, resizeStartW.current + diff)
      setColumnWidths(prev => ({ ...prev, [resizingCol.current!]: newWidth }))
    }

    const handleMouseUp = () => {
      resizingCol.current = null
      document.removeEventListener('mousemove', handleMouseMove)
      document.removeEventListener('mouseup', handleMouseUp)
    }

    document.addEventListener('mousemove', handleMouseMove)
    document.addEventListener('mouseup', handleMouseUp)
  }, [columnWidths])

  // Compute footer aggregations
  const visibleCols = columns.slice(0, 8)
  const aggregations = useMemo(() => {
    const aggs: Record<string, string> = {}
    for (const col of visibleCols) {
      const ft = (fieldTypeMap[col] || 'TEXT').toUpperCase()
      if (['NUMBER', 'CURRENCY', 'INTEGER', 'PERCENT', 'RATING'].includes(ft)) {
        let sum = 0
        for (const rec of records) {
          const v = rec[col]
          if (v !== null && v !== undefined) sum += Number(v) || 0
        }
        const prefix = ft === 'CURRENCY' ? '$' : ''
        const suffix = ft === 'PERCENT' ? '%' : ''
        aggs[col] = `Sum: ${prefix}${sum.toLocaleString()}${suffix}`
      } else if (ft === 'TEXT' || ft === 'EMAIL' || ft === 'PHONE' || ft === 'LINK' || ft === 'SELECT') {
        const uniq = new Set(records.map(r => String(r[col] ?? '')).filter(Boolean))
        aggs[col] = `Unique: ${uniq.size}`
      }
    }
    return aggs
  }, [records, visibleCols, fieldTypeMap])

  return (
    <div className="record-list">
      <div className="record-list-header">
        <div>
          <h2>{objectMeta ? translateObject(objectMeta.namePlural, objectMeta.labelPlural, t) : capitalize(plural || '')}</h2>
          <span className="record-count">{totalCount} {t('record')}{totalCount !== 1 ? 's' : ''}</span>
        </div>
        <div className="record-list-actions">
          {stageField && (
            <div className="view-toggle">
              <button
                className={`btn btn-ghost btn-sm${viewMode === 'table' ? ' active' : ''}`}
                onClick={() => setViewMode('table')}
                title={t('table_view')}
              >
                <IconLayoutList size={16} stroke={1.5} />
              </button>
              <button
                className={`btn btn-ghost btn-sm${viewMode === 'kanban' ? ' active' : ''}`}
                onClick={() => setViewMode('kanban')}
                title={t('kanban_view')}
              >
                <IconLayoutKanban size={16} stroke={1.5} />
              </button>
            </div>
          )}
          {canCreate && (
            <button className="btn btn-primary" onClick={() => setShowCreate(true)}>
              {t('new')}
            </button>
          )}
        </div>
      </div>

      {columns.length > 0 && (
        <FilterBar
          columns={columns}
          filters={filters}
          sort={sort}
          onFiltersChange={setFilters}
          onSortChange={setSort}
        />
      )}

      {showCreate && (
        <div className="modal-overlay" onClick={() => setShowCreate(false)}>
          <div className="modal" onClick={e => e.stopPropagation()}>
            <h3>Create {objectMeta?.labelSingular || capitalize(singular)}</h3>
            <RecordForm
              fields={createFields.length > 0 ? createFields : [{ name: 'name', label: 'Name' }]}
              values={{}}
              onSubmit={handleCreate}
              onCancel={() => setShowCreate(false)}
              submitLabel={t('create')}
            />
          </div>
        </div>
      )}

      {loading && <div className="page-loading">{t('loading')}</div>}
      {error && <div className="error-msg">{error.message}</div>}

      {!loading && records.length === 0 && !inlineAddRow && (
        <div className="empty-state">
          <IconTable size={48} stroke={1} style={{ color: 'var(--text-light)', marginBottom: 12 }} />
          <div className="empty-state-title">
            {t('no_records_title') || `No ${objectMeta?.labelPlural || capitalize(plural || '')} yet`}
          </div>
          <div className="empty-state-subtitle">
            {t('no_records_subtitle') || `Create your first ${objectMeta?.labelSingular || singular} to get started`}
          </div>
          {canCreate && (
            <button className="btn btn-primary" style={{ marginTop: 16 }} onClick={() => setShowCreate(true)}>
              <IconPlus size={16} stroke={2} style={{ marginRight: 4 }} />
              {t('new')} {objectMeta?.labelSingular || capitalize(singular)}
            </button>
          )}
        </div>
      )}

      {records.length > 0 && viewMode === 'kanban' && stageField && (
        <KanbanBoard records={records} stageField={stageField} singular={singular} onStageChange={handleStageChange} onUndo={handleUndo} />
      )}

      {(records.length > 0 || inlineAddRow) && viewMode === 'table' && (
        <div style={{ display: 'flex', flex: 1, minHeight: 0 }}>
          <div className="table-wrap" style={{ flex: 1, minWidth: 0 }}>
            <table>
              <thead>
                <tr>
                  <th style={{ width: 32 }}></th>
                  <th style={{ width: 24, padding: '4px 2px' }}></th>
                  {visibleCols.map(col => (
                    <th
                      key={col}
                      draggable
                      onDragStart={() => setDragCol(col)}
                      onDragOver={e => e.preventDefault()}
                      onDrop={() => {
                        if (dragCol && dragCol !== col) {
                          const current = columnOrder || defaultColumns
                          const fromIdx = current.indexOf(dragCol)
                          const toIdx = current.indexOf(col)
                          const newOrder = [...current]
                          newOrder.splice(fromIdx, 1)
                          newOrder.splice(toIdx, 0, dragCol)
                          setColumnOrder(newOrder)
                        }
                        setDragCol(null)
                      }}
                      onDragEnd={() => setDragCol(null)}
                      onClick={() => setSort(sort?.field === col ? null : { field: col, direction: 'AscNullsLast' })}
                      style={{
                        cursor: 'grab',
                        userSelect: 'none',
                        opacity: dragCol === col ? 0.4 : 1,
                        position: 'relative',
                        width: columnWidths[col] ? columnWidths[col] : undefined,
                        minWidth: columnWidths[col] ? columnWidths[col] : undefined,
                      }}
                    >
                      {translateField(col, t)}
                      {sort?.field === col && <span style={{ marginLeft: 4, fontSize: 10 }}>{sort.direction.startsWith('Asc') ? '\u2191' : '\u2193'}</span>}
                      <div
                        className="resize-handle"
                        onMouseDown={(e) => handleResizeStart(col, e)}
                        onClick={e => e.stopPropagation()}
                      />
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {records.map((rec) => (
                  <tr
                    key={rec.id as string}
                    className={`clickable-row${selectedRecordId === rec.id ? ' selected' : ''}`}
                  >
                    <td style={{ width: 32 }} onClick={() => setSelectedRecordId(rec.id as string)}>
                      <input type="checkbox" style={{ opacity: 0.3 }} onClick={e => e.stopPropagation()} />
                    </td>
                    <td style={{ width: 24, padding: '4px 2px' }}>
                      <ProcessBadge recordId={rec.id as string} objectName={singular} />
                    </td>
                    {visibleCols.map(col => (
                      <td
                        key={col}
                        style={{ width: columnWidths[col] || undefined, minWidth: columnWidths[col] || undefined }}
                        onClick={() => setSelectedRecordId(rec.id as string)}
                      >
                        <EditableCell
                          value={rec[col]}
                          fieldType={fieldTypeMap[col] || 'TEXT'}
                          fieldName={col}
                          options={fieldOptionsMap[col]}
                          relationTarget={relationTargetMap[col]}
                          onSave={canEdit ? (val) => handleCellSave(rec.id as string, col, String(val ?? '')) : () => {}}
                        />
                      </td>
                    ))}
                  </tr>
                ))}

                {/* Inline add row */}
                {inlineAddRow && (
                  <tr className="inline-add-row">
                    <td style={{ width: 32 }}></td>
                    {visibleCols.map((col, idx) => (
                      <td key={col} style={{ width: columnWidths[col] || undefined }}>
                        <EditableCell
                          value={inlineValues[col] || ''}
                          fieldType={fieldTypeMap[col] || 'TEXT'}
                          fieldName={col}
                          options={fieldOptionsMap[col]}
                          relationTarget={relationTargetMap[col]}
                          forceEdit={idx === 0}
                          onSave={(val) => {
                            setInlineValues(prev => ({ ...prev, [col]: String(val ?? '') }))
                          }}
                          onEditDone={idx === 0 ? handleInlineCreate : undefined}
                        />
                      </td>
                    ))}
                  </tr>
                )}

                {canCreate && (
                  <tr className="add-row" onClick={() => {
                    setInlineAddRow(true)
                    setInlineValues({})
                  }}>
                    <td colSpan={visibleCols.length + 1} style={{ color: 'var(--text-light)', fontSize: 12, cursor: 'pointer' }}>
                      {t('add_new')}
                    </td>
                  </tr>
                )}
              </tbody>
            </table>

            {/* Footer aggregations */}
            <div className="table-aggregation">
              <span style={{ color: 'var(--text-light)', fontSize: 12 }}>{t('count_all')} <strong>{totalCount}</strong></span>
              {visibleCols.map(col => aggregations[col] ? (
                <span key={col} style={{ color: 'var(--text-light)', fontSize: 11 }}>
                  {translateField(col, t)}: {aggregations[col]}
                </span>
              ) : null)}
            </div>
          </div>

          {selectedRecordId && (
            <SidePanel
              singular={singular}
              recordId={selectedRecordId}
              onClose={() => setSelectedRecordId(null)}
              onRecordUpdated={() => refetch()}
            />
          )}
        </div>
      )}
    </div>
  )
}

