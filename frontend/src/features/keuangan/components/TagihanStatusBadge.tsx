import { Badge } from '@/components/ui/badge'

import type { TagihanStatus } from '../api'
import { TAGIHAN_STATUS_BADGE, TAGIHAN_STATUS_LABEL } from '../constants'

export function TagihanStatusBadge({ status }: { status: TagihanStatus }) {
  return <Badge variant={TAGIHAN_STATUS_BADGE[status]}>{TAGIHAN_STATUS_LABEL[status]}</Badge>
}
