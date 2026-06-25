import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { knowledgeBaseService } from '@/services/knowledgebase.service'
import type {
  CreateKnowledgeBaseData,
  UpdateKnowledgeBaseData,
} from '@/services/knowledgebase.service'
import { toast } from 'sonner'

export function useKnowledgeBases(projectId?: string) {
  return useQuery({
    queryKey: ['knowledge-bases', projectId],
    queryFn: () => knowledgeBaseService.getKnowledgeBases(projectId),
  })
}

export function useKnowledgeBase(id: string) {
  return useQuery({
    queryKey: ['knowledge-base', id],
    queryFn: () => knowledgeBaseService.getKnowledgeBase(id),
    enabled: !!id,
    refetchInterval: (query) => {
      const data = query.state.data
      if (data?.status === 'indexing') {
        return 3000
      }
      return false
    },
  })
}

export function useCreateKnowledgeBase() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: CreateKnowledgeBaseData) =>
      knowledgeBaseService.createKnowledgeBase(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['knowledge-bases'] })
      toast.success('Knowledge base created successfully')
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to create knowledge base')
    },
  })
}

export function useUpdateKnowledgeBase() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateKnowledgeBaseData }) =>
      knowledgeBaseService.updateKnowledgeBase(id, data),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: ['knowledge-base', id] })
      queryClient.invalidateQueries({ queryKey: ['knowledge-bases'] })
      toast.success('Knowledge base updated')
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to update knowledge base')
    },
  })
}

export function useDeleteKnowledgeBase() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: string) => knowledgeBaseService.deleteKnowledgeBase(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['knowledge-bases'] })
      toast.success('Knowledge base deleted')
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to delete knowledge base')
    },
  })
}

export function useAssignDocuments() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({
      id,
      documentIds,
    }: {
      id: string
      documentIds: string[]
    }) => knowledgeBaseService.assignDocuments(id, documentIds),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: ['knowledge-base', id] })
      queryClient.invalidateQueries({ queryKey: ['knowledge-bases'] })
      queryClient.invalidateQueries({ queryKey: ['documents'] })
      toast.success('Documents assigned successfully')
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to assign documents')
    },
  })
}

export function useRemoveDocument() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({ id, docId }: { id: string; docId: string }) =>
      knowledgeBaseService.removeDocument(id, docId),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: ['knowledge-base', id] })
      queryClient.invalidateQueries({ queryKey: ['documents'] })
      toast.success('Document removed from knowledge base')
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to remove document')
    },
  })
}

export function useRebuildEmbeddings() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: string) =>
      knowledgeBaseService.rebuildEmbeddings(id),
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: ['knowledge-base', id] })
      toast.success('Embedding rebuild started')
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to rebuild embeddings')
    },
  })
}

export function useIndexingStatus(id: string) {
  return useQuery({
    queryKey: ['indexing-status', id],
    queryFn: () => knowledgeBaseService.getIndexingStatus(id),
    enabled: !!id,
    refetchInterval: (query) => {
      const data = query.state.data
      if (data?.status === 'active' || data?.status === 'error') {
        return false
      }
      return 3000
    },
  })
}
