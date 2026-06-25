import { useParams, Link, useNavigate } from 'react-router-dom'
import { ArrowLeft, Download, RefreshCw, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { Separator } from '@/components/ui/separator'
import {
  useDocument,
  useDocumentVersions,
  useDeleteDocument,
  useReprocessDocument,
} from '@/hooks/useDocuments'
import { documentsService } from '@/services/documents.service'
import { formatDate, formatBytes, formatDateTime } from '@/lib/utils'
import { toast } from 'sonner'

export function DocumentDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { data: doc, isLoading } = useDocument(id!)
  const { data: versions } = useDocumentVersions(id!)
  const deleteMutation = useDeleteDocument()
  const reprocessMutation = useReprocessDocument()

  const handleDelete = async () => {
    if (window.confirm('Delete this document permanently?')) {
      await deleteMutation.mutateAsync(id!)
      navigate('/documents')
    }
  }

  const handleDownload = async () => {
    try {
      const blob = await documentsService.downloadDocument(id!)
      const url = window.URL.createObjectURL(blob)
      const a = window.document.createElement('a')
      a.href = url
      a.download = doc?.original_filename || 'document'
      a.click()
      window.URL.revokeObjectURL(url)
    } catch {
      toast.error('Failed to download document')
    }
  }

  if (isLoading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-8 w-64" />
        <div className="grid gap-6 md:grid-cols-2">
          <Skeleton className="h-48" />
          <Skeleton className="h-48" />
        </div>
      </div>
    )
  }

  if (!doc) {
    return (
      <div className="text-center py-12">
        <p className="text-muted-foreground">Document not found</p>
        <Button variant="outline" className="mt-4" asChild>
          <Link to="/documents">Back to Documents</Link>
        </Button>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-4">
          <Button variant="ghost" size="icon" onClick={() => navigate(-1)}>
            <ArrowLeft className="h-4 w-4" />
          </Button>
          <div>
            <div className="flex items-center gap-3">
              <h1 className="text-2xl font-bold tracking-tight">
                {doc.original_filename}
              </h1>
              <Badge
                variant={
                  doc.status === 'indexed'
                    ? 'success'
                    : doc.status === 'processing'
                      ? 'info'
                      : doc.status === 'failed'
                        ? 'destructive'
                        : 'warning'
                }
              >
                {doc.status}
              </Badge>
            </div>
            <p className="text-sm text-muted-foreground">
              Uploaded {formatDate(doc.created_at)}
            </p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" onClick={handleDownload}>
            <Download className="h-4 w-4 mr-2" />
            Download
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() => reprocessMutation.mutate(id!)}
          >
            <RefreshCw className="h-4 w-4 mr-2" />
            Reprocess
          </Button>
          <Button
            variant="destructive"
            size="sm"
            onClick={handleDelete}
          >
            <Trash2 className="h-4 w-4 mr-2" />
            Delete
          </Button>
        </div>
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        {/* Metadata */}
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">Details</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <div>
                <p className="text-sm text-muted-foreground">File Type</p>
                <p className="font-medium uppercase">{doc.file_type}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">File Size</p>
                <p className="font-medium">{formatBytes(doc.file_size)}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">Pages</p>
                <p className="font-medium">{doc.page_count || '-'}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">Chunks</p>
                <p className="font-medium">{doc.chunk_count || '-'}</p>
              </div>
            </div>
            <Separator />
            <div>
              <p className="text-sm text-muted-foreground">Status</p>
              <p className="font-medium capitalize">{doc.status}</p>
            </div>
            {doc.error_message && (
              <div>
                <p className="text-sm text-muted-foreground">Error</p>
                <p className="font-medium text-destructive text-sm">
                  {doc.error_message}
                </p>
              </div>
            )}
          </CardContent>
        </Card>

        {/* Timeline */}
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">Timeline</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div>
              <p className="text-sm text-muted-foreground">Created</p>
              <p className="font-medium">{formatDateTime(doc.created_at)}</p>
            </div>
            <div>
              <p className="text-sm text-muted-foreground">Last Updated</p>
              <p className="font-medium">{formatDateTime(doc.updated_at)}</p>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Versions */}
      {versions && versions.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">Versions</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-2">
              {versions.map((v) => (
                <div
                  key={v.id}
                  className="flex items-center justify-between py-2 border-b last:border-0"
                >
                  <div>
                    <p className="font-medium">
                      Version {v.version_number}
                    </p>
                    <p className="text-sm text-muted-foreground">
                      {formatBytes(v.file_size)} ·{' '}
                      {v.page_count} pages · {v.chunk_count} chunks
                    </p>
                  </div>
                  <span className="text-sm text-muted-foreground">
                    {formatDate(v.created_at)}
                  </span>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  )
}
