import { useNavigate } from 'react-router-dom'
import { gql } from '@apollo/client'
import { useQuery } from '@apollo/client/react'
import { metaClient } from '../graphql/client'
import { useLocale } from '../hooks/useLocale'
import {
  IconUser,
  IconBuildingSkyscraper,
  IconTargetArrow,
  IconCheckbox,
  IconNotes,
  IconDatabase,
  IconUsers,
  IconBuilding,
  IconCalendarOff,
  IconClock,
  IconCash,
  IconBriefcase,
  IconLayoutList,
  IconFlag,
  IconSubtask,
  IconClockHour4,
  IconAlertTriangle,
  IconUsersGroup,
  IconGitPullRequest,
  IconFileInvoice,
  IconCreditCard,
  IconReceipt,
  IconBuildingBank,
  IconChartPie,
  IconPackage,
  IconBuildingWarehouse,
  IconArrowsExchange,
  IconShoppingCart,
  IconTruck,
  IconFileText,
  IconFolder,
  IconCircleCheck,
  IconTemplate,
  IconTicket,
  IconBook,
  IconStar,
  IconBuildingStore,
  IconFileCheck,
  IconFileSearch,
  IconSpeakerphone,
  IconUserPlus,
  IconMail,
  IconTrendingUp,
} from '@tabler/icons-react'

const ICON_MAP: Record<string, React.ComponentType<{ size?: number; stroke?: number }>> = {
  IconUser, IconBuildingSkyscraper, IconTargetArrow, IconCheckbox, IconNotes,
  IconUsers, IconBuilding, IconCalendarOff, IconClock, IconCash,
  IconBriefcase, IconLayoutList, IconFlag, IconSubtask, IconClockHour4,
  IconAlertTriangle, IconUsersGroup, IconGitPullRequest,
  IconFileInvoice, IconCreditCard, IconReceipt, IconBuildingBank, IconChartPie,
  IconPackage, IconBuildingWarehouse, IconArrowsExchange, IconShoppingCart, IconTruck,
  IconFileText, IconFolder, IconCircleCheck, IconTemplate,
  IconTicket, IconBook, IconStar,
  IconBuildingStore, IconFileCheck, IconFileSearch,
  IconSpeakerphone, IconUserPlus, IconMail, IconTrendingUp,
  // Aliases for manifest icon names that don't exist in this Tabler version
  IconFileSignature: IconFileCheck,
  IconFileQuestion: IconFileSearch,
}

const OBJECTS_QUERY = gql`
  query {
    objects {
      totalCount
      edges {
        node {
          id
          nameSingular
          namePlural
          labelSingular
          labelPlural
          icon
          moduleName
        }
      }
    }
  }
`

interface ObjectNode {
  id: string
  nameSingular: string
  namePlural: string
  labelSingular: string
  labelPlural: string
  icon: string | null
  moduleName: string | null
}

function ObjectIcon({ name, size = 24 }: { name: string | null; size?: number }) {
  const Icon = name ? ICON_MAP[name] : null
  if (Icon) return <Icon size={size} stroke={1.5} />
  return <IconDatabase size={size} stroke={1.5} />
}

export default function CrmDashboard() {
  const navigate = useNavigate()
  const { t } = useLocale()
  const { data, loading, error } = useQuery(OBJECTS_QUERY, { client: metaClient })

  if (loading) return <div className="page-loading">{t('loading')}</div>
  if (error) return <div className="error-msg">{t('metadata_load_error')}: {error.message}</div>

  const objects: ObjectNode[] = (data?.objects?.edges || []).map(
    (e: { node: ObjectNode }) => e.node,
  )

  return (
    <div className="dashboard">
      <h2>{t('dashboard')}</h2>
      <p className="dashboard-subtitle">{objects.length} {t('object_types_available')}</p>
      <div className="card-grid">
        {objects.map(obj => (
          <div
            key={obj.id}
            className="object-card"
            onClick={() => navigate(`/objects/${obj.namePlural}`)}
          >
            <div className="object-card-icon">
              <ObjectIcon name={obj.icon} />
            </div>
            <div className="object-card-body">
              <h3>{obj.labelPlural}</h3>
              <span className="object-card-module">{obj.moduleName || 'core'}</span>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
