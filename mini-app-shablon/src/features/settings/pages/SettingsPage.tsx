import { useTranslation } from 'react-i18next'
import { Card, Page } from '@/shared/ui'
import { LanguageSwitcher } from '../components/LanguageSwitcher'
import { ThemeSwitcher } from '../components/ThemeSwitcher'

export default function SettingsPage() {
  const { t } = useTranslation()

  return (
    <Page title={t('settings.title')}>
      <Card>
        <h3 style={{ marginBottom: 10 }}>{t('settings.theme')}</h3>
        <ThemeSwitcher />
      </Card>
      <Card>
        <h3 style={{ marginBottom: 10 }}>{t('settings.language')}</h3>
        <LanguageSwitcher />
      </Card>
    </Page>
  )
}
