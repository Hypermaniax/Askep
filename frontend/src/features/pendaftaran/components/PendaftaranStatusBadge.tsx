import { Badge } from '@/components/ui/badge'

import type { PendaftaranStatus } from '../api'
import { PENDAFTARAN_STATUS_BADGE, PENDAFTARAN_STATUS_LABEL } from '../constants'

export function PendaftaranStatusBadge({ status }: { status: PendaftaranStatus }) {
  return (
    <Badge variant={PENDAFTARAN_STATUS_BADGE[status]}>{PENDAFTARAN_STATUS_LABEL[status]}</Badge>
  )
}
