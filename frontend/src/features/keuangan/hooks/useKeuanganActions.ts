import { useMutation, useQueryClient } from '@tanstack/react-query'

import { triggerBlobDownload } from '@/lib/download'

import {
  downloadBuktiPembayaran,
  rejectPembayaran,
  uploadPembayaran,
  verifyPembayaran,
  type UploadBuktiPayload,
} from '../api'

export function useKeuanganActions() {
  const queryClient = useQueryClient()
  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['keuangan'] })
  }

  const upload = useMutation({
    mutationFn: ({ tagihanId, payload }: { tagihanId: string; payload: UploadBuktiPayload }) =>
      uploadPembayaran(tagihanId, payload),
    onSuccess: invalidate,
  })

  const verify = useMutation({
    mutationFn: (id: string) => verifyPembayaran(id),
    onSuccess: invalidate,
  })

  const reject = useMutation({
    mutationFn: ({ id, catatan }: { id: string; catatan: string }) => rejectPembayaran(id, catatan),
    onSuccess: invalidate,
  })

  const downloadBukti = useMutation({
    mutationFn: (pembayaran: { id: string; nama_asli: string }) =>
      downloadBuktiPembayaran(pembayaran.id),
    onSuccess: (blob, pembayaran) => {
      triggerBlobDownload(blob, pembayaran.nama_asli)
    },
  })

  return { upload, verify, reject, downloadBukti }
}
