import { ImporExportActions } from '@/features/impor/components/ImporExportActions'
import { InventarisManagerView } from '@/features/inventaris/components/InventarisManagerView'
import { usePageMeta } from '@/hooks/usePageMeta'

export function InventarisPage() {
  usePageMeta({
    title: 'Inventaris & Fasilitas — Askep',
    description: 'Kelola inventaris per kamar dan fasilitas umum asrama.',
  })

  return (
    <InventarisManagerView
      renderDataActions={({ lokasi, kategori, kondisi, q }) => (
        <ImporExportActions
          jenis="inventaris"
          menuKode="inventaris"
          filters={{ lokasi, kategori, kondisi, q }}
        />
      )}
    />
  )
}
