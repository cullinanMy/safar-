import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Send } from 'lucide-react'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert } from '@/shared/lib/telegram'
import { Button, Sheet, Spinner, Textarea } from '@/shared/ui'
import { cn, formatDate } from '@/shared/utils'
import { useInboxReply, useInboxThread } from '../api/admin'
import x from './InboxTab.module.css'
import m from './MessageUserSheet.module.css'

const when = (iso: string) => formatDate(iso, { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })

interface Props {
  open: boolean
  onClose: () => void
  telegramId: number
  name: string
}

/**
 * Admin foydalanuvchiga bot nomidan yozadi: oldingi suhbat (bo'lsa) + yangi xabar.
 * Xabar "Xabarlar" bo'limidagi o'sha suhbatga tushadi; odam botga javob yozsa, u ham shu yerda ko'rinadi.
 */
export function MessageUserSheet({ open, onClose, telegramId, name }: Props) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const thread = useInboxThread(open ? telegramId : null)
  const send = useInboxReply()
  const [text, setText] = useState('')
  const endRef = useRef<HTMLDivElement>(null)
  const count = thread.data?.items.length ?? 0
  useEffect(() => {
    if (open) endRef.current?.scrollIntoView({ block: 'end' })
  }, [open, count])

  const submit = () => {
    const body = text.trim()
    if (!body || send.isPending) return
    send.mutate(
      { telegramId, text: body },
      {
        onSuccess: () => {
          haptic.success()
          setText('')
        },
        onError: (e) => {
          haptic.error()
          void showAlert(errorText(e))
        },
      },
    )
  }

  return (
    <Sheet
      open={open}
      onClose={onClose}
      title={t('admin.user.messageTitle', { name })}
      footer={
        <Button block onClick={submit} disabled={!text.trim()} loading={send.isPending}>
          <Send size={18} /> {t('admin.inbox.send')}
        </Button>
      }
    >
      {thread.isPending ? (
        <Spinner size={22} />
      ) : (
        thread.data &&
        thread.data.items.length > 0 && (
          <div className={cn(x.chat, m.chat)}>
            {thread.data.items.map((msg) => (
              <div key={msg.id} className={cn(x.bubble, msg.direction === 'out' ? x.out : cn(x.in, m.in))}>
                <p className={x.text}>{msg.text}</p>
                <span className={x.stamp}>{when(msg.created_at)}</span>
              </div>
            ))}
            <div ref={endRef} />
          </div>
        )
      )}
      <Textarea rows={3} maxLength={2000} placeholder={t('admin.user.messagePlaceholder')} value={text} onChange={(e) => setText(e.target.value)} />
      <p className={m.hint}>{t('admin.user.messageHint')}</p>
    </Sheet>
  )
}
