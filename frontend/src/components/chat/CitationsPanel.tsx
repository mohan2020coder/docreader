import { X, FileText, Download, ExternalLink } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'
import type { Citation } from '@/types'

interface CitationsPanelProps {
  citations: Citation[]
  onClose: () => void
  onDownload?: (documentId: string) => void
}

export function CitationsPanel({
  citations,
  onClose,
  onDownload,
}: CitationsPanelProps) {
  if (!citations.length) return null

  return (
    <div className="border-l bg-card w-80 flex flex-col">
      <div className="flex items-center justify-between p-4 border-b">
        <h3 className="font-semibold text-sm">
          Citations ({citations.length})
        </h3>
        <Button variant="ghost" size="icon" className="h-7 w-7" onClick={onClose}>
          <X className="h-4 w-4" />
        </Button>
      </div>

      <ScrollArea className="flex-1">
        <div className="p-3 space-y-3">
          {citations.map((citation, index) => (
            <div
              key={citation.id}
              className="border rounded-lg p-3 space-y-2 hover:bg-muted/50 transition-colors"
            >
              <div className="flex items-start justify-between gap-2">
                <div className="flex items-center gap-2 min-w-0">
                  <FileText className="h-4 w-4 shrink-0 text-muted-foreground" />
                  <span className="text-sm font-medium truncate">
                    {citation.document_name}
                  </span>
                </div>
                <Badge variant="outline" className="shrink-0 text-xs">
                  {Math.round(citation.score * 100)}%
                </Badge>
              </div>

              {citation.page_number && (
                <p className="text-xs text-muted-foreground">
                  Page {citation.page_number}
                </p>
              )}

              <p className="text-xs text-muted-foreground line-clamp-3 leading-relaxed">
                {citation.excerpt}
              </p>

              {onDownload && (
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-7 text-xs w-full justify-start"
                  onClick={() => onDownload(citation.document_id)}
                >
                  <Download className="h-3 w-3 mr-1" />
                  Download source
                </Button>
              )}
            </div>
          ))}
        </div>
      </ScrollArea>
    </div>
  )
}
