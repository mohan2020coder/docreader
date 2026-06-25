import { create } from 'zustand'
import type { User } from '@/types'
import { authService } from '@/services/auth.service'

interface AuthState {
  user: User | null
  isAuthenticated: boolean
  isLoading: boolean
  login: (email: string, password: string) => Promise<void>
  register: (
    firstName: string,
    lastName: string,
    email: string,
    password: string,
    orgName: string,
    orgSlug: string
  ) => Promise<void>
  logout: () => Promise<void>
  checkAuth: () => Promise<void>
  setUser: (user: User) => void
}

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  isAuthenticated: false,
  isLoading: true,

  login: async (email: string, password: string) => {
    const response = await authService.login({ email, password })
    localStorage.setItem('access_token', response.access_token)
    localStorage.setItem('refresh_token', response.refresh_token)
    set({
      user: {
        ...response.user,
        name: `${response.user.first_name || ''} ${response.user.last_name || ''}`.trim() || 'User',
      },
      isAuthenticated: true,
    })
  },

  register: async (
    firstName: string,
    lastName: string,
    email: string,
    password: string,
    orgName: string,
    orgSlug: string
  ) => {
    const response = await authService.register({
      email,
      password,
      first_name: firstName,
      last_name: lastName,
      org_name: orgName,
      org_slug: orgSlug,
    })
    localStorage.setItem('access_token', response.access_token)
    localStorage.setItem('refresh_token', response.refresh_token)
    set({
      user: {
        ...response.user,
        name: `${firstName} ${lastName}`.trim() || 'User',
      },
      isAuthenticated: true,
    })
  },

  logout: async () => {
    try {
      await authService.logout()
    } catch {
      // Ignore logout errors
    } finally {
      localStorage.removeItem('access_token')
      localStorage.removeItem('refresh_token')
      set({ user: null, isAuthenticated: false })
    }
  },

  setUser: (user: User) => set({ user, isAuthenticated: true }),

  checkAuth: async () => {
    const token = localStorage.getItem('access_token')
    if (!token) {
      set({ user: null, isAuthenticated: false, isLoading: false })
      return
    }
    try {
      const user = await authService.getMe()
      set({
        user: {
          ...user,
          name: `${user.first_name || ''} ${user.last_name || ''}`.trim() || 'User',
        },
        isAuthenticated: true,
        isLoading: false,
      })
    } catch {
      localStorage.removeItem('access_token')
      localStorage.removeItem('refresh_token')
      set({ user: null, isAuthenticated: false, isLoading: false })
    }
  },
}))
