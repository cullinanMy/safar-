import { useEffect, useEffectEvent, useRef } from 'react'

/**
 * Element ko'rinsa callback chaqiradi. Infinite scroll uchun.
 * @example const ref = useIntersectionObserver(() => fetchNextPage(), hasNextPage)
 *          <div ref={ref} />
 */
export function useIntersectionObserver<T extends Element = HTMLDivElement>(
  onIntersect: () => void,
  enabled = true,
  options: IntersectionObserverInit = { rootMargin: '200px' },
) {
  const ref = useRef<T>(null)
  const handle = useEffectEvent(onIntersect)
  const { root, rootMargin, threshold } = options

  useEffect(() => {
    const el = ref.current
    if (!el || !enabled) return
    const observer = new IntersectionObserver(
      ([entry]) => entry?.isIntersecting && handle(),
      { root, rootMargin, threshold },
    )
    observer.observe(el)
    return () => observer.disconnect()
  }, [enabled, root, rootMargin, threshold])

  return ref
}
