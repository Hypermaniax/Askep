import { Download, Upload } from 'lucide-react'
import { useState } from 'react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { usePermissions } from '@/hooks/usePermissions'
import { useAuth } from '@/lib/auth-context'

import type { InventarisExportFilters, WargaExportFilters } from '../api'
import { IMPOR_JENIS_NOUN } from '../constants'
import { useImporActions, type ImporExportVariables } from '../hooks/useImporActions'
import { buildImporExportFilename, buildImporExportFilterKey, parseImporError } from '../utils'
import { ImporImportDialog } from './ImporImportDialog'

type ImporExportActionsProps =
  | {
      jenis: 'warga'
      menuKode: 'data_warga'
      filters: WargaExportFilters
    }
  | {
      jenis: 'inventaris'
      menuKode: 'inventaris'
      filters: InventarisExportFilters
    }

export function ImporExportActions(props: ImporExportActionsProps) {
  const { activeAsrama, activeAsramaId, allAsrama } = useAuth()
  const { canImport, canExport } = usePermissions()
  const { exportFile } = useImporActions()
  const [importOpenKey, setImportOpenKey] = useState<string | null>(null)

  const scope = activeAsramaId ?? 'all'
  const { jenis, menuKode, filters } = props
  const actionKey = `${scope}:${jenis}`
  const importOpen = importOpenKey === actionKey

  const showImport = canImport(menuKode) && !allAsrama && Boolean(activeAsramaId)
  const showExport = canExport(menuKode) && !allAsrama && Boolean(activeAsramaId)

  if (!showImport && !showExport) return null

  const scopeName = activeAsrama?.nama ?? 'asrama aktif'
  const filterKey = buildImporExportFilterKey(filters)
  const exportVariables = exportFile.variables
  const exportMatches =
    exportVariables !== undefined &&
    exportVariables.jenis === jenis &&
    exportVariables.scope === scope &&
    exportVariables.filterKey === filterKey
  const exportError =
    exportFile.error && exportMatches
      ? parseImporError(exportFile.error, 'Data gagal diekspor. Coba lagi.').summary
      : null
  const exportSuccess =
    exportFile.isSuccess && exportMatches && exportVariables
      ? `Berkas ${buildImporExportFilename(exportVariables.jenis)} berhasil diunduh.`
      : null

  const handleExport = () => {
    if (!showExport || exportFile.isPending) return
    let variables: ImporExportVariables
    if (props.jenis === 'warga') {
      variables = { jenis: 'warga', filters: props.filters, scope, filterKey }
    } else {
      variables = { jenis: 'inventaris', filters: props.filters, scope, filterKey }
    }
    exportFile.mutate(variables)
  }

  return (
    <div className="flex flex-col gap-3">
      <div
        className="flex flex-wrap items-center gap-2"
        role="group"
        aria-label={`Aksi import dan export ${IMPOR_JENIS_NOUN[jenis]}`}
      >
        {showImport ? (
          <Button type="button" variant="outline" onClick={() => setImportOpenKey(actionKey)}>
            <Upload aria-hidden="true" />
            Import Excel
          </Button>
        ) : null}
        {showExport ? (
          <Button
            type="button"
            variant="outline"
            onClick={handleExport}
            disabled={exportFile.isPending}
          >
            <Download aria-hidden="true" />
            {exportFile.isPending ? 'Mengunduh Excel…' : 'Export Excel'}
          </Button>
        ) : null}
      </div>

      {exportError ? (
        <Alert variant="destructive">
          <AlertTitle>Export gagal</AlertTitle>
          <AlertDescription>{exportError}</AlertDescription>
        </Alert>
      ) : null}
      {exportSuccess ? (
        <p className="text-sm font-medium text-success" role="status">
          {exportSuccess}
        </p>
      ) : null}

      {importOpen && showImport ? (
        <ImporImportDialog
          open
          onOpenChange={(open) => setImportOpenKey(open ? actionKey : null)}
          jenis={jenis}
          scopeName={scopeName}
        />
      ) : null}
    </div>
  )
}
