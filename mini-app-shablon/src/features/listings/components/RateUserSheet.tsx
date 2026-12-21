import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Car, UserRound } from 'lucide-react'
import { useFreeCounterparts, useFreeRate } from '@/features/availability'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { Button, Chip, IconCircle, Sheet, Spinner, Stars } from '@/shared/ui'
import { useCounterparts, useRateUser } from '../api/listings.queries'
import { carLabel } from '../model/car'
import { type RatingTag, tagsFor } from '../model/ratingTags'
import type { Counterpart, Listing } from '../model/types'
import s from './RateUserSheet.module.css'

interface Props {
  /** Eʼlon böyiça safar. Bölmasa — «Hozir böşman» orqali (free) */
  listing?: Listing
  /** «Hozir böşman»: haydovçiga qönğiroq qilgan yölovçilardan tanlaş */
  free?: boolean
  open: boolean
  /** Baholandi yoki o'tkazib yuborildi */
  onClose: () => void
}

/**
 * "Kim bilan ketdingiz?" — Safar orqali topilgach, telefon qilgan/yozganlar
 * ro'yxatidan odamni tanlab 1–5 yulduz qo'yish. Hamkasb topilmasa ko'rinmaydi.
 */
export function RateUserSheet({ listing, free = false, open, onClose }: Props) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const listingPeople = useCounterparts(listing?.id ?? '', open && !free && Boolean(listing))
  const freePeople = useFreeCounterparts(open && free)
  const people = free ? freePeople : listingPeople
  const listingRate = useRateUser()
  const freeRate = useFreeRate()
  const rate = free ? freeRate : listingRate
  const [who, setWho] = useState<Counterpart | null>(null)
  const [stars, setStars] = useState(0)
  const [tags, setTags] = useState<RatingTag[]>([])

  const close = () => {
    onClose()
    setWho(null)
    setStars(0)
    setTags([])
    rate.reset()
  }

  const submit = () => {
    if (!who || !stars) return
    const done = { onSuccess: () => haptic.success(), onError: () => haptic.error() }
    if (free) freeRate.mutate({ to_profile_id: who.profile_id, stars, tags }, done)
    else if (listing) listingRate.mutate({ to_profile_id: who.profile_id, listing_id: listing.id, stars, tags }, done)
  }

  const items = people.data ?? []
  // hech kim bilan bog'lanmagan bo'lsa (yoki ro'yxat kelmasa) — so'raydigan hech narsa yo'q, oynani ko'rsatmay o'tib ketamiz
  const nobody = open && (people.isError || (people.isSuccess && items.length === 0))
  useEffect(() => {
    if (nobody) onClose()
  }, [nobody, onClose])
  // «Hozir böşman» — haydovçi özi, baholanayotganlar yölovçilar (haydovçi eʼloni kabi)
  const isOffer = free || listing?.kind === 'offer'
  // baholanayotgan odam: haydovchi e'lonida — yo'lovchi, yo'lovchi buyurtmasida — haydovchi
  const targetRole = isOffer ? 'passenger' : 'driver'
  const options = stars ? tagsFor(targetRole, stars) : []

  const footer = rate.isSuccess ? (
    <Button block onClick={close}>
      {t('feedback.done')}
    </Button>
  ) : (
    <>
      <Button variant="secondary" onClick={close}>
        {t('feedback.skip')}
      </Button>
      {who && (
        <Button disabled={!stars} loading={rate.isPending} onClick={submit}>
          {t('rating.send')}
        </Button>
      )}
    </>
  )

  return (
    <Sheet open={open && people.isSuccess && items.length > 0} onClose={close} title={rate.isSuccess ? undefined : t('rating.whoTitle')} footer={footer}>
      {rate.isSuccess ? (
        <div className={s.done}>
          <span className={s.doneEmoji}>🙏</span>
          <p className={s.doneText}>{t('rating.thanks')}</p>
        </div>
      ) : people.isPending ? (
        <div className={s.center}>
          <Spinner />
        </div>
      ) : people.isError ? (
        <p className={s.lead}>{errorText(people.error)}</p>
      ) : items.length === 0 ? (
        <p className={s.lead}>{t('rating.nobody')}</p>
      ) : (
        <>
          <p className={s.lead}>{isOffer ? t('rating.leadOffer') : t('rating.leadRequest')}</p>
          <div className={s.people}>
            {items.map((p) => (
              <button
                key={p.profile_id}
                type="button"
                className={`${s.person} ${who?.profile_id === p.profile_id ? s.personOn : ''}`}
                onClick={() => {
                  haptic.selection()
                  setWho(p)
                }}
              >
                <IconCircle icon={p.role === 'driver' ? Car : UserRound} size={40} accent={who?.profile_id === p.profile_id} />
                <span className={s.personBody}>
                  <span className={s.personName}>{p.first_name}</span>
                  <span className={s.personMeta}>
                    {(p.role === 'driver' && carLabel(p)) || t(p.role === 'driver' ? 'listings.driver' : 'listings.passenger')}
                  </span>
                </span>
              </button>
            ))}
          </div>
          {who && (
            <div className={s.rateBox}>
              <p className={s.rateTitle}>{t('rating.howWas', { name: who.first_name })}</p>
              <Stars
                value={stars}
                onChange={(n) => {
                  // maqtovdan e'tirozga o'tilsa tanlanganlar mos kelmaydi
                  if (n >= 4 !== stars >= 4) setTags([])
                  setStars(n)
                }}
              />
              {options.length > 0 && (
                <>
                  <p className={s.tagsTitle}>{stars >= 4 ? t('rating.tagsPraise') : t('rating.tagsComplaint')}</p>
                  <div className={s.tags}>
                    {options.map((tag) => (
                      <Chip
                        key={tag}
                        active={tags.includes(tag)}
                        onClick={() => {
                          haptic.selection()
                          setTags((cur) => (cur.includes(tag) ? cur.filter((x) => x !== tag) : [...cur, tag]))
                        }}
                      >
                        {t(`ratingTags.${targetRole}.${tag}` as 'ratingTags.driver.on_time')}
                      </Chip>
                    ))}
                  </div>
                </>
              )}
              {rate.isError && <p className={s.error}>{errorText(rate.error)}</p>}
            </div>
          )}
        </>
      )}
    </Sheet>
  )
}
