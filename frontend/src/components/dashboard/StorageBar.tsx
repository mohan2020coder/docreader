import { Progress } from '@/components/ui/progress'
import { formatBytes } from '@/lib/utils'

interface StorageBarProps {
  used: number
  limit: number
}

export function StorageBar({ used, limit }: StorageBarProps) {
  const percentage = Math.min((used / limit) * 100, 100)

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between text-sm">
        <span className="text-muted-foreground">Storage Used</span>
        <span className="font-medium">
          {formatBytes(used)} / {formatBytes(limit)}
        </span>
      </div>
      <Progress value={percentage} className="h-3" />
      <p className="text-xs text-muted-foreground">
        {percentage.toFixed(1)}% of storage used
      </p>
    </div>
  )
}
