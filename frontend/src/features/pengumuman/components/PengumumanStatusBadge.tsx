import { Badge } from '@/components/ui/badge'

export function PengumumanStatusBadge({ isPublished }: { isPublished: boolean }) {
  return (
    <Badge variant={isPublished ? 'success' : 'secondary'}>{isPublished ? 'Terbit' : 'Draf'}</Badge>
  )
}
