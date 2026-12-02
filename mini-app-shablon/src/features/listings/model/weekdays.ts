import { useTranslation } from 'react-i18next'
import { weekdayBit } from '../api/recurring'

/** "Har kuni" / "Ish kunlari" / "Du, Ça, Ju" */
export function useWeekdaysText() {
  const { t } = useTranslation()
  const names = t('calendar.weekdays').split(',')
  return (mask: number) => {
    if (mask === 127) return t('recurring.everyDay')
    if (mask === 31) return t('recurring.workdays')
    return names.filter((_, i) => (mask & weekdayBit(i)) !== 0).join(', ')
  }
}
