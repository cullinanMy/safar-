import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router-dom'
import { BadgeCheck, Car, ThumbsDown, ThumbsUp, UserRound } from 'lucide-react'
import { carName } from '@/shared/config'
import { useErrorMessage } from '@/shared/hooks'
import { Avatar, Card, ErrorState, Page, PageLoader, Section } from '@/shared/ui'
import { cn, formatDay, formatNumber } from '@/shared/utils'
import { usePublicProfile } from '../api/profile.queries'
import s from './PublicProfilePage.module.css'

/** Haydovchi/yo'lovchi sahifasi: rasm, mashina, reyting, belgilar. Telefon ko'rsatilmaydi. */
export default function PublicProfilePage() {
  const { id = '' } = useParams()
  const { t } = useTranslation()
  const errorText = useErrorMessage()
  const q = usePublicProfile(id)

  if (q.isPending) return <PageLoader />
  if (q.isError) return <ErrorState message={errorText(q.error)} onRetry={q.refetch} />
  const p = q.data
  const isDriver = p.role === 'driver'
  const role = isDriver ? 'driver' : 'passenger'
  const tagLabel = (tag: string) => t(`ratingTags.${role}.${tag}` as 'ratingTags.driver.on_time', { defaultValue: tag })
  const praise = p.tags.filter((x) => !x.complaint)
  const complaints = p.tags.filter((x) => x.complaint)
  const car = isDriver ? [carName(p.car_brand), p.car_model].filter(Boolean).join(' ') : ''

  return (
    <Page title={isDriver ? t('publicProfile.driver') : t('publicProfile.passenger')}>
      <Card className={s.head}>
        <Avatar src={p.avatar_url} icon={isDriver ? Car : UserRound} size={88} accent />
        <div className={s.headBody}>
          <span className={s.name}>
            {p.first_name}
            {p.verified && <BadgeCheck size={20} className={s.verified} aria-label={t('verify.badge')} />}
          </span>
          {p.verified && <span className={s.badge}>{t('verify.badge')}</span>}
          <span className={s.since}>{t('publicProfile.since', { date: formatDay(p.member_since, false) })}</span>
        </div>
      </Card>

      <div className={s.stats}>
        <div className={s.stat}>
          <span className={s.statValue}>{p.rating_count > 0 ? `★ ${p.rating.toFixed(1)}` : '—'}</span>
          <span className={s.statLabel}>{p.rating_count > 0 ? `${t('publicProfile.ratings')}: ${p.rating_count}` : t('publicProfile.noRating')}</span>
        </div>
        <div className={s.stat}>
          <span className={s.statValue}>{formatNumber(p.trips)}</span>
          <span className={s.statLabel}>{t('publicProfile.trips')}</span>
        </div>
      </div>

      {isDriver && (car || p.car_photos.length > 0) && (
        <Section icon={Car} title={t('publicProfile.car')}>
          {car && <p className={s.car}>{car}</p>}
          {p.car_photos.length > 0 && (
            <div className={s.photos}>
              {p.car_photos.map((url) => (
                <a key={url} href={url} target="_blank" rel="noreferrer" className={s.photo}>
                  <img src={url} alt="" loading="lazy" />
                </a>
              ))}
            </div>
          )}
        </Section>
      )}

      <Section icon={ThumbsUp} title={t('publicProfile.praise')}>
        {praise.length === 0 ? (
          <p className={s.empty}>{t('publicProfile.noTags')}</p>
        ) : (
          <div className={s.tags}>
            {praise.map((x) => (
              <span key={x.tag} className={s.tag}>
                {tagLabel(x.tag)} <b>{x.total}</b>
              </span>
            ))}
          </div>
        )}
      </Section>

      {complaints.length > 0 && (
        <Section icon={ThumbsDown} title={t('publicProfile.complaints')}>
          <div className={s.tags}>
            {complaints.map((x) => (
              <span key={x.tag} className={cn(s.tag, s.bad)}>
                {tagLabel(x.tag)} <b>{x.total}</b>
              </span>
            ))}
          </div>
        </Section>
      )}
    </Page>
  )
}
