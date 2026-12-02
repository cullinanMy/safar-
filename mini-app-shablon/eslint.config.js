import js from '@eslint/js'
import globals from 'globals'
import reactHooks from 'eslint-plugin-react-hooks'
import reactRefresh from 'eslint-plugin-react-refresh'
import tseslint from 'typescript-eslint'
import { defineConfig, globalIgnores } from 'eslint/config'

// Arxitektura qoidalari: app -> features -> shared. Buzilsa `npm run lint` xato beradi.
const AXIOS_ONLY_IN_SHARED_API = {
  name: 'axios',
  message: "HTTP so'rov faqat '@/shared/api' dagi `api` orqali.",
}

const TELEGRAM_GLOBAL = {
  selector: "MemberExpression[object.name='window'][property.name='Telegram']",
  message: "window.Telegram o'rniga '@/shared/lib/telegram' yoki '@/shared/hooks' ishlat.",
}

export default defineConfig([
  globalIgnores(['dist']),
  {
    files: ['**/*.{ts,tsx}'],
    extends: [
      js.configs.recommended,
      tseslint.configs.recommended,
      reactHooks.configs.flat.recommended,
      reactRefresh.configs.vite,
    ],
    languageOptions: {
      globals: globals.browser,
    },
  },
  {
    files: ['src/**/*.{ts,tsx}'],
    ignores: ['src/shared/lib/telegram/**'],
    rules: {
      'no-restricted-syntax': ['error', TELEGRAM_GLOBAL],
    },
  },
  {
    // shared: biznesdan xoli, yuqori qatlamlarni bilmaydi
    files: ['src/shared/**/*.{ts,tsx}'],
    ignores: ['src/shared/api/**'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          paths: [AXIOS_ONLY_IN_SHARED_API],
          patterns: [
            { group: ['@/features/*', '@/app/*'], message: "shared features/app'dan import qilmaydi." },
          ],
        },
      ],
    },
  },
  {
    files: ['src/shared/api/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            { group: ['@/features/*', '@/app/*'], message: "shared features/app'dan import qilmaydi." },
          ],
        },
      ],
    },
  },
  {
    // features: app'ni bilmaydi, boshqa feature'ga faqat index.ts orqali kiradi
    files: ['src/features/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          paths: [AXIOS_ONLY_IN_SHARED_API],
          patterns: [
            { group: ['@/app/*'], message: "features app'dan import qilmaydi. Yo'llar: '@/shared/config'." },
            {
              group: ['@/features/*/*'],
              message: "Boshqa feature'ga faqat ochiq API orqali: '@/features/<nom>'.",
            },
          ],
        },
      ],
    },
  },
  {
    files: ['src/app/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          paths: [AXIOS_ONLY_IN_SHARED_API],
          patterns: [
            {
              group: ['@/features/*/*'],
              message: "Feature'ga faqat ochiq API orqali: '@/features/<nom>'.",
            },
          ],
        },
      ],
    },
  },
])
