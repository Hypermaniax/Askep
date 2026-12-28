import { Badge } from '@/components/ui/badge'

import { useHealth } from '../hooks/useHealth'

export function HealthStatus() {
  const { data, isLoading, isError } = useHealth()

  if (isLoading) {
    return (
      <Badge variant="secondary" role="status">
        Memeriksa API...
      </Badge>
    )
  }

  if (isError || data?.status !== 'ok') {
    return (
      <Badge variant="destructive" role="status">
        API tidak terhubung
      </Badge>
    )
  }

  return (
    <Badge variant="success" role="status">
      API terhubung
    </Badge>
  )
}
