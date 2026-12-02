import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { Map as LeafletMap, Marker } from 'leaflet'
import 'leaflet/dist/leaflet.css'
import { LocateFixed } from 'lucide-react'
import { useHaptic } from '@/shared/hooks'
import { showAlert } from '@/shared/lib/telegram'
import { Spinner } from '@/shared/ui'
import { cn } from '@/shared/utils'
import { inUzbekistan, type Point } from '../model/geo'
import s from './PickupMap.module.css'

interface Props {
  value: Point | null
  /** Bo'lmasa — faqat ko'rish (haydovchi uchun) */
  onChange?: (point: Point) => void
  /** Nuqta yo'q bo'lsa xarita markazi */
  center: [number, number]
  small?: boolean
  /** Sheet ichida: balandroq */
  tall?: boolean
}

/** OpenStreetMap xaritasi: bosib olib ketish nuqtasini belgilash yoki ko'rish. Leaflet kerak bo'lganda yuklanadi. */
export function PickupMap({ value, onChange, center, small = false, tall = false }: Props) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const el = useRef<HTMLDivElement>(null)
  const map = useRef<LeafletMap | null>(null)
  const marker = useRef<Marker | null>(null)
  const place = useRef<(p: Point, fly?: boolean) => void>(() => {})
  const [ready, setReady] = useState(false)
  const [locating, setLocating] = useState(false)

  // Xarita bir marta yaratiladi; o'zgarishlar ref'lar orqali
  const onChangeRef = useRef(onChange)
  useEffect(() => {
    onChangeRef.current = onChange
  }, [onChange])

  useEffect(() => {
    let cancelled = false
    void import('leaflet').then((L) => {
      if (cancelled || !el.current) return
      const start: [number, number] = value ? [value.lat, value.lng] : center
      const m = L.map(el.current, { zoomControl: false, attributionControl: true }).setView(start, value ? 15 : 12)
      m.attributionControl.setPrefix(false)
      L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
        maxZoom: 19,
        attribution: '© OpenStreetMap',
      }).addTo(m)
      const icon = L.divIcon({ className: '', html: '<div class="safar-pin"></div>', iconSize: [28, 28], iconAnchor: [4, 30] })
      place.current = (p, fly = false) => {
        if (marker.current) marker.current.setLatLng([p.lat, p.lng])
        else marker.current = L.marker([p.lat, p.lng], { icon }).addTo(m)
        if (fly) m.flyTo([p.lat, p.lng], 16, { duration: 0.6 })
      }
      if (value) place.current(value)
      if (onChangeRef.current) {
        m.on('click', (e) => {
          const p = { lat: e.latlng.lat, lng: e.latlng.lng }
          place.current(p)
          onChangeRef.current?.(p)
        })
      }
      map.current = m
      setReady(true)
    })
    return () => {
      cancelled = true
      map.current?.remove()
      map.current = null
      marker.current = null
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps -- xarita faqat bir marta yaratiladi
  }, [])

  const locate = () => {
    if (!navigator.geolocation) {
      void showAlert(t('pickup.noGeo'))
      return
    }
    setLocating(true)
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        setLocating(false)
        const p = { lat: pos.coords.latitude, lng: pos.coords.longitude }
        if (!inUzbekistan(p)) {
          void showAlert(t('pickup.outside'))
          return
        }
        haptic.success()
        place.current(p, true)
        onChangeRef.current?.(p)
      },
      () => {
        setLocating(false)
        void showAlert(t('pickup.noGeo'))
      },
      { enableHighAccuracy: true, timeout: 10_000 },
    )
  }

  return (
    <div className={cn(s.wrap, small && s.small, tall && s.tall)}>
      <div ref={el} className={s.map}>
        {!ready && (
          <div className={s.loading}>
            <Spinner size={24} />
          </div>
        )}
      </div>
      {onChange && ready && !value && <span className={s.hint}>{t('pickup.tapHint')}</span>}
      {onChange && ready && (
        <button type="button" className={s.locate} onClick={locate} disabled={locating}>
          {locating ? <Spinner size={16} /> : <LocateFixed size={18} />} {t('pickup.myLocation')}
        </button>
      )}
    </div>
  )
}
