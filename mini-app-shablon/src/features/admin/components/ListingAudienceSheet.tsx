import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router-dom'
import { ChevronRight, Eye, Phone } from 'lucide-react'
import { toAdminUser } from '@/shared/config'
import { useErrorMessage } from '@/shared/hooks'
import { Chip, ChipRow, ErrorState, Sheet, Spinner } from '@/shared/ui'
import { useListingAudience } from '../api/admin'
import type { AudiencePerson } from '../model/types'
import a from './ListingAudienceSheet.module.css'

// "20.12 14:15" — Intl'ning uz formati ba'zan "12-20" beradi, shuning uçun qölda
const pad = (n: number) => String(n).padStart(2, '0')
const when = (iso: string) => {
  const d = new Date(iso)
  return `${pad(d.getDate())}.${pad(d.getMonth() + 1)} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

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
      {listingId && <ListingAudienceView listingId={listingId} onLeave={onClose} />}
    </Sheet>
  )
}

/** Körganlar / bogʻlanganlar ro'yxati — sheet va eʼlon içidan oçiladigan sahifa uçun bitta. Ismni bossa — foydalanuvçi sahifasi. */
export function ListingAudienceView({ listingId, onLeave }: { listingId: string; onLeave?: () => void }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const errorText = useErrorMessage()
  const audience = useListingAudience(listingId)
  const [tab, setTab] = useState<'viewers' | 'contacts'>('viewers')
  const data = audience.data
  const items = data ? data[tab] : []

  const open = (p: AudiencePerson) => {
    onLeave?.()
    navigate(toAdminUser(p.profile_id))
  }

  return (
    <>
      {audience.isPending ? (
        <Spinner size={22} />
      ) : audience.isError ? (
        <ErrorState message={errorText(audience.error)} onRetry={audience.refetch} />
      ) : (
        data && (
          <>
            <p className={a.summary}>{t('admin.audience.summary', { viewers: data.viewers_total, opens: data.opens, contacts: data.contacts_total })}</p>
            <ChipRow>
              <Chip active={tab === 'viewers'} onClick={() => setTab('viewers')}>
                <Eye size={16} /> {t('admin.audience.viewers', { count: data.viewers_total })}
              </Chip>
              <Chip active={tab === 'contacts'} onClick={() => setTab('contacts')}>
                <Phone size={16} /> {t('admin.audience.contacts', { count: data.contacts_total })}
              </Chip>
            </ChipRow>
            {items.length === 0 ? (
              <p className={a.empty}>{t(tab === 'viewers' ? 'admin.audience.noViewers' : 'admin.audience.noContacts')}</p>
            ) : (
              <ul className={a.list}>
                {items.map((p) => (
                  <li key={p.profile_id}>
                    <button type="button" className={a.person} onClick={() => open(p)}>
                      <span className={a.who}>
                        <span className={a.name}>{[p.first_name, p.last_name].filter(Boolean).join(' ') || '—'}</span>
                        <span className={a.meta}>{p.username ? `@${p.username}` : `ID ${p.telegram_id}`}</span>
                      </span>
                      <span className={a.when}>
                        {when(p.at)}
                        {tab === 'viewers' && p.count > 1 && <span className={a.count}>×{p.count}</span>}
                      </span>
                      <ChevronRight size={18} className={a.chevron} />
                    </button>
                  </li>
                ))}
              </ul>
            )}
            <p className={a.hint}>{t(tab === 'viewers' ? 'admin.audience.viewersHint' : 'admin.audience.contactsHint')}</p>
          </>
        )
      )}
    </>
  )
}
