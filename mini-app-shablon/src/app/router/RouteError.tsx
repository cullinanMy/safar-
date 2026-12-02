import { isRouteErrorResponse, Link, useRouteError } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { Page } from '@/shared/ui'

export function RouteError() {
  const error = useRouteError()
  const { t } = useTranslation()
  const notFound = isRouteErrorResponse(error) && error.status === 404

  if (import.meta.env.DEV && !notFound) console.error(error)

  return (
    <Page title={notFound ? t('errors.notFound') : t('errors.unexpected')}>
      <Link to="/">{t('errors.goHome')}</Link>
    </Page>
  )
}
