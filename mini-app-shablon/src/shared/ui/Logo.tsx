import s from './ui.module.css'

/** Safar belgisi: sariq kvadratda yo'nalish (boshlanish nuqtasi → ikki nuqta → katta pin). */
export function LogoMark({ size = 40 }: { size?: number }) {
  return (
    <span className={s.logoMark} style={{ width: size, height: size, borderRadius: size * 0.3 }} aria-hidden>
      <svg width={size * 0.65} height={size * 0.65} viewBox="0 0 26 26" fill="none">
        <circle cx="5" cy="21" r="3" fill="currentColor" />
        <circle cx="10" cy="16.2" r="1.5" fill="currentColor" />
        <circle cx="14" cy="12.4" r="1.5" fill="currentColor" />
        <path d="M19.8 1.8a5 5 0 0 1 5 5c0 3.8-5 8.6-5 8.6s-5-4.8-5-8.6a5 5 0 0 1 5-5z" fill="currentColor" />
        <circle cx="19.8" cy="6.8" r="1.9" fill="var(--color-accent)" />
      </svg>
    </span>
  )
}

/** Belgi + "Safar" yozuvi (bosh sahifa tepasi). */
export function Logo() {
  return (
    <span className={s.logo}>
      <LogoMark />
      <span className={s.logoWord}>Safar</span>
    </span>
  )
}
