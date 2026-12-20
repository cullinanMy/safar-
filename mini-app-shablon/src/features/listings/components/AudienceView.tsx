import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { UseQueryResult } from '@tanstack/react-query'
import { ChevronRight, Eye, Phone } from 'lucide-react'
import { useErrorMessage } from '@/shared/hooks'
import { Chip, ChipRow, ErrorState, Spinner } from '@/shared/ui'
import type { AudiencePerson, ListingAudience } from '../model/types'
import a from './AudienceView.module.css'

// "20.12 14:15" — Intl'ning uz formati ba'zan "12-20" beradi, shuning uçun qölda
const pad = (n: number) => String(n).padStart(2, '0')
const when = (iso: string) => {
  const d = new Date(iso)
  return `${pad(d.getDate())}.${pad(d.getMonth() + 1)} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

/** Körganlar / bogʻlanganlar ro'yxati — sheet va eʼlon içidan oçiladigan sahifa uçun bitta. Ismni bossa — foydalanuvçi sahifasi. */
export function AudienceView({ audience, onPerson }: { audience: UseQueryResult<ListingAudience>; onPerson: (p: AudiencePerson) => void }) {
  const { t } = useTranslation()
  const errorText = useErrorMessage()
  const [tab, setTab] = useState<'viewers' | 'contacts'>('viewers')
  const data = audience.data
  const items = data ? data[tab] : []

  return (
    <>
      {audience.isPending ? (
        <Spinner size={22} />
      ) : audience.isError ? (
        <ErrorState message={errorText(audience.error)} onRetry={() => void audience.refetch()} />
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
                    <button type="button" className={a.person} onClick={() => onPerson(p)}>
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
