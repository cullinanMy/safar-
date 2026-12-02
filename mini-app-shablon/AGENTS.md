# AI agentlar uchun yo'riqnoma

Bu loyihaning hamma qoidalari, papka strukturasi va ish tartibi [CLAUDE.md](CLAUDE.md) faylida. Kod yozishdan oldin uni to'liq o'qi va unga amal qil.

Qisqacha:
- Struktura: `app → features → shared`. Import faqat shu yo'nalishda.
- Yangi feature: `npm run gen:feature <nom>`.
- Server ma'lumoti — TanStack Query, client holati — Zustand.
- UI'dagi matn faqat `src/shared/i18n/locales/`da. Ranglar faqat `var(--color-*)` orqali.
- Ish oxirida `npm run lint` va `npm run build` o'tishi shart.
