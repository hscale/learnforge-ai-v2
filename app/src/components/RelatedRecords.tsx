import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { gql } from '@apollo/client'
import { client, metaClient } from '../graphql/client'
import { IconLink } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'

interface Relation {
  fromSingular: string
  toSingular: string
  toPlural: string
  toLabelPlural: string
  fieldName: string
}

interface Props {
  singular: string
  recordId: string
}

const OBJECTS_QUERY = gql`
  query {
    objects {
      edges {
        node {
          nameSingular
          namePlural
          labelPlural
          fields {
            edges {
              node { id name label type relationDefinition }
            }
          }
        }
      }
    }
  }
`

export default function RelatedRecords({ singular, recordId }: Props) {
  const { t } = useLocale()
  const [relations, setRelations] = useState<Relation[]>([])
  const [relatedData, setRelatedData] = useState<Record<string, Record<string, unknown>[]>>({})
  const [loading, setLoading] = useState(true)
  const navigate = useNavigate()

  // Discover relations from metadata
  useEffect(() => {
    metaClient.query({ query: OBJECTS_QUERY }).then(({ data }) => {
      const objs = data?.objects?.edges?.map(
        (e: { node: Record<string, unknown> }) => e.node
      ) || []

      const found: Relation[] = []
      for (const obj of objs) {
        const fields = (obj.fields as { edges: { node: Record<string, unknown> }[] })?.edges || []
        for (const fe of fields) {
          const f = fe.node
          if (f.type === 'RELATION' && f.relationDefinition) {
            const relDef = f.relationDefinition as Record<string, unknown>
            const targetSingular = relDef.targetObjectMetadata
              ? (relDef.targetObjectMetadata as { nameSingular: string }).nameSingular
              : ''
            const sourceSingular = obj.nameSingular as string

            // If this object has a relation pointing TO our current record type
            if (targetSingular === singular && sourceSingular !== singular) {
              found.push({
                fromSingular: sourceSingular,
                toSingular: targetSingular,
                toPlural: obj.namePlural as string,
                toLabelPlural: obj.labelPlural as string,
                fieldName: f.name as string,
              })
            }
          }
        }
      }
      setRelations(found)
    }).catch(() => {})
  }, [singular])

  // Fetch related records
  useEffect(() => {
    if (relations.length === 0) {
      setLoading(false)
      return
    }

    const fetchAll = async () => {
      const results: Record<string, Record<string, unknown>[]> = {}
      for (const rel of relations) {
        try {
          const q = gql`
            query($filter: ${capitalize(rel.fromSingular)}FilterInput) {
              ${rel.fromSingular}(filter: $filter, first: 10) {
                edges { node }
              }
            }
          `
          const filterVar = { [rel.fieldName + 'Id']: { eq: recordId } }
          const { data } = await client.query({
            query: q,
            variables: { filter: filterVar },
            fetchPolicy: 'network-only',
          })
          const edges = data?.[rel.fromSingular]?.edges || []
          results[rel.toLabelPlural] = edges.map(
            (e: { node: Record<string, unknown> }) => ({
              ...e.node,
              _singular: rel.fromSingular,
            })
          )
        } catch {
          // Relation query failed, skip silently
          results[rel.toLabelPlural] = []
        }
      }
      setRelatedData(results)
      setLoading(false)
    }
    fetchAll()
  }, [relations, recordId])

  if (loading) return <div className="related-loading">{t('loading_relations')}</div>
  if (relations.length === 0) return null

  const nonEmpty = Object.entries(relatedData).filter(([, recs]) => recs.length > 0)
  if (nonEmpty.length === 0 && !loading) {
    return (
      <div className="related-records-panel">
        <h3><IconLink size={16} stroke={1.5} /> {t('related_records')}</h3>
        <div className="related-empty">{t('no_related_records')}</div>
      </div>
    )
  }

  return (
    <div className="related-records-panel">
      <h3><IconLink size={16} stroke={1.5} /> {t('related_records')}</h3>
      {nonEmpty.map(([label, recs]) => (
        <div key={label} className="related-section">
          <div className="related-section-title">{label} ({recs.length})</div>
          {recs.map(rec => (
            <div
              key={rec.id as string}
              className="related-item"
              onClick={() => navigate(`/object/${rec._singular}/${rec.id}`)}
            >
              <span className="related-item-name">
                {String(rec.name || rec.name_first_name || rec.title || rec.subject || rec.id)}
              </span>
            </div>
          ))}
        </div>
      ))}
    </div>
  )
}

function capitalize(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1)
}
