import { InventarisManagerView } from '@/features/inventaris/components/InventarisManagerView'
import { usePageMeta } from '@/hooks/usePageMeta'

export function InventarisPage() {
  usePageMeta({
    title: 'Inventaris & Fasilitas — Askep',
    description: 'Kelola inventaris per kamar dan fasilitas umum asrama.',
  })

  return <InventarisManagerView />
}
