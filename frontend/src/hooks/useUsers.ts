import { useMutation, useQueryClient } from '@tanstack/react-query'
import { usersService } from '@/services/users.service'
import type { UpdateUserData } from '@/services/users.service'
import { useAuthStore } from '@/stores/authStore'
import { toast } from 'sonner'

export function useUpdateUser() {
  const queryClient = useQueryClient()
  const setUser = useAuthStore((state) => state.setUser)
  const user = useAuthStore((state) => state.user)

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateUserData }) =>
      usersService.updateUser(id, data),
    onSuccess: (updatedUser) => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      if (user) {
        setUser({
          ...user,
          ...updatedUser,
          name: `${updatedUser.first_name || ''} ${updatedUser.last_name || ''}`.trim() || user.name,
        })
      }
      toast.success('Profile updated')
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to update profile')
    },
  })
}
