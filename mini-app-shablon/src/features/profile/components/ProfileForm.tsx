import { type ReactNode, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Car, Phone, Sparkles, UserRound, Info } from 'lucide-react'
import { ApiError } from '@/shared/api'
import type { AmenityCode } from '@/shared/config'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { canRequestPhone, requestPhone } from '@/shared/lib/telegram'
import { Banner, AmenityPicker, BottomBar, Button, Card, CarSelect, Chip, Field, IconCircle, Input, Section } from '@/shared/ui'
import { cn, formatPhone } from '@/shared/utils'
import { useUpdateMeMutation } from '../api/profile.queries'
import type { Gender, Profile, Role } from '../model/types'
import s from './ProfileForm.module.css'

interface Props {
  profile: Profile
  /** onboarding — rol kartalari bilan; edit — profil sahifasi */
  variant: 'onboarding' | 'edit'
  submitLabel: string
  onSaved?: (profile: Profile) => void
  /** Telefon va rol orasiga qo'yiladigan blok (masalan, til tanlash) */
  middle?: ReactNode
  /** Ism qatorida ikon o'rniga turadigan profil rasmi (profil sahifasida `<AvatarPicker />`) */
  avatar?: ReactNode
}

/** Rol, telefon, mashina (marka + model) va qulayliklar. */
export function ProfileForm({ profile, variant, submitLabel, onSaved, middle, avatar }: Props) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const update = useUpdateMeMutation()

  const [role, setRole] = useState<Role | ''>(profile.role)
  const [phone, setPhone] = useState(profile.phone ? formatPhone(profile.phone) : '')
  const fullName = [profile.first_name, profile.last_name].filter(Boolean).join(' ')
  const [name, setName] = useState(fullName)
  const [brand, setBrand] = useState<string>(profile.car_brand)
  const [model, setModel] = useState(profile.car_model)
  const [amenities, setAmenities] = useState<AmenityCode[]>(profile.amenities ?? [])
  const [gender, setGender] = useState<Gender>(profile.gender ?? '')
  const [saved, setSaved] = useState(false)

  const isDriver = role === 'driver'
  const canSubmit = role !== '' && phone.replace(/\D/g, '').length >= 9
  const dirty =
    name.trim() !== fullName ||
    role !== profile.role ||
    gender !== (profile.gender ?? '') ||
    phone.replace(/\D/g, '') !== profile.phone.replace(/\D/g, '') ||
    brand !== profile.car_brand ||
    model !== profile.car_model ||
    amenities.join() !== (profile.amenities ?? []).join()

  const carRef = useRef<HTMLDivElement>(null)
  const pickRole = (value: Role) => {
    setRole(value)
    if (variant !== 'edit' || value === profile.role || update.isPending) return
    // Yo'lovchiga — doim darhol; haydovchiga — mashina avval kiritilgan bo'lsa ham darhol (qayta so'ramaymiz).
    // Mashina ma'lumotlari rol almashganda saqlanib qoladi.
    if (value === 'passenger' || brand) {
      update.mutate(
        { role: value, gender, phone, car_brand: brand, car_model: model, amenities },
        {
          onSuccess: (next) => {
            haptic.success()
            setSaved(true)
            onSaved?.(next)
          },
          onError: () => haptic.error(),
        },
      )
      return
    }
    // haydovchiga o'tish: mashina kerak — shu joyga suramiz, keyin "Saqlash"
    setTimeout(() => carRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' }), 50)
  }

  const submit = () => {
    if (!canSubmit || update.isPending) return
    setSaved(false)
    update.mutate(
      {
        ...(name.trim() && name.trim() !== fullName && { name: name.trim() }),
        role: role as Role,
        gender,
        phone,
        // yo'lovchi rejimida ham saqlanadi (faqat ko'rinmaydi)
        car_brand: brand,
        car_model: model,
        amenities,
      },
      {
        onSuccess: (next) => {
          haptic.success()
          setSaved(true)
          onSaved?.(next)
        },
        onError: () => haptic.error(),
      },
    )
  }

  const sharePhone = async () => {
    const shared = await requestPhone()
    if (shared) setPhone(formatPhone(shared.startsWith('+') ? shared : `+${shared}`))
  }

  const code = update.error instanceof ApiError ? update.error.code : undefined
  const field = update.error instanceof ApiError ? update.error.field : undefined

  return (
    <div className={s.form}>
      {(variant === 'onboarding' || variant === 'edit') && (
        <Section title={t('profile.role')} className={s.roleSection} id="role">
          <div className={s.roles} role="radiogroup">
            {(['passenger', 'driver'] as const).map((value) => (
              <button
                key={value}
                type="button"
                role="radio"
                aria-checked={role === value}
                className={cn(s.role, role === value && s.roleActive)}
                onClick={() => {
                  haptic.selection()
                  pickRole(value)
                }}
              >
                <IconCircle icon={value === 'driver' ? Car : UserRound} size={44} accent={role === value} />
                <span className={s.roleTitle}>{t(value === 'driver' ? 'profile.roleDriver' : 'profile.rolePassenger')}</span>
                <span className={s.roleHint}>{t(value === 'driver' ? 'profile.roleDriverHint' : 'profile.rolePassengerHint')}</span>
              </button>
            ))}
          </div>
          {variant === 'edit' && role !== profile.role && role === 'driver' && !brand && <p className={s.hint}>{t('profile.roleFillCar')}</p>}
        </Section>
      )}

      <Card className={s.rows}>
        <div className={cn(s.row, Boolean(avatar) && s.nameRow)}>
          {avatar ?? <IconCircle icon={UserRound} size={44} />}
          <div className={s.rowBody}>
            <Field
              label={t('profile.name')}
              hint={variant === 'edit' ? t('profile.nameHint') : undefined}
              error={field === 'name' ? errorText(update.error) : undefined}
            >
              <Input maxLength={60} autoComplete="name" placeholder={t('profile.namePlaceholder')} value={name} onChange={(e) => setName(e.target.value)} />
            </Field>
          </div>
        </div>
        <div className={s.genderRow}>
          <span className={s.genderLabel}>{t('gender.title')}</span>
          <div className={s.genderChips}>
            {(['male', 'female'] as const).map((g) => (
              <Chip
                key={g}
                active={gender === g}
                onClick={() => {
                  haptic.selection()
                  setGender(gender === g ? '' : g)
                }}
              >
                {g === 'female' ? '👩' : '👨'} {t(`gender.${g}`)}
              </Chip>
            ))}
          </div>
        </div>
        <div className={s.row}>
          <IconCircle icon={Phone} size={44} />
          <div className={s.rowBody}>
            <Field label={t('profile.phone')} error={code === 'invalid_phone' ? errorText(update.error) : undefined}>
              <Input
                type="tel"
                inputMode="tel"
                autoComplete="tel"
                placeholder={t('profile.phonePlaceholder')}
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
              />
            </Field>
          </div>
        </div>
        {canRequestPhone() && (
          <Button variant="secondary" onClick={sharePhone}>
            <Phone size={18} /> {t('profile.sharePhone')}
          </Button>
        )}
        {variant === 'onboarding' && <p className={s.hint}>{t('profile.phoneHint')}</p>}
      </Card>

      {middle}

      {isDriver && (
        <>
          <div ref={carRef} />
          <Section icon={Car} title={t('profile.carBrand')}>
            <CarSelect value={brand} onChange={setBrand} />
            <Field label={t('profile.carModel')} error={field === 'car_model' ? errorText(update.error) : undefined}>
              <Input maxLength={60} placeholder={t('profile.carPlaceholder')} value={model} onChange={(e) => setModel(e.target.value)} />
            </Field>
          </Section>

          <Section icon={Sparkles} title={t('profile.amenities')}>
            <p className={s.hint}>{t('profile.amenitiesHint')}</p>
            <AmenityPicker value={amenities} onChange={setAmenities} onToggle={() => haptic.selection()} />
          </Section>
        </>
      )}

      {variant === 'edit' && profile.role !== '' && role !== profile.role && (
        <Banner icon={Info} title={t('profile.roleSwitchTitle')}>
          {t(role === 'driver' ? 'profile.roleSwitchToDriver' : 'profile.roleSwitchToPassenger')}
        </Banner>
      )}

      {update.isError && code !== 'invalid_phone' && <p className={s.error}>{errorText(update.error)}</p>}
      {saved && !dirty && <p className={s.saved}>✓ {t('profile.saved')}</p>}

      {(variant === 'onboarding' || dirty) && (
        <BottomBar onClick={submit} disabled={!canSubmit} loading={update.isPending}>
          {submitLabel}
        </BottomBar>
      )}
    </div>
  )
}
