import { useQuery } from '@tanstack/react-query'
import { organizationsService } from '@/services/organizations.service'

export function useOrganization(id: string | undefined) {
  return useQuery({
    queryKey: ['organization', id],
    queryFn: () => organizationsService.getOrganization(id!),
    enabled: !!id,
  })
}

export function useOrganizationStats(id: string | undefined) {
  return useQuery({
    queryKey: ['organization-stats', id],
    queryFn: () => organizationsService.getOrganizationStats(id!),
    enabled: !!id,
  })
}
