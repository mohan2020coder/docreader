import { useAuthStore } from '@/stores/authStore'
import { useEffect } from 'react'

export function useAuth() {
  const store = useAuthStore()

  useEffect(() => {
    if (store.isLoading) {
      store.checkAuth()
    }
  }, [])

  return store
}
