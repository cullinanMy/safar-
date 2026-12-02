import { addDays, formatDate, formatDay, toDateInput } from '@/shared/utils'

export type DayLabel = { kind: 'today' } | { kind: 'tomorrow' } | { kind: 'date'; text: string }

/** E'lon vaqti: "14:30" va kun ("Bugun", "Ertaga" yoki "6-noyabr, pay"). */
export function describeDeparture(iso: string, now = new Date()) {
  const date = new Date(iso)
  const time = formatDate(date, { hour: '2-digit', minute: '2-digit', hour12: false })
  const day = toDateInput(date)
  let label: DayLabel
  if (day === toDateInput(now)) label = { kind: 'today' }
  else if (day === toDateInput(addDays(now, 1))) label = { kind: 'tomorrow' }
  else label = { kind: 'date', text: formatDay(date, 'short') }
  return { time, label }
}

/** Backend e'lonni jo'nashdan 1 soat keyin qidiruvdan olib tashlaydi — UI ham shunday hisoblaydi. */
export function isPast(iso: string, now = new Date()) {
  return new Date(iso).getTime() < now.getTime() - 60 * 60 * 1000
}

/** "04.11" — chiplar uchun qisqa sana */
export function shortDate(date: Date) {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(date.getDate())}.${pad(date.getMonth() + 1)}`
}

/** Sana (YYYY-MM-DD) + vaqt (HH:mm) — mahalliy vaqtdagi moment. */
export function combineDateTime(date: string, time: string) {
  return new Date(`${date}T${time}`)
}
