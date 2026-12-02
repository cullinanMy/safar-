import { useEffect, useState } from 'react'

/**
 * Qiymatni kechiktiradi. Qidiruvda har harfga so'rov ketmasligi uchun.
 * @example const debounced = useDebounce(search, 400)
 */
export function useDebounce<T>(value: T, delay = 400): T {
  const [debounced, setDebounced] = useState(value)

  useEffect(() => {
    const timer = setTimeout(() => setDebounced(value), delay)
    return () => clearTimeout(timer)
  }, [value, delay])

  return debounced
}
