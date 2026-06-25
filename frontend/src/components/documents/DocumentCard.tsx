import { Link } from 'react-router-dom'
import {
  Card,
  CardContent,
  CardFooter,
} from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  FileText,
  Download,
  Trash2,
  RefreshCw,
  File,
  Image,
  Table as TableIcon,
} from 'lucide-react'
import { formatDate, formatBytes } from '@/lib/utils'
import type { Document } from '@/types'

interface DocumentCardProps {
  document: Document
  onDownload: (id: string) => void
  onDelete: (id: string) => void
  onReprocess: (id: string) => void
}

function getFileIcon(fileType: string) {
  const type = fileType?.toLowerCase() || ''
  if (type.includes('pdf')) return FileText
  if (type.includes('image') || type.includes('png') || type.includes('jpg'))
    return Image
  if (type.includes('sheet') || type.includes('csv') || type.includes('xls'))
    return TableIcon
  return File
}

export function DocumentCard({
  document: doc,
  onDownload,
  onDelete,
  onReprocess,
}: DocumentCardProps) {
  const Icon = getFileIcon(doc.file_type)

  return (
    <Card className="group hover:shadow-md transition-shadow">
      <CardContent className="p-5">
        <div className="flex items-start gap-3">
          <div className="p-2 rounded-lg bg-primary/10">
            <Icon className="h-6 w-6 text-primary" />
          </div>
          <div className="flex-1 min-w-0">
            <Link
              to={`/documents/${doc.id}`}
              className="font-medium hover:text-primary transition-colors line-clamp-1"
            >
              {doc.original_filename}
            </Link>
            <div className="flex items-center gap-3 mt-1 text-xs text-muted-foreground">
              <span className="uppercase">{doc.file_type}</span>
              <span>{formatBytes(doc.file_size)}</span>
              {doc.page_count > 0 && <span>{doc.page_count} pages</span>}
            </div>
          </div>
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
            className="shrink-0"
          >
            {doc.status}
          </Badge>
        </div>
      </CardContent>
      <CardFooter className="px-5 py-3 border-t bg-muted/30 flex justify-between">
        <span className="text-xs text-muted-foreground">
          {formatDate(doc.created_at)}
        </span>
        <div className="flex items-center gap-1">
          <Button
            variant="ghost"
            size="icon"
            className="h-8 w-8"
            onClick={() => onDownload(doc.id)}
          >
            <Download className="h-4 w-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            className="h-8 w-8"
            onClick={() => onReprocess(doc.id)}
          >
            <RefreshCw className="h-4 w-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            className="h-8 w-8 text-destructive"
            onClick={() => onDelete(doc.id)}
          >
            <Trash2 className="h-4 w-4" />
          </Button>
        </div>
      </CardFooter>
    </Card>
  )
}
