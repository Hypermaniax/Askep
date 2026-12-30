import { AuditManagerView } from '@/features/audit/components/AuditManagerView'
import { usePageMeta } from '@/hooks/usePageMeta'

export function AuditPage() {
  usePageMeta({
    title: 'Audit — Askep',
    description: 'Lihat riwayat audit aksi sensitif asrama secara baca saja.',
  })

  return <AuditManagerView />
}
