import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router-dom'
import { BadgeCheck, Car, ExternalLink, ListChecks, MessageCircle, Send, ShieldAlert, Star, UserRound } from 'lucide-react'
import { useMeQuery } from '@/features/profile'
import { carName, env, toAdminUser, toListing, toUser } from '@/shared/config'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { openTelegramLink, showAlert } from '@/shared/lib/telegram'
import { Avatar, Button, EmptyState, ErrorState, Page, PageLoader, Section } from '@/shared/ui'
import { cn, formatDate, formatNumber, formatPhone, phoneHref } from '@/shared/utils'
import { useAdminUser, useInboxMention } from '../api/admin'
import type { AdminUserRating, PersonRef } from '../model/types'
import { BlockControls } from '../components/BlockControls'
import { MessageUserSheet } from '../components/MessageUserSheet'
import s from '../components/admin.module.css'
import x from './AdminUserPage.module.css'

const when = (iso: string) => formatDate(iso, { day: '2-digit', month: '2-digit', year: '2-digit', hour: '2-digit', minute: '2-digit' })
const day = (iso: string) => formatDate(iso, { day: '2-digit', month: '2-digit', year: 'numeric' })

function Tile({ value, label, accent = false, danger = false }: { value: number | string; label: string; accent?: boolean; danger?: boolean }) {
  return (
    <div className={cn(s.tile, accent && s.tileAccent, danger && x.tileDanger)}>
      <span className={s.tileValue}>{typeof value === 'number' ? formatNumber(value) : value}</span>
      <span className={s.tileLabel}>{label}</span>
    </div>
  )
}

function Person({ p }: { p: PersonRef }) {
  const role = p.role === 'driver' ? '🚕 ' : p.role === 'passenger' ? '🙋 ' : ''
  return (
    <Link to={toAdminUser(p.id)} className={x.person}>
      {role}
      {p.first_name || `ID ${p.telegram_id}`}
      {p.username && <span className={x.personMeta}> @{p.username}</span>}
    </Link>
  )
}

function Stars({ n }: { n: number }) {
  return (
    <span className={cn(x.stars, n <= 2 && x.starsLow)} aria-label={`${n}/5`}>
      {'★'.repeat(n)}
      <span className={x.starsOff}>{'★'.repeat(5 - n)}</span>
    </span>
  )
}

/** Admin: bitta foydalanuvchi — profil, sanoqlar, kim baho bergan, e'lonlari, unga qarshi shikoyatlar. */
export default function AdminUserPage() {
  const { t } = useTranslation()
  const { id = '' } = useParams()
  const errorText = useErrorMessage()
  const haptic = useHaptic()
  const me = useMeQuery()
  const q = useAdminUser(id)
  const [writing, setWriting] = useState(false)
  const mention = useInboxMention()

  if (me.isPending) return <PageLoader />
  if (me.isError) return <ErrorState message={errorText(me.error)} onRetry={me.refetch} />
  if (!me.data.is_admin) {
    return (
      <Page title={t('admin.title')}>
        <EmptyState message={t('apiErrors.admin_only')} />
      </Page>
    )
  }
  if (q.isPending) return <PageLoader />
  if (q.isError) return <ErrorState message={errorText(q.error)} onRetry={q.refetch} />

  const { user: u, stats: st, inviter, ratings, listings, reports } = q.data
  const name = [u.first_name, u.last_name].filter(Boolean).join(' ') || `ID ${u.telegram_id}`
  // username bo'lsa — t.me/<username>; bo'lmasa raqam bo'yicha t.me/+998...; ikkalasi ham bo'lmasa — tg://user?id= (ID bo'yicha)
  // username bo'lsa — to'g'ridan-to'g'ri t.me/<username>. Bo'lmasa telefon/ID havolalari ko'pincha ochilmaydi
  // (Telegram maxfiyligi), shuning uchun bot sizga shu odamning ismini havola qilib yuboradi — u ochiladi.
  const openTelegram = () => {
    if (u.username) {
      openTelegramLink(`https://t.me/${u.username}`)
      return
    }
    mention.mutate(
      { telegramId: u.telegram_id, name },
      {
        onSuccess: () => {
          haptic.success()
          void showAlert(t('admin.user.mentionSent')).then(() => {
            if (env.BOT_USERNAME) openTelegramLink(`https://t.me/${env.BOT_USERNAME}`)
          })
        },
        onError: (e) => void showAlert(errorText(e)),
      },
    )
  }
  const car = [carName(u.car_brand), u.car_model].filter(Boolean).join(' · ')
  const tagRole = u.role === 'passenger' ? 'passenger' : 'driver'
  const tagText = (tag: string) => t(`ratingTags.${tagRole}.${tag}` as 'ratingTags.driver.on_time', { defaultValue: tag })
  const region = (code: string) => t(`regions.${code}` as 'regions.toshkent_sh', { defaultValue: code })
  const route = (r: AdminUserRating) => (r.from_region ? `${region(r.from_region)} → ${region(r.to_region)}` : t('admin.user.listingGone'))

  return (
    <Page title={t('admin.user.title')}>
      <div className={s.stack}>
        <div className={x.head}>
          <Avatar src={u.avatar_url} icon={u.role === 'driver' ? Car : UserRound} size={72} accent />
          <div className={x.headBody}>
            <span className={x.name}>{name}</span>
            <div className={x.badges}>
              <span className={s.badge}>
                {u.role === 'driver' ? t('admin.users.driver') : u.role === 'passenger' ? t('admin.users.passenger') : t('admin.users.noRole')}
              </span>
              {u.is_admin && <span className={cn(s.badge, s.badgeAccent)}>{t('admin.users.admin')}</span>}
              {u.verified && (
                <span className={cn(s.badge, s.badgeAccent)}>
                  <BadgeCheck size={13} /> {t('verify.badgeShort')}
                </span>
              )}
              {u.blocked && <span className={cn(s.badge, s.badgeDanger)}>{t('admin.users.blocked')}</span>}
            </div>
          </div>
        </div>

        <div className={s.row}>
          <div className={x.facts}>
            {u.username && (
              <span>
                @{u.username}
                <a href={`https://t.me/${u.username}`} target="_blank" rel="noreferrer" className={x.ext} aria-label="Telegram">
                  <ExternalLink size={13} />
                </a>
              </span>
            )}
            {u.phone && <a href={phoneHref(u.phone)}>{formatPhone(u.phone)}</a>}
            <span>Telegram ID {u.telegram_id}</span>
            {u.gender && <span>{u.gender === 'female' ? t('gender.female') : t('gender.male')}</span>}
            {car && <span>🚗 {car}</span>}
            {u.language_code && <span>🌐 {u.language_code}</span>}
            <span>{t('admin.user.since', { date: day(u.created_at) })}</span>
            {inviter && (
              <span>
                {t('admin.user.invitedBy')}: <Person p={inviter} />
              </span>
            )}
          </div>
          {u.blocked && u.blocked_reason && (
            <div className={s.reason}>
              <ShieldAlert size={16} /> {u.blocked_reason}
              {u.blocked_at && <span className={x.personMeta}> · {when(u.blocked_at)}</span>}
            </div>
          )}
          {/* Aloqa: bot nomidan (har doim) yoki o'z akkauntingizdan Telegram'da (username yoki raqam bo'lsa) */}
          <div className={x.contact}>
            <Button
              block
              onClick={() => {
                haptic.impact('light')
                setWriting(true)
              }}
            >
              <MessageCircle size={18} /> {t('admin.user.messageBot')}
            </Button>
            {u.telegram_id > 0 && (
              <Button
                variant="secondary"
                block
                loading={mention.isPending}
                onClick={() => {
                  haptic.impact('light')
                  openTelegram()
                }}
              >
                <Send size={18} /> {t('admin.user.openTelegram')}
              </Button>
            )}
          </div>
          <div className={x.links}>
            <Link to={toUser(u.id)}>
              <Button variant="secondary">{t('admin.user.publicPage')}</Button>
            </Link>
          </div>
          <BlockControls user={u} />
        </div>

        <div className={s.grid}>
          <Tile accent value={st.rating_count ? st.rating.toFixed(1) : '—'} label={t('admin.user.rating', { n: st.rating_count })} />
          <Tile accent value={st.listings_total} label={t('admin.user.listingsTotal', { active: st.listings_active })} />
          <Tile value={st.found_via_safar} label={t('admin.user.found')} />
          <Tile value={st.contacts_received} label={t('admin.user.contactsReceived')} />
          <Tile value={st.contacts_made} label={t('admin.user.contactsMade')} />
          <Tile value={st.ratings_given} label={t('admin.user.ratingsGiven')} />
          <Tile danger={st.no_shows > 0} value={st.no_shows} label={t('admin.user.noShows')} />
          <Tile danger={st.reports_against > 0} value={st.reports_against} label={t('admin.user.reportsAgainst')} />
          <Tile value={st.reports_by} label={t('admin.user.reportsBy')} />
          <Tile value={st.invited} label={t('admin.user.invited')} />
          <Tile value={st.shares} label={t('admin.user.shares')} />
          <Tile value={st.messages} label={t('admin.user.messages')} />
        </div>

        <Section icon={Star} title={t('admin.user.ratingsTitle', { n: st.rating_count })}>
          {ratings.length === 0 ? (
            <p className={s.total}>{t('admin.user.noRatings')}</p>
          ) : (
            <ul className={x.list}>
              {ratings.map((r) => (
                <li key={r.id} className={x.item}>
                  <div className={x.itemHead}>
                    <Stars n={r.stars} />
                    <span className={x.time}>{when(r.created_at)}</span>
                  </div>
                  <div className={x.itemLine}>
                    <Person p={r.from} />
                    <span className={x.personMeta}>
                      {' · '}
                      {route(r)}
                      {r.departs_at && `, ${day(r.departs_at)}`}
                    </span>
                  </div>
                  {r.tags.length > 0 && (
                    <div className={x.tags}>
                      {r.tags.map((tag) => (
                        <span key={tag} className={cn(x.tag, r.stars <= 3 && x.tagBad)}>
                          {tagText(tag)}
                        </span>
                      ))}
                    </div>
                  )}
                  {r.comment && <p className={x.comment}>{r.comment}</p>}
                </li>
              ))}
            </ul>
          )}
        </Section>

        <Section icon={ShieldAlert} title={t('admin.user.reportsTitle', { n: st.reports_against })}>
          {reports.length === 0 ? (
            <p className={s.total}>{t('admin.user.noReports')}</p>
          ) : (
            <ul className={x.list}>
              {reports.map((r) => (
                <li key={r.id} className={x.item}>
                  <div className={x.itemHead}>
                    <span className={x.reason}>{t(`report.reason_${r.reason}`)}</span>
                    <span className={cn(s.badge, r.status === 'open' && s.badgeDanger)}>
                      {t(r.status === 'open' ? 'admin.reports.open' : 'admin.reports.resolved')}
                    </span>
                    <span className={x.time}>{when(r.created_at)}</span>
                  </div>
                  <div className={x.itemLine}>
                    <span className={x.personMeta}>{t('admin.user.reporter')}: </span>
                    <Person p={r.reporter} />
                  </div>
                  {r.comment && <p className={x.comment}>{r.comment}</p>}
                </li>
              ))}
            </ul>
          )}
        </Section>

        <Section icon={ListChecks} title={t('admin.user.listingsTitle', { n: st.listings_total })}>
          {listings.length === 0 ? (
            <p className={s.total}>{t('admin.user.noListings')}</p>
          ) : (
            <ul className={x.list}>
              {listings.map((l) => (
                <li key={l.id} className={x.item}>
                  <Link to={toListing(l.id)} className={x.listingLink}>
                    <div className={x.itemHead}>
                      <span className={x.reason}>
                        {l.kind === 'offer' ? '🚕' : '🙋'} {region(l.from_region)} → {region(l.to_region)}
                      </span>
                      <span className={cn(s.badge, l.status === 'active' && s.badgeAccent)}>
                        {l.status === 'active'
                          ? t('admin.listings.active')
                          : l.close_reason
                            ? t(`found.reason_${l.close_reason}` as 'found.reason_admin', { defaultValue: t('admin.listings.closed') })
                            : t('admin.listings.closed')}
                      </span>
                    </div>
                    <div className={x.personMeta}>
                      {when(l.departs_at)} · {t('admin.user.seats', { n: l.seats })}
                      {l.price > 0 && ` · ${formatNumber(l.price)} ${t('listings.currency')}`}
                    </div>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </Section>
      </div>
      <MessageUserSheet open={writing} onClose={() => setWriting(false)} telegramId={u.telegram_id} name={name} />
    </Page>
  )
}
