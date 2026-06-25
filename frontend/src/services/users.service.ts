import api from '@/lib/api'
import type { User } from '@/types'

export interface UpdateUserData {
  first_name: string
  last_name: string
}

export const usersService = {
  async updateUser(id: string, data: UpdateUserData): Promise<User> {
    const response = await api.put<User>(`/users/${id}`, data)
    return response.data
  },
}
