import { Badge } from '@/components/ui/badge'

import type { PembayaranStatus } from '../api'
import { PEMBAYARAN_STATUS_BADGE, PEMBAYARAN_STATUS_LABEL } from '../constants'

export function PembayaranStatusBadge({ status }: { status: PembayaranStatus }) {
  return <Badge variant={PEMBAYARAN_STATUS_BADGE[status]}>{PEMBAYARAN_STATUS_LABEL[status]}</Badge>
}
