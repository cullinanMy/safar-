#!/usr/bin/env node
/**
 * Yangi feature skeletini yaratadi va ro'yxatdan o'tkazadi.
 *   npm run gen:feature orders
 *   npm run gen:feature order-items
 *
 * Yaratadi: src/features/<nom>/{api,model,components,pages,routes.ts,index.ts}
 * Qo'shadi: paths.ts, router.tsx, uz/ru/en tarjimalari (@gen:* markerlari orqali)
 */
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const raw = process.argv[2]

if (!raw || !/^[a-z][a-z0-9]*(-[a-z0-9]+)*$/.test(raw)) {
  console.error('Foydalanish: npm run gen:feature <nom>   (kebab-case, masalan: orders, order-items)')
  process.exit(1)
}

const kebab = raw
const camel = kebab.replace(/-([a-z0-9])/g, (_, c) => c.toUpperCase())
const Pascal = camel[0].toUpperCase() + camel.slice(1)
const dir = join(root, 'src/features', kebab)

if (existsSync(dir)) {
  console.error(`src/features/${kebab} allaqachon bor.`)
  process.exit(1)
}

const files = {
  'model/types.ts': `export interface ${Pascal} {
  id: number
  // TODO: backend javobiga moslab yoz
}

export interface ${Pascal}Params {
  search?: string
}
`,
  [`api/${kebab}.api.ts`]: `import { api } from '@/shared/api'
import type { ${Pascal}, ${Pascal}Params } from '../model/types'

/** Faqat HTTP so'rovlar. React yo'q, hook yo'q. */
export const ${camel}Api = {
  getAll: async (params: ${Pascal}Params, signal?: AbortSignal) => {
    const { data } = await api.get<${Pascal}[]>('/${kebab}', { params, signal })
    return data
  },

  getById: async (id: number, signal?: AbortSignal) => {
    const { data } = await api.get<${Pascal}>(\`/${kebab}/\${id}\`, { signal })
    return data
  },
}
`,
  [`api/${kebab}.queries.ts`]: `import { keepPreviousData, queryOptions, useQuery } from '@tanstack/react-query'
import type { ${Pascal}Params } from '../model/types'
import { ${camel}Api } from './${kebab}.api'

export const ${camel}Keys = {
  all: ['${kebab}'] as const,
  lists: () => [...${camel}Keys.all, 'list'] as const,
  list: (params: ${Pascal}Params) => [...${camel}Keys.lists(), params] as const,
  details: () => [...${camel}Keys.all, 'detail'] as const,
  detail: (id: number) => [...${camel}Keys.details(), id] as const,
}

export const ${camel}Queries = {
  list: (params: ${Pascal}Params) =>
    queryOptions({
      queryKey: ${camel}Keys.list(params),
      queryFn: ({ signal }) => ${camel}Api.getAll(params, signal),
    }),
  detail: (id: number) =>
    queryOptions({
      queryKey: ${camel}Keys.detail(id),
      queryFn: ({ signal }) => ${camel}Api.getById(id, signal),
    }),
}

export function use${Pascal}ListQuery(params: ${Pascal}Params) {
  return useQuery({ ...${camel}Queries.list(params), placeholderData: keepPreviousData })
}

export function use${Pascal}Query(id: number) {
  return useQuery(${camel}Queries.detail(id))
}
`,
  [`pages/${Pascal}Page.tsx`]: `import { useTranslation } from 'react-i18next'
import { EmptyState, ErrorState, Page, PageLoader } from '@/shared/ui'
import { use${Pascal}ListQuery } from '../api/${kebab}.queries'

export default function ${Pascal}Page() {
  const { t } = useTranslation()
  const { data, isPending, isError, error, refetch } = use${Pascal}ListQuery({})

  return (
    <Page title={t('${camel}.title')}>
      {isPending ? (
        <PageLoader />
      ) : isError ? (
        <ErrorState message={error.message} onRetry={refetch} />
      ) : data.length === 0 ? (
        <EmptyState />
      ) : (
        data.map((item) => <div key={item.id}>{item.id}</div>)
      )}
    </Page>
  )
}
`,
  'routes.ts': `import type { RouteObject } from 'react-router-dom'
import { paths } from '@/shared/config'

export const ${camel}Routes: RouteObject[] = [
  {
    path: paths.${camel},
    lazy: async () => ({ Component: (await import('./pages/${Pascal}Page')).default }),
  },
]
`,
  'index.ts': `// ${Pascal} feature'ning ochiq API'si. Tashqaridan faqat shu fayl orqali import qilinadi.
export { ${camel}Routes } from './routes'
export { ${camel}Keys, ${camel}Queries } from './api/${kebab}.queries'
export type { ${Pascal} } from './model/types'
`,
}

mkdirSync(join(dir, 'components'), { recursive: true })
for (const [rel, content] of Object.entries(files)) {
  const file = join(dir, rel)
  mkdirSync(dirname(file), { recursive: true })
  writeFileSync(file, content)
}

/** Marker qatoridan oldin yangi qator qo'shadi (marker indentatsiyasini saqlab). */
function insertBefore(relPath, marker, line) {
  const file = join(root, relPath)
  const src = readFileSync(file, 'utf8')
  const re = new RegExp(`^([ \\t]*)// ${marker}$`, 'm')
  const match = src.match(re)
  if (!match) {
    console.warn(`⚠ ${relPath}: "// ${marker}" marker topilmadi — qo'lda qo'sh.`)
    return
  }
  const indent = match[1]
  const block = line
    .split('\n')
    .map((l) => indent + l)
    .join('\n')
  writeFileSync(file, src.replace(re, `${block}\n${match[0]}`))
}

insertBefore('src/shared/config/paths.ts', '@gen:paths', `${camel}: '/${kebab}',`)
insertBefore('src/app/router/router.tsx', '@gen:imports', `import { ${camel}Routes } from '@/features/${kebab}'`)
insertBefore('src/app/router/router.tsx', '@gen:routes', `...${camel}Routes,`)
for (const lang of ['uz', 'ru', 'en']) {
  insertBefore(`src/shared/i18n/locales/${lang}.ts`, '@gen:i18n', `${camel}: {\n  title: '${Pascal}',\n},`)
}

console.log(`✓ src/features/${kebab} yaratildi va ro'yxatdan o'tkazildi.

Keyingi qadamlar:
  1. model/types.ts — backend tiplari
  2. api/${kebab}.api.ts — endpoint yo'llari
  3. locales/{uz,ru,en}.ts — "${camel}" tarjimalari
  4. Tab kerak bo'lsa — src/app/layouts/RootLayout.tsx dagi TABS
  5. npm run lint && npm run build`)
