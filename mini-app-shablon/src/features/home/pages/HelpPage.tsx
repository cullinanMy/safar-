import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router-dom'
import { CircleHelp, ListChecks, PlayCircle } from 'lucide-react'
import { useMeQuery } from '@/features/profile'
import { env, paths } from '@/shared/config'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { openTelegramLink, showAlert, showConfirm } from '@/shared/lib/telegram'
import { Banner, Button, Page, Section, SegmentedControl, SupportBlock } from '@/shared/ui'
import { type TutorialName, useSendTutorial, useTutorials } from '../api/tutorials'
import s from './HelpPage.module.css'

const STEPS = [1, 2, 3, 4, 5] as const
const FAQ = [1, 2, 3, 4, 5, 6] as const

/** Yo'riqnoma: yo'lovchi va haydovchi uchun qadamlar + ko'p so'raladigan savollar. */
export default function HelpPage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const haptic = useHaptic()
  const me = useMeQuery()
  const [who, setWho] = useState<'passenger' | 'driver'>(me.data?.role === 'driver' ? 'driver' : 'passenger')
  const errorText = useErrorMessage()
  const tutorials = useTutorials()
  const sendVideo = useSendTutorial()
  // Rolga mos ikki video: röyxatdan ötiş va qidiriş
  const videos: TutorialName[] = who === 'driver' ? ['driver_login', 'finding_passenger'] : ['passenger_login', 'finding_driver']
  const watch = (name: TutorialName) => {
    haptic.impact('light')
    sendVideo.mutate(name, {
      onSuccess: async () => {
        haptic.success()
        // Video bot çatiga keldi — şu yerga ötaylikmi?
        if ((await showConfirm(t('help.videoSent'))) && env.BOT_USERNAME) openTelegramLink(`https://t.me/${env.BOT_USERNAME}`)
      },
      onError: (e) => {
        haptic.error()
        void showAlert(errorText(e))
      },
    })
  }

  return (
    <Page title={t('help.title')}>
      <SegmentedControl
        value={who}
        options={[
          { value: 'passenger', label: `🙋 ${t('help.forPassenger')}` },
          { value: 'driver', label: `🚕 ${t('help.forDriver')}` },
        ]}
        onChange={(v) => {
          haptic.selection()
          setWho(v)
        }}
      />

      {tutorials.data?.enabled && (
        <Section icon={PlayCircle} title={t('help.videoTitle')}>
          <p className={s.videoHint}>{t('help.videoHint')}</p>
          <div className={s.videos}>
            {videos.map((v) => (
              <Button
                key={v}
                block
                variant="secondary"
                loading={sendVideo.isPending && sendVideo.variables === v}
                disabled={sendVideo.isPending}
                onClick={() => watch(v)}
              >
                ▶️ {t(`help.video_${v}` as 'help.video_driver_login')}
              </Button>
            ))}
          </div>
        </Section>
      )}

      <Section icon={ListChecks} title={who === 'driver' ? t('help.driverTitle') : t('help.passengerTitle')}>
        <ol className={s.steps}>
          {STEPS.map((n) => (
            <li key={n} className={s.step}>
              {t(`help.${who}${n}` as 'help.passenger1')}
            </li>
          ))}
        </ol>
        <div className={s.cta}>
          <Button onClick={() => navigate(`${paths.search}?kind=${who === 'driver' ? 'request' : 'offer'}`)}>
            {who === 'driver' ? t('home.findPassenger') : t('home.findDriver')}
          </Button>
          <Button variant="secondary" onClick={() => navigate(paths.listingNew)}>
            {who === 'driver' ? t('home.post') : t('home.order')}
          </Button>
        </div>
      </Section>

      <Section icon={CircleHelp} title={t('help.faqTitle')}>
        <div className={s.faq}>
          {FAQ.map((n) => (
            <details key={n} className={s.q}>
              <summary>{t(`help.q${n}` as 'help.q1')}</summary>
              <p>{t(`help.a${n}` as 'help.a1')}</p>
            </details>
          ))}
        </div>
      </Section>

      <Banner title={t('home.bannerTitle')}>{t('home.banner')}</Banner>

      <SupportBlock />
    </Page>
  )
}
