import { useTranslation } from 'react-i18next'
import { useNavigate, useParams } from 'react-router-dom'
import { toUser } from '@/shared/config'
import { Page } from '@/shared/ui'
import { useOwnListingAudience } from '../api/listings.queries'
import { AudienceView } from '../components/AudienceView'

/** Egasi özining eʼlonida: necta odam kördi, kimlar kördi, kimlar boğlandi. Boşqalarning eʼloni uçun server ruxsat bermaydi. */
export default function ListingAudiencePage() {
  const { t } = useTranslation()
  const { id = '' } = useParams()
  const navigate = useNavigate()
  const audience = useOwnListingAudience(id)
  return (
    <Page title={t('admin.audience.title')}>
      <AudienceView audience={audience} onPerson={(p) => navigate(toUser(p.profile_id))} />
    </Page>
  )
}
