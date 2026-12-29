import { useMutation, useQueryClient } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'
import { triggerBlobDownload } from '@/lib/download'

import type { LaporanFilterParams, LaporanFormat, LaporanJenis, LaporanLingkup } from '../api'
import { exportLaporan } from '../api'
import { laporanKeys } from '../query-keys'
import { buildLaporanFilename } from '../utils'

export type LaporanExportVariables = {
  jenis: LaporanJenis
  format: LaporanFormat
  filter: LaporanFilterParams
  lingkup: LaporanLingkup
}

export function useLaporanActions() {
  const queryClient = useQueryClient()
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'all'

  const exportReport = useMutation({
    mutationFn: (variables: LaporanExportVariables) =>
      exportLaporan(variables.jenis, variables.format, variables.filter),
    onSuccess: (blob, variables) => {
      triggerBlobDownload(
        blob,
        buildLaporanFilename(variables.jenis, variables.lingkup, variables.format),
      )
      void queryClient.invalidateQueries({ queryKey: laporanKeys.scope(scope) })
    },
  })

  return { exportReport }
}
