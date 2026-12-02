import { useTranslation } from 'react-i18next'
import { env } from '@/shared/config'
import { openTelegramLink } from '@/shared/lib/telegram'
import { listingsApi } from '../api/listings.api'
import { describeDeparture, shortDate } from './departure'
import { districtName } from './districts'
import type { Listing } from './types'

/** Bot orqali e'lonni ochadigan havola: t.me/<bot>?start=l_<id> (bot "E'lonni ochish" tugmasini beradi). */
export function listingShareUrl(id: string): string {
  return env.BOT_USERNAME ? `https://t.me/${env.BOT_USERNAME}?start=l_${id}` : ''
}

/**
 * "Ulashish": Telegram'ning o'z oynasi (chat/guruh tanlanadi), tayyor matn + havola.
 * Bot username bo'lmasa (local) — `share` null, tugma ko'rsatilmaydi.
 */
export function useShareListing() {
  const { t, i18n } = useTranslation()

  const text = (l: Listing) => {
    const place = (region: string, district: string) => {
      const r = t(`regions.${region}` as 'regions.toshkent_sh')
      return district ? `${r} (${districtName(district, i18n.language)})` : r
    }
    const { time, label } = describeDeparture(l.departs_at)
    const date = shortDate(new Date(l.departs_at))
    const day =
      label.kind === 'today'
        ? `${t('listings.today')}, ${date}`
        : label.kind === 'tomorrow'
          ? `${t('listings.tomorrow')}, ${date}`
          : label.text
    const isOffer = l.kind === 'offer'
    const who = l.parcel ? `📦 ${t('listings.parcel')}` : `💺 ${t(isOffer ? 'share.seatsOffer' : 'share.seatsRequest', { count: l.seats })}`
    const price = l.price ? `${l.price.toLocaleString('ru-RU')} ${t('listings.currency')}` : t('listings.priceNegotiable')
    return [
      `${isOffer ? '🚕' : '🙋'} ${place(l.from_region, l.from_district)} → ${place(l.to_region, l.to_district)}`,
      `🗓 ${day} · ${time}`,
      `${who} · 💰 ${price}`,
      '',
      t(isOffer ? 'share.callOffer' : 'share.callRequest'),
    ].join('\n')
  }

  const share = (l: Listing) => {
    const url = listingShareUrl(l.id)
    if (!url) return
    // Telegram `url` parametrini doim matn tepasiga qo'yadi — havolani matnning oxiriga o'zimiz qo'shamiz
    openTelegramLink(`https://t.me/share/url?url=&text=${encodeURIComponent(`${text(l)}\n${url}`)}`)
    // admin statistikasi uchun; xato bo'lsa foydalanuvchiga ta'sir qilmaydi
    listingsApi.share(l.id).catch(() => undefined)
  }

  return { share: env.BOT_USERNAME ? share : null, text }
}
