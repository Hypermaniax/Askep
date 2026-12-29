import { useMutation, useQueryClient } from '@tanstack/react-query'

import {
  approvePendaftaran,
  downloadPendaftaranDokumen,
  rejectPendaftaran,
  type DokumenPendaftaran,
} from '../api'
import { triggerBlobDownload } from '@/lib/download'

import { pendaftaranKeys } from '../query-keys'

export function usePendaftaranActions() {
  const queryClient = useQueryClient()
  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: pendaftaranKeys.all })
  }

  const approve = useMutation({
    mutationFn: (id: string) => approvePendaftaran(id),
    onSuccess: invalidate,
  })

  const reject = useMutation({
    mutationFn: ({ id, alasan }: { id: string; alasan: string }) => rejectPendaftaran(id, alasan),
    onSuccess: invalidate,
  })

  const downloadDokumen = useMutation({
    mutationFn: (dokumen: DokumenPendaftaran) => downloadPendaftaranDokumen(dokumen.id),
    onSuccess: (blob, dokumen) => {
      triggerBlobDownload(blob, dokumen.nama_asli)
    },
  })

  return { approve, reject, downloadDokumen }
}
