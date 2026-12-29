import { WargaManagerView } from '@/features/warga/components/WargaManagerView'
import { useKamarList } from '@/features/kamar/hooks/useKamarList'
import { usePageMeta } from '@/hooks/usePageMeta'

export function DataWargaPage() {
  usePageMeta({
    title: 'Data Warga — Askep',
    description: 'Kelola data warga, kamar, penempatan, pindah kamar, dan check-out.',
  })

  const {
    items: kamars,
    isLoading: kamarsLoading,
    error: kamarsError,
    refetch: refetchKamars,
  } = useKamarList({ page: 1, perPage: 100 })

  return (
    <WargaManagerView
      kamars={kamars}
      kamarsLoading={kamarsLoading}
      kamarsError={kamarsError}
      onRetryKamars={() => void refetchKamars()}
    />
  )
}
