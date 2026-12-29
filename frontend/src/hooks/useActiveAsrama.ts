import { useAuth } from '@/lib/auth-context'

export function useActiveAsrama() {
  const { asramas, activeAsrama, activeAsramaId, allAsrama, selectAsrama, asramasLoading } =
    useAuth()

  return {
    asramas,
    activeAsrama,
    activeAsramaId,
    allAsrama,
    selectAsrama,
    isLoading: asramasLoading,
  }
}
