/**
 * Yangi o'zbek lotin alifbosi (2026: ö, ğ, ş, ç, ʼ) -> o'zbek kirill alifbosi.
 *
 * Kirill tarjima fayli qo'lda yozilmaydi: `uz.ts` dan shu funksiya bilan avtomatik
 * yasaladi (locales/uz-cyrl.ts). Shuning uchun yangi kalit faqat uz.ts ga qo'shiladi.
 * Tumanlar nomi ham shu bilan o'giriladi.
 */

const SINGLE: Record<string, string> = {
  a: 'а', b: 'б', d: 'д', e: 'е', f: 'ф', g: 'г', h: 'ҳ', i: 'и', j: 'ж', k: 'к',
  l: 'л', m: 'м', n: 'н', o: 'о', p: 'п', q: 'қ', r: 'р', s: 'с', t: 'т', u: 'у',
  v: 'в', x: 'х', y: 'й', z: 'з', c: 'ц', w: 'в',
  ö: 'ў', ğ: 'ғ', ş: 'ш', ç: 'ч',
  'ʼ': 'ъ', '’': 'ъ',
}

// y + unli -> bitta harf (ya, yo, yu, ye)
const IOTATED: Record<string, string> = { a: 'я', o: 'ё', u: 'ю', e: 'е' }
const VOWELS = new Set(['a', 'e', 'i', 'o', 'u', 'ö'])

// O'girilmaydigan so'zlar: brend va nomlar
const KEEP = new Set(['Cobalt', 'Humo', 'Uzcard', 'Visa', 'Mastercard', 'Chevrolet'])

function matchCase(src: string, out: string, nextUpper: boolean): string {
  if (src === src.toLowerCase()) return out
  // "YA" (butun so'z katta) -> "Я", "Ya" -> "Я"
  return nextUpper || src.length === 1 ? out.toUpperCase() : out.charAt(0).toUpperCase() + out.slice(1)
}

function word(w: string): string {
  // ID, UZ kabi qisqartmalar va brendlar o'zgarmaydi
  if (KEEP.has(w) || (w.length > 1 && /^[A-Z]+$/.test(w))) return w
  let out = ''
  for (let i = 0; i < w.length; i++) {
    const ch = w[i]
    const lo = ch.toLowerCase()
    const next = (w[i + 1] ?? '').toLowerCase()
    const prev = (w[i - 1] ?? '').toLowerCase()
    const upper = ch !== lo
    const nextUpper = w[i + 1] !== undefined && w[i + 1] !== next

    if (lo === 'y' && IOTATED[next]) {
      const r = IOTATED[next]
      out += upper ? r.toUpperCase() : r
      i++
      continue
    }
    // ts + i -> ц (Konditsioner -> Кондиционер)
    if (lo === 't' && next === 's' && (w[i + 2] ?? '').toLowerCase() === 'i' && i > 0) {
      out += matchCase(w.slice(i, i + 2), 'ц', nextUpper)
      i++
      continue
    }
    // so'z boshida yoki unlidan keyin e -> э (eʼlon -> эълон, poeziya -> поэзия)
    if (lo === 'e' && (i === 0 || VOWELS.has(prev))) {
      out += upper ? 'Э' : 'э'
      continue
    }
    const r = SINGLE[lo]
    if (r === undefined) {
      out += ch
      continue
    }
    out += upper ? r.toUpperCase() : r
  }
  return out
}

/** "Toşkent şahri" -> "Тошкент шаҳри". {{interpolatsiya}}, @username va URL'lar o'zgarmaydi. */
export function latinToCyrillic(text: string): string {
  return text
    .split(/(\{\{[^}]*\}\}|@\w+|https?:\/\/\S+)/)
    .map((part, idx) => (idx % 2 === 1 ? part : part.replace(/[A-Za-zÖöĞğŞşÇçʼ’]+/g, word)))
    .join('')
}

type Tree = { [key: string]: string | Tree }

/** Tarjima obyektini (ichma-ich) to'liq kirillga o'giradi, kalitlar o'zgarmaydi. */
export function transliterateTree<T>(tree: T): T {
  const walk = (node: string | Tree): string | Tree =>
    typeof node === 'string'
      ? latinToCyrillic(node)
      : Object.fromEntries(Object.entries(node).map(([k, v]) => [k, walk(v)]))
  return walk(tree as unknown as Tree) as unknown as T
}
