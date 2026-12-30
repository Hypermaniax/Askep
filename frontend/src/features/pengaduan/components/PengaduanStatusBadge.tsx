import { Badge } from '@/components/ui/badge'

import type { StatusPengaduan } from '../api'
import { PENGADUAN_STATUS_LABEL } from '../constants'

const statusVariants: Record<StatusPengaduan, 'outline' | 'secondary' | 'success' | 'destructive'> =
  {
    baru: 'outline',
    diproses: 'secondary',
    selesai: 'success',
    ditolak: 'destructive',
  }

export function PengaduanStatusBadge({ status }: { status: StatusPengaduan }) {
  return <Badge variant={statusVariants[status]}>{PENGADUAN_STATUS_LABEL[status] ?? status}</Badge>
}
