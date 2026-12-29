import { Badge } from '@/components/ui/badge'

import type { WargaStatus } from '../api'
import { WARGA_STATUS_BADGE, WARGA_STATUS_LABEL } from '../constants'

export function WargaStatusBadge({ status }: { status: WargaStatus }) {
  return <Badge variant={WARGA_STATUS_BADGE[status]}>{WARGA_STATUS_LABEL[status]}</Badge>
}
