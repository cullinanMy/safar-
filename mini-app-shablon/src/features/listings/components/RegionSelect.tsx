import { useTranslation } from 'react-i18next'
import { REGIONS } from '@/shared/config'
import type { RegionCode } from '../model/types'
import s from './RouteFields.module.css'

interface Props {
  value: RegionCode | ''
  onChange: (value: RegionCode | '') => void
  placeholder: string
  /** Qidiruvda bo'sh qiymat ("Istalgan joy") tanlanadi, formada — yo'q */
  allowEmpty?: boolean
  'aria-label'?: string
}

export function RegionSelect({ value, onChange, placeholder, allowEmpty = true, ...rest }: Props) {
  const { t } = useTranslation()
  return (
    <select
      className={s.select}
      data-empty={value === '' || undefined}
      value={value}
      onChange={(e) => onChange(e.target.value as RegionCode | '')}
      {...rest}
    >
      <option value="" disabled={!allowEmpty}>
        {placeholder}
      </option>
      {REGIONS.map((code) => (
        <option key={code} value={code}>
          {t(`regions.${code}`)}
        </option>
      ))}
    </select>
  )
}
