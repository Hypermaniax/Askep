import { Badge } from '@/components/ui/badge'

import type { StatusKehadiran } from '../api'
import { STATUS_KEHADIRAN_BADGE, STATUS_KEHADIRAN_LABEL } from '../constants'

export function KehadiranStatusBadge({ status }: { status: StatusKehadiran | null }) {
  if (!status) {
    return <Badge variant="neutral">Belum ditandai</Badge>
  }
  return <Badge variant={STATUS_KEHADIRAN_BADGE[status]}>{STATUS_KEHADIRAN_LABEL[status]}</Badge>
}
