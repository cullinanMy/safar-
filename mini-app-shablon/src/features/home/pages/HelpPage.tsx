import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router-dom'
import { CircleHelp, ListChecks } from 'lucide-react'
import { useMeQuery } from '@/features/profile'
import { paths } from '@/shared/config'
import { useHaptic } from '@/shared/hooks'
import { Banner, Button, Page, Section, SegmentedControl, SupportBlock } from '@/shared/ui'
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
