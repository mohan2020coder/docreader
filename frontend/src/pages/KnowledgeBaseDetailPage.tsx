import { useState } from 'react'
import { useParams, Link, useNavigate } from 'react-router-dom'
import {
  ArrowLeft,
  Plus,
  Trash2,
  RefreshCw,
  FileText,
  Database,
  BookOpen,
  X,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { Progress } from '@/components/ui/progress'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { AssignDocumentsDialog } from '@/components/knowledgebase/AssignDocumentsDialog'
import {
  useKnowledgeBase,
  useDeleteKnowledgeBase,
  useRebuildEmbeddings,
  useIndexingStatus,
  useRemoveDocument,
} from '@/hooks/useKnowledgeBases'
import { useDocuments } from '@/hooks/useDocuments'
import { formatDate, formatBytes, getStatusColor } from '@/lib/utils'
import { toast } from 'sonner'

export function KnowledgeBaseDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [assignOpen, setAssignOpen] = useState(false)
  const { data: kb, isLoading } = useKnowledgeBase(id!)
  const { data: indexingStatus } = useIndexingStatus(id!)
  const deleteMutation = useDeleteKnowledgeBase()
  const rebuildMutation = useRebuildEmbeddings()
  const removeDocumentMutation = useRemoveDocument()
  const { data: docsData, isLoading: docsLoading } = useDocuments({
    knowledge_base_id: id!,
    per_page: 50,
  })

  const documents = docsData?.data || []

  const handleRemoveDocument = async (docId: string) => {
    if (window.confirm('Remove this document from the knowledge base?')) {
      await removeDocumentMutation.mutateAsync({ id: id!, docId })
    }
  }

  const handleDelete = async () => {
    if (window.confirm('Delete this knowledge base permanently?')) {
      await deleteMutation.mutateAsync(id!)
      navigate('/knowledge-bases')
    }
  }

  const handleRebuild = async () => {
    await rebuildMutation.mutateAsync(id!)
  }

  if (isLoading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-8 w-64" />
        <div className="grid gap-6 md:grid-cols-3">
          <Skeleton className="h-32" />
          <Skeleton className="h-32" />
          <Skeleton className="h-32" />
        </div>
      </div>
    )
  }

  if (!kb) {
    return (
      <div className="text-center py-12">
        <p className="text-muted-foreground">Knowledge base not found</p>
        <Button variant="outline" className="mt-4" asChild>
          <Link to="/knowledge-bases">Back to Knowledge Bases</Link>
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
                {kb.name}
              </h1>
              <Badge
                variant={
                  kb.status === 'ready'
                    ? 'success'
                    : kb.status === 'indexing'
                      ? 'info'
                      : 'warning'
                }
              >
                {kb.status}
              </Badge>
            </div>
            <p className="text-sm text-muted-foreground">
              {kb.description || 'No description'}
            </p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={handleRebuild}
          >
            <RefreshCw className="h-4 w-4 mr-2" />
            Rebuild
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

      {/* Indexing progress */}
      {indexingStatus && indexingStatus.status === 'indexing' && (
        <Card>
          <CardContent className="pt-6">
            <div className="space-y-2">
              <div className="flex justify-between text-sm">
                <span>Indexing in progress...</span>
                <span className="text-muted-foreground">{indexingStatus.index_progress}</span>
              </div>
              <Progress
                value={
                  indexingStatus.document_count > 0
                    ? (indexingStatus.vector_count / indexingStatus.document_count) * 100
                    : 0
                }
              />
            </div>
          </CardContent>
        </Card>
      )}

      {/* Stats */}
      <div className="grid gap-4 md:grid-cols-3">
        <Card>
          <CardContent className="pt-6">
            <div className="flex items-center gap-3">
              <div className="p-2 rounded-lg bg-primary/10">
                <FileText className="h-5 w-5 text-primary" />
              </div>
              <div>
                <p className="text-sm text-muted-foreground">Documents</p>
                <p className="text-2xl font-bold">{kb.document_count}</p>
              </div>
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="pt-6">
            <div className="flex items-center gap-3">
              <div className="p-2 rounded-lg bg-primary/10">
                <Database className="h-5 w-5 text-primary" />
              </div>
              <div>
                <p className="text-sm text-muted-foreground">Vectors</p>
                <p className="text-2xl font-bold">{kb.vector_count}</p>
              </div>
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="pt-6">
            <div className="flex items-center gap-3">
              <div className="p-2 rounded-lg bg-primary/10">
                <BookOpen className="h-5 w-5 text-primary" />
              </div>
              <div>
                <p className="text-sm text-muted-foreground">Created</p>
                <p className="text-2xl font-bold">
                  {formatDate(kb.created_at)}
                </p>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Documents */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle className="text-lg">Documents</CardTitle>
          <Button size="sm" onClick={() => setAssignOpen(true)}>
            <Plus className="h-4 w-4 mr-2" />
            Assign
          </Button>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Type</TableHead>
                <TableHead>Size</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Chunks</TableHead>
                <TableHead>Date</TableHead>
                <TableHead className="w-10"></TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {docsLoading ? (
                <TableRow>
                  <TableCell colSpan={6} className="text-center py-8">
                    <Skeleton className="h-8 w-full" />
                  </TableCell>
                </TableRow>
              ) : documents.length === 0 ? (
                <TableRow>
                  <TableCell
                    colSpan={6}
                    className="text-center text-muted-foreground py-8"
                  >
                    No assigned documents
                  </TableCell>
                </TableRow>
              ) : (
                documents.map((doc) => (
                  <TableRow key={doc.id}>
                    <TableCell className="font-medium max-w-[200px] truncate">
                      {doc.original_filename}
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {doc.file_type?.toUpperCase()}
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {formatBytes(doc.file_size)}
                    </TableCell>
                    <TableCell>
                      <span
                        className={`inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium ${getStatusColor(doc.status)}`}
                      >
                        {doc.status}
                      </span>
                    </TableCell>
                    <TableCell className="text-muted-foreground text-sm">
                      {doc.page_count != null && doc.page_count > 0 ? `${doc.page_count} pages` : '-'} / {doc.chunk_count != null && doc.chunk_count > 0 ? `${doc.chunk_count} chunks` : '-'}
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {formatDate(doc.created_at)}
                    </TableCell>
                    <TableCell>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-8 w-8 text-muted-foreground hover:text-destructive"
                        onClick={() => handleRemoveDocument(doc.id)}
                        title="Remove from knowledge base"
                      >
                        <X className="h-4 w-4" />
                      </Button>
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <AssignDocumentsDialog
        open={assignOpen}
        onOpenChange={setAssignOpen}
        knowledgeBaseId={id!}
      />
    </div>
  )
}
