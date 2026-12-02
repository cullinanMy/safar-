import { useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { useState } from 'react'
import { BookOpen, ChevronRight, Globe, ShieldAlert, ShieldCheck, Star } from 'lucide-react'
import { RateAppSheet } from '@/features/feedback'
import { InviteCard } from '@/features/referral'
import { SubscriptionsCard } from '@/features/subscriptions'
import { SupportCard } from '@/features/support'
import { paths } from '@/shared/config'
import { useErrorMessage, useHaptic, useLanguage } from '@/shared/hooks'
import { LANGUAGE_SHORT, SUPPORTED_LANGUAGES, type Language } from '@/shared/i18n'
import { Banner, Card, Chip, ErrorState, Page, PageLoader, SupportContact } from '@/shared/ui'
import { useMeQuery } from '../api/profile.queries'
import { ProfileForm } from '../components/ProfileForm'
import { PhotosCard } from '../components/PhotosCard'
import { AvatarPicker } from '../components/AvatarPicker'
import { VerificationCard } from '../components/VerificationCard'
import s from './ProfilePage.module.css'

export default function ProfilePage() {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const { language, setLanguage } = useLanguage()
  const me = useMeQuery()
  // Bosh sahifadagi "Almaştiriş" → /profile#role: rol kartasiga suriladi
  const ready = me.isSuccess
  useEffect(() => {
    if (!ready || window.location.hash !== '#role') return
    const t = setTimeout(() => document.getElementById('role')?.scrollIntoView({ behavior: 'smooth', block: 'start' }), 250)
    return () => clearTimeout(t)
  }, [ready])
  const [rating, setRating] = useState(false)
  // Saqlangandan keyin forma yangi ma'lumot bilan qayta boshlanadi. `dataUpdatedAt` emas — rasm yuklanganda ham
  // `me` yangilanadi, yozilgan-u saqlanmagan ism yo'qolmasin
  const [formKey, setFormKey] = useState(0)

  if (me.isPending) return <PageLoader />
  if (me.isError) return <ErrorState message={errorText(me.error)} onRetry={me.refetch} />

  const settings = (
    <Card className={s.settings}>
      <div className={s.settingRow}>
        <Globe size={22} strokeWidth={1.75} />
        <span className={s.settingLabel}>{t('profile.language')}</span>
        <div className={s.settingChips}>
          {SUPPORTED_LANGUAGES.map((lang: Language) => (
            <Chip
              key={lang}
              active={language === lang}
              onClick={() => {
                haptic.selection()
                setLanguage(lang)
              }}
            >
              {LANGUAGE_SHORT[lang]}
            </Chip>
          ))}
        </div>
      </div>
    </Card>
  )

  return (
    <Page title={t('profile.title')} withBottomBar>
      {me.data.blocked && (
        <Banner icon={ShieldAlert} title={t('profile.blockedTitle')}>
          {t('apiErrors.blocked')}
          {me.data.blocked_reason && (
            <>
              <br />
              <b>{t('profile.blockedReason')}:</b> {me.data.blocked_reason}
            </>
          )}
        </Banner>
      )}
      {me.data.is_admin && (
        <Link to={paths.admin} className={s.adminLink}>
          <ShieldCheck size={24} strokeWidth={1.9} />
          <span className={s.adminText}>
            <span className={s.adminTitle}>{t('admin.title')}</span>
            <span className={s.adminHint}>{t('admin.openHint')}</span>
          </span>
          <ChevronRight size={20} />
        </Link>
      )}
      <ProfileForm
        key={formKey}
        variant="edit"
        profile={me.data}
        submitLabel={t('common.save')}
        middle={settings}
        avatar={<AvatarPicker profile={me.data} />}
        onSaved={() => setFormKey((k) => k + 1)}
      />
      <PhotosCard profile={me.data} />
      <VerificationCard profile={me.data} />
      <Card className={s.links}>
        <Link to={paths.help} className={s.linkRow}>
          <BookOpen size={22} strokeWidth={1.75} />
          <span className={s.linkText}>{t('help.title')}</span>
          <ChevronRight size={18} />
        </Link>
        <button
          type="button"
          className={s.linkRow}
          onClick={() => {
            haptic.impact('light')
            setRating(true)
          }}
        >
          <Star size={22} strokeWidth={1.75} />
          <span className={s.linkText}>
            {t('feedback.rateApp')}
            <span className={s.linkHint}>{t('feedback.rateAppHint')}</span>
          </span>
          <ChevronRight size={18} />
        </button>
      </Card>
      <RateAppSheet open={rating} onClose={() => setRating(false)} />
      <SubscriptionsCard kind={me.data.role === 'driver' ? 'request' : 'offer'} />
      <InviteCard />
      <Banner title={t('home.bannerTitle')}>
        {t('home.banner')}
        <SupportContact />
      </Banner>
      <SupportCard />
    </Page>
  )
}
