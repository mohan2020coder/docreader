import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDate, formatBytes } from '@/lib/utils'
import type { Document } from '@/types'

interface RecentUploadsProps {
  documents?: Document[]
  isLoading?: boolean
}

export function RecentUploads({ documents, isLoading }: RecentUploadsProps) {
  if (isLoading) {
    return (
      <div className="space-y-3">
        {Array.from({ length: 5 }).map((_, i) => (
          <Skeleton key={i} className="h-12 w-full" />
        ))}
      </div>
    )
  }

  if (!documents?.length) {
    return (
      <div className="text-center py-12 text-muted-foreground">
        <p>No documents uploaded yet</p>
      </div>
    )
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Name</TableHead>
          <TableHead>Type</TableHead>
          <TableHead>Size</TableHead>
          <TableHead>Status</TableHead>
          <TableHead>Date</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {documents.map((doc) => (
          <TableRow key={doc.id}>
            <TableCell className="font-medium max-w-[200px] truncate">
              {doc.original_filename}
            </TableCell>
            <TableCell className="uppercase text-xs">{doc.file_type}</TableCell>
            <TableCell>{formatBytes(doc.file_size)}</TableCell>
            <TableCell>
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
            </TableCell>
            <TableCell className="text-muted-foreground">
              {formatDate(doc.created_at)}
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}
