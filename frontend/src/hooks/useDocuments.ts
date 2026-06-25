import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { documentsService } from '@/services/documents.service'
import type { DocumentQueryParams } from '@/services/documents.service'
import { toast } from 'sonner'

export function useDocuments(params?: DocumentQueryParams) {
  return useQuery({
    queryKey: ['documents', params],
    queryFn: () => documentsService.getDocuments(params),
  })
}

export function useDocument(id: string) {
  return useQuery({
    queryKey: ['document', id],
    queryFn: () => documentsService.getDocument(id),
    enabled: !!id,
  })
}

export function useUploadDocument() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({
      file,
      projectId,
      knowledgeBaseId,
    }: {
      file: File
      projectId?: string
      knowledgeBaseId?: string
    }) => documentsService.uploadDocument(file, projectId, knowledgeBaseId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['documents'] })
      toast.success('Document uploaded successfully')
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to upload document')
    },
  })
}

export function useDeleteDocument() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: string) => documentsService.deleteDocument(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['documents'] })
      toast.success('Document deleted successfully')
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to delete document')
    },
  })
}

export function useReprocessDocument() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: string) => documentsService.reprocessDocument(id),
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: ['document', id] })
      queryClient.invalidateQueries({ queryKey: ['documents'] })
      toast.success('Document reprocessing started')
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to reprocess document')
    },
  })
}

export function useDocumentVersions(id: string) {
  return useQuery({
    queryKey: ['document-versions', id],
    queryFn: () => documentsService.getDocumentVersions(id),
    enabled: !!id,
  })
}
