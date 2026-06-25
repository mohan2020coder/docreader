import { useState, useEffect } from 'react'
import { Upload, Grid3X3, List } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { DocumentList } from '@/components/documents/DocumentList'
import { DocumentCard } from '@/components/documents/DocumentCard'
import { UploadDialog } from '@/components/documents/UploadDialog'
import {
  useDocuments,
  useDeleteDocument,
  useReprocessDocument,
} from '@/hooks/useDocuments'
import { useProjects, useCreateProject } from '@/hooks/useProjects'
import { documentsService } from '@/services/documents.service'
import { toast } from 'sonner'
import type { DocumentQueryParams } from '@/services/documents.service'

export function DocumentsPage() {
  const [uploadOpen, setUploadOpen] = useState(false)
  const [viewMode, setViewMode] = useState<'list' | 'grid'>('list')
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState('all')
  const [page, setPage] = useState(1)
  const [projectId, setProjectId] = useState<string | undefined>(undefined)

  const { data: projects, isLoading: projectsLoading } = useProjects()
  const createProject = useCreateProject()

  useEffect(() => {
    if (!projectsLoading && projects?.data) {
      if (projects.data.length > 0) {
        setProjectId(projects.data[0].id)
      }
    }
  }, [projects, projectsLoading])

  const handleOpenUpload = () => {
    if (projectsLoading) return
    if (!projectId) {
      createProject.mutate(
        { name: 'Default Project', description: 'Auto-created default project' },
        {
          onSuccess: (project) => {
            setProjectId(project.id)
            setUploadOpen(true)
          },
        }
      )
      return
    }
    setUploadOpen(true)
  }

  const params: DocumentQueryParams = {
    page,
    per_page: 10,
    search: search || undefined,
    status: status !== 'all' ? status : undefined,
    project_id: projectId,
  }

  const { data, isLoading } = useDocuments(params)
  const deleteMutation = useDeleteDocument()
  const reprocessMutation = useReprocessDocument()

  const handleDelete = async (id: string) => {
    if (window.confirm('Are you sure you want to delete this document?')) {
      await deleteMutation.mutateAsync(id)
    }
  }

  const handleDownload = async (id: string) => {
    try {
      const blob = await documentsService.downloadDocument(id)
      const url = window.URL.createObjectURL(blob)
      const a = window.document.createElement('a')
      a.href = url
      a.download = 'document'
      a.click()
      window.URL.revokeObjectURL(url)
    } catch {
      toast.error('Failed to download document')
    }
  }

  const handleReprocess = async (id: string) => {
    await reprocessMutation.mutateAsync(id)
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Documents</h1>
          <p className="text-muted-foreground">
            Manage and upload your documents
          </p>
        </div>
        <div className="flex items-center gap-2">
          <div className="border rounded-lg p-1 flex">
            <Button
              variant={viewMode === 'list' ? 'secondary' : 'ghost'}
              size="icon"
              className="h-8 w-8"
              onClick={() => setViewMode('list')}
            >
              <List className="h-4 w-4" />
            </Button>
            <Button
              variant={viewMode === 'grid' ? 'secondary' : 'ghost'}
              size="icon"
              className="h-8 w-8"
              onClick={() => setViewMode('grid')}
            >
              <Grid3X3 className="h-4 w-4" />
            </Button>
          </div>
          <Button onClick={handleOpenUpload}>
            <Upload className="h-4 w-4 mr-2" />
            Upload
          </Button>
        </div>
      </div>

      {viewMode === 'list' ? (
        <DocumentList
          data={data}
          isLoading={isLoading}
          onSearch={(q) => {
            setSearch(q)
            setPage(1)
          }}
          onStatusFilter={(s) => {
            setStatus(s)
            setPage(1)
          }}
          onPageChange={setPage}
          onDelete={handleDelete}
          onDownload={handleDownload}
          onReprocess={handleReprocess}
          searchQuery={search}
          statusFilter={status}
        />
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {data?.data.map((doc) => (
            <DocumentCard
              key={doc.id}
              document={doc}
              onDownload={handleDownload}
              onDelete={handleDelete}
              onReprocess={handleReprocess}
            />
          ))}
        </div>
      )}

      <UploadDialog open={uploadOpen} onOpenChange={setUploadOpen} projectId={projectId} />
    </div>
  )
}
