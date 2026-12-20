import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router-dom'
import { useMeQuery } from '@/features/profile'
import { useErrorMessage } from '@/shared/hooks'
import { EmptyState, ErrorState, Page, PageLoader } from '@/shared/ui'
import { AdminListingAudience } from '../components/ListingAudienceSheet'

/** Admin eʼlon içidan «Kim kördi» ni bosganda: kim oçib kördi va kim boğlandi. */
export default function AdminListingAudiencePage() {
  const { t } = useTranslation()
  const { id = '' } = useParams()
  const errorText = useErrorMessage()
  const me = useMeQuery()

  if (me.isPending) return <PageLoader />
  if (me.isError) return <ErrorState message={errorText(me.error)} onRetry={me.refetch} />
  if (!me.data.is_admin) {
    return (
      <Page title={t('admin.title')}>
        <EmptyState message={t('apiErrors.admin_only')} />
      </Page>
    )
  }
  return (
    <Page title={t('admin.audience.title')}>
      <AdminListingAudience listingId={id} />
    </Page>
  )
}
