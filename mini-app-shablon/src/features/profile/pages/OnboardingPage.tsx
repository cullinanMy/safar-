import { useTranslation } from 'react-i18next'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { paths } from '@/shared/config'
import { useErrorMessage } from '@/shared/hooks'
import { ErrorState, LanguageSwitch, Page, PageLoader } from '@/shared/ui'
import { useMeQuery } from '../api/profile.queries'
import { ProfileForm } from '../components/ProfileForm'
import s from './ProfilePage.module.css'

/** Birinchi kirish: rol va telefon. `?next=/new` — saqlangandan keyin qayerga qaytish. */
export default function OnboardingPage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const errorText = useErrorMessage()
  const me = useMeQuery()

  const next = params.get('next')
  const target = next && next.startsWith('/') ? next : paths.home

  if (me.isPending) return <PageLoader />
  if (me.isError) return <ErrorState message={errorText(me.error)} onRetry={me.refetch} />

  return (
    <Page title={t('profile.register')} withBottomBar headerRight={<LanguageSwitch />}>
      <div className={s.welcome}>
        <h2 className={s.welcomeTitle}>{t('profile.welcome')}</h2>
        <p className={s.welcomeHint}>{t('profile.welcomeHint')}</p>
      </div>
      <ProfileForm
        variant="onboarding"
        profile={me.data}
        submitLabel={t('profile.continue')}
        onSaved={() => navigate(target, { replace: true })}
      />
    </Page>
  )
}
