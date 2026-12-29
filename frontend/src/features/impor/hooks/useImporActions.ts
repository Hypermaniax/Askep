import { useMutation, useQueryClient } from '@tanstack/react-query'

import { triggerBlobDownload } from '@/lib/download'

import {
  downloadImporTemplate,
  exportInventarisExcel,
  exportWargaExcel,
  importImporFile,
  type ImporJenis,
  type InventarisExportFilters,
  type WargaExportFilters,
} from '../api'
import { imporKeys } from '../query-keys'
import { buildImporExportFilename, buildImporTemplateFilename } from '../utils'

export type ImporImportVariables = {
  jenis: ImporJenis
  file: File
}

export type ImporExportVariables =
  | {
      jenis: 'warga'
      filters: WargaExportFilters
      scope: string
      filterKey: string
    }
  | {
      jenis: 'inventaris'
      filters: InventarisExportFilters
      scope: string
      filterKey: string
    }

export function useImporActions() {
  const queryClient = useQueryClient()

  const downloadTemplate = useMutation({
    mutationFn: (jenis: ImporJenis) => downloadImporTemplate(jenis),
    onSuccess: (blob, jenis) => {
      triggerBlobDownload(blob, buildImporTemplateFilename(jenis))
    },
  })

  const importFile = useMutation({
    mutationFn: ({ jenis, file }: ImporImportVariables) => importImporFile(jenis, file),
    onSuccess: (_, variables) => {
      for (const key of imporKeys.invalidations(variables.jenis)) {
        void queryClient.invalidateQueries({ queryKey: key })
      }
    },
  })

  const exportFile = useMutation({
    mutationFn: (variables: ImporExportVariables) =>
      variables.jenis === 'warga'
        ? exportWargaExcel(variables.filters)
        : exportInventarisExcel(variables.filters),
    onSuccess: (blob, variables) => {
      triggerBlobDownload(blob, buildImporExportFilename(variables.jenis))
    },
  })

  return { downloadTemplate, importFile, exportFile }
}
