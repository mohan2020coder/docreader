import { Link } from 'react-router-dom'
import {
  Card,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import {
  BookOpen,
  FileText,
  Database,
  Trash2,
  Settings,
  Plus,
} from 'lucide-react'
import { formatDate } from '@/lib/utils'
import type { KnowledgeBase } from '@/types'

interface KBListProps {
  knowledgeBases?: KnowledgeBase[]
  isLoading?: boolean
  onDelete: (id: string) => void
  onCreateClick: () => void
}

export function KBList({
  knowledgeBases,
  isLoading,
  onDelete,
  onCreateClick,
}: KBListProps) {
  if (isLoading) {
    return (
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {Array.from({ length: 6 }).map((_, i) => (
          <Card key={i}>
            <CardHeader>
              <Skeleton className="h-5 w-3/4" />
              <Skeleton className="h-4 w-full" />
            </CardHeader>
            <CardContent>
              <Skeleton className="h-4 w-1/2" />
            </CardContent>
            <CardFooter>
              <Skeleton className="h-9 w-full" />
            </CardFooter>
          </Card>
        ))}
      </div>
    )
  }

  if (!knowledgeBases?.length) {
    return (
      <div className="text-center py-16">
        <BookOpen className="h-16 w-16 mx-auto text-muted-foreground/50" />
        <h3 className="mt-4 text-lg font-medium">No knowledge bases yet</h3>
        <p className="text-muted-foreground mt-1">
          Create a knowledge base to organize your documents
        </p>
        <Button className="mt-6" onClick={onCreateClick}>
          <Plus className="h-4 w-4 mr-2" />
          Create Knowledge Base
        </Button>
      </div>
    )
  }

  return (
    <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
      {knowledgeBases.map((kb) => (
        <Card key={kb.id} className="group hover:shadow-md transition-shadow">
          <CardHeader>
            <div className="flex items-start justify-between">
              <div className="flex items-center gap-3">
                <div className="p-2 rounded-lg bg-primary/10">
                  <BookOpen className="h-5 w-5 text-primary" />
                </div>
                <div>
                  <CardTitle className="text-lg">
                    <Link
                      to={`/knowledge-bases/${kb.id}`}
                      className="hover:text-primary transition-colors"
                    >
                      {kb.name}
                    </Link>
                  </CardTitle>
                  <p className="text-sm text-muted-foreground line-clamp-2 mt-1">
                    {kb.description || 'No description'}
                  </p>
                </div>
              </div>
              <Badge
                variant={
                  kb.status === 'ready'
                    ? 'success'
                    : kb.status === 'indexing'
                      ? 'info'
                      : 'warning'
                }
                className="shrink-0"
              >
                {kb.status}
              </Badge>
            </div>
          </CardHeader>
          <CardContent>
            <div className="flex items-center gap-4 text-sm text-muted-foreground">
              <div className="flex items-center gap-1">
                <FileText className="h-4 w-4" />
                <span>{kb.document_count} documents</span>
              </div>
              <div className="flex items-center gap-1">
                <Database className="h-4 w-4" />
                <span>{kb.vector_count} vectors</span>
              </div>
            </div>
          </CardContent>
          <CardFooter className="border-t pt-4 flex justify-between">
            <span className="text-xs text-muted-foreground">
              Created {formatDate(kb.created_at)}
            </span>
            <div className="flex gap-1">
              <Button variant="ghost" size="icon" className="h-8 w-8" asChild>
                <Link to={`/knowledge-bases/${kb.id}`}>
                  <Settings className="h-4 w-4" />
                </Link>
              </Button>
              <Button
                variant="ghost"
                size="icon"
                className="h-8 w-8 text-destructive"
                onClick={() => onDelete(kb.id)}
              >
                <Trash2 className="h-4 w-4" />
              </Button>
            </div>
          </CardFooter>
        </Card>
      ))}
    </div>
  )
}
