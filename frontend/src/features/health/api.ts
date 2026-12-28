import { apiClient } from '@/lib/api-client'

export type HealthResponse = {
  status: string
}

export function getHealth(): Promise<HealthResponse> {
  return apiClient.get<HealthResponse>('/healthz')
}
