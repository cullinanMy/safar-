import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { FileText, Film, Paperclip, Send, X } from 'lucide-react'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert, showConfirm } from '@/shared/lib/telegram'
import { Button, Field, Section, SegmentedControl, Textarea } from '@/shared/ui'
import { formatDate } from '@/shared/utils'
import { useBroadcast, useBroadcastStatus } from '../api/admin'
import type { Audience } from '../model/types'
import s from './admin.module.css'

const MAX = 3500
// rasm/video/fayl bilan matn izoh (caption) bo'ladi — Telegram chegarasi 1024
const MAX_CAPTION = 1000
const MAX_PHOTO = 10 * 1024 * 1024
const MAX_FILE = 50 * 1024 * 1024

const kindOf = (f: File) =>
  ['image/jpeg', 'image/png', 'image/webp'].includes(f.type) ? 'photo' : f.type.startsWith('video/') ? 'video' : 'document'
const sizeText = (n: number) => (n > 1024 * 1024 ? `${(n / 1024 / 1024).toFixed(1)} MB` : `${Math.ceil(n / 1024)} KB`)

export function BroadcastTab() {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const [audience, setAudience] = useState<Audience>('all')
  const [text, setText] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const limit = file ? MAX_CAPTION : MAX
  const tooBig = file !== null && file.size > (kindOf(file) === 'photo' ? MAX_PHOTO : MAX_FILE)

  // rasm uchun kichik ko'rinish; eski URL bo'shatiladi
  const preview = useMemo(() => (file && kindOf(file) === 'photo' ? URL.createObjectURL(file) : ''), [file])
  useEffect(() => () => void (preview && URL.revokeObjectURL(preview)), [preview])
  const send = useBroadcast()
  const status = useBroadcastStatus()
  const st = status.data

  const audiences: { value: Audience; label: string }[] = [
    { value: 'all', label: t('admin.broadcast.all') },
    { value: 'driver', label: t('admin.users.drivers') },
    { value: 'passenger', label: t('admin.users.passengers') },
  ]

  const onSend = async () => {
    const label = audiences.find((a) => a.value === audience)?.label ?? ''
    if (!(await showConfirm(t('admin.broadcast.confirm', { audience: label })))) return
    send.mutate(
      { audience, text: text.trim(), file },
      {
        onSuccess: () => {
          haptic.success()
          setText('')
          setFile(null)
        },
        onError: (e) => void showAlert(errorText(e)),
      },
    )
  }

  return (
    <div className={s.stack}>
      <Section icon={Send} title={t('admin.broadcast.title')}>
        <Field label={t('admin.broadcast.audience')}>
          <SegmentedControl value={audience} options={audiences} onChange={setAudience} />
        </Field>
        <Field label={t('admin.broadcast.text')} hint={t('admin.broadcast.hint')}>
          <Textarea
            rows={6}
            maxLength={limit}
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder={t('admin.broadcast.placeholder')}
          />
        </Field>
        <span className={s.counter}>
          {text.length} / {limit}
        </span>
        {file ? (
          <div className={s.fileBox}>
            {preview ? (
              <img src={preview} alt="" className={s.thumb} />
            ) : (
              <span className={s.fileIcon}>{kindOf(file) === 'video' ? <Film size={26} /> : <FileText size={26} />}</span>
            )}
            <span className={s.fileInfo}>
              <span className={s.fileName}>{file.name}</span>
              <span className={s.total} style={{ padding: 0, color: tooBig ? 'var(--color-destructive)' : undefined }}>
                {t(`admin.broadcast.kind_${kindOf(file)}`)} · {sizeText(file.size)}
                {tooBig && ` · ${t('apiErrors.file_too_big')}`}
              </span>
            </span>
            <Button variant="ghost" onClick={() => setFile(null)} aria-label={t('common.cancel')}>
              <X size={18} />
            </Button>
          </div>
        ) : (
          <label className={s.attach}>
            <Paperclip size={18} /> {t('admin.broadcast.attach')}
            <input
              type="file"
              accept="image/*,video/*,application/pdf,.doc,.docx,.xls,.xlsx,.zip"
              onChange={(e) => {
                const picked = e.target.files?.[0]
                if (picked) setFile(picked)
                e.target.value = ''
              }}
            />
          </label>
        )}
        <Button
          block
          size="large"
          disabled={(!text.trim() && !file) || text.length > limit || tooBig || st?.running}
          loading={send.isPending}
          onClick={onSend}
        >
          {t('admin.broadcast.send')}
        </Button>
      </Section>

      {st && st.total > 0 && (
        <Section title={st.running ? t('admin.broadcast.running') : t('admin.broadcast.done')}>
          <div className={s.progress}>
            <div className={s.progressFill} style={{ width: `${Math.round(((st.sent + st.failed) / st.total) * 100)}%` }} />
          </div>
          <span className={s.total}>
            {st.media_kind && `${t(`admin.broadcast.kind_${st.media_kind}`)} · `}
            {t('admin.broadcast.progress', { sent: st.sent, total: st.total, failed: st.failed })}
          </span>
          {st.started_at && (
            <span className={s.total}>
              {formatDate(st.started_at, { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })}
            </span>
          )}
        </Section>
      )}
    </div>
  )
}
