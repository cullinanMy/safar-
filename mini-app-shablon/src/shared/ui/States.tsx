import { useTranslation } from 'react-i18next'
import { Button } from './Button'
import s from './ui.module.css'

export function ErrorState({ message, onRetry }: { message?: string; onRetry?: () => void }) {
  const { t } = useTranslation()
  return (
    <div className={s.center}>
      <p className={s.hint}>{message ?? t('common.error')}</p>
      {onRetry && (
        <Button variant="secondary" onClick={onRetry}>
          {t('common.retry')}
        </Button>
      )}
    </div>
  )
}

export function EmptyState({ message }: { message?: string }) {
  const { t } = useTranslation()
  return (
    <div className={s.center}>
      <p className={s.hint}>{message ?? t('common.empty')}</p>
    </div>
  )
}
