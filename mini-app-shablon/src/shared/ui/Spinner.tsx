import s from './ui.module.css'

export function Spinner({ size = 28 }: { size?: number }) {
  return <span className={s.spinner} style={{ width: size, height: size }} aria-label="loading" />
}

export function PageLoader() {
  return (
    <div className={s.center}>
      <Spinner />
    </div>
  )
}
