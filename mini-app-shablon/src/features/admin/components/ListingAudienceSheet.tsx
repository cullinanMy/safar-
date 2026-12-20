import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router-dom'
import { AudienceView } from '@/features/listings'
import { toAdminUser } from '@/shared/config'
import { Sheet } from '@/shared/ui'
import { useListingAudience } from '../api/admin'

interface Props {
  /** null — yopiq */
  listingId: string | null
  onClose: () => void
}

/** Admin: eʼlonni kim oçib kördi va kim qoʻngʻiroq/yoziş tugmasini bosdi (admin panel ro'yxatidan). */
export function ListingAudienceSheet({ listingId, onClose }: Props) {
  const { t } = useTranslation()
  return (
    <Sheet open={listingId !== null} onClose={onClose} title={t('admin.audience.title')}>
      {listingId && <AdminListingAudience listingId={listingId} onLeave={onClose} />}
    </Sheet>
  )
}

/** Admin varianti: maʼlumot admin API'dan, ismni bossa — foydalanuvçining admin sahifasi. */
export function AdminListingAudience({ listingId, onLeave }: { listingId: string; onLeave?: () => void }) {
  const navigate = useNavigate()
  const audience = useListingAudience(listingId)
  return (
    <AudienceView
      audience={audience}
      onPerson={(p) => {
        onLeave?.()
        navigate(toAdminUser(p.profile_id))
      }}
    />
  )
}
