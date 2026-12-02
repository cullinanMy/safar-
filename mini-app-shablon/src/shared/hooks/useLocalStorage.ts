import { useCallback, useState } from 'react'

/**
 * useState + localStorage. Global holat uchun zustand persist afzal.
 * Bu hook — bitta komponentga tegishli kichik qiymatlar uchun.
 */
export function useLocalStorage<T>(key: string, initialValue: T) {
  const [value, setValue] = useState<T>(() => {
    try {
      const raw = localStorage.getItem(key)
      return raw ? (JSON.parse(raw) as T) : initialValue
    } catch {
      return initialValue
    }
  })

  const set = useCallback(
    (next: T | ((prev: T) => T)) => {
      setValue((prev) => {
        const resolved = next instanceof Function ? next(prev) : next
        try {
          localStorage.setItem(key, JSON.stringify(resolved))
        } catch {
          /* quota yoki private mode — e'tiborsiz */
        }
        return resolved
      })
    },
    [key],
  )

  const remove = useCallback(() => {
    localStorage.removeItem(key)
    setValue(initialValue)
  }, [key, initialValue])

  return [value, set, remove] as const
}
