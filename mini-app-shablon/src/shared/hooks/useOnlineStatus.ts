import { useSyncExternalStore } from 'react'

function subscribe(cb: () => void) {
  window.addEventListener('online', cb)
  window.addEventListener('offline', cb)
  return () => {
    window.removeEventListener('online', cb)
    window.removeEventListener('offline', cb)
  }
}

/** Internet bor-yo'qligi. */
export function useOnlineStatus() {
  return useSyncExternalStore(subscribe, () => navigator.onLine)
}
