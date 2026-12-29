import { Badge } from '@/components/ui/badge'

export function KegiatanPublikasiBadge({ tampilDiPublik }: { tampilDiPublik: boolean }) {
  return (
    <Badge variant={tampilDiPublik ? 'secondary' : 'outline'}>
      {tampilDiPublik ? 'Tampil di publik' : 'Internal'}
    </Badge>
  )
}
