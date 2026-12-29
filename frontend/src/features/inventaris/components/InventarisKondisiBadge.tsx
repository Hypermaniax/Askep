import { Badge } from '@/components/ui/badge'

import type { InventarisKondisi } from '../api'
import { KONDISI_BADGE, KONDISI_LABEL } from '../constants'

export function InventarisKondisiBadge({ kondisi }: { kondisi: InventarisKondisi }) {
  return <Badge variant={KONDISI_BADGE[kondisi]}>{KONDISI_LABEL[kondisi]}</Badge>
}
