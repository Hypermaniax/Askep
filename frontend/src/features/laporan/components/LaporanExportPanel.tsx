import { Download } from 'lucide-react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader } from '@/components/ui/card'

import type { LaporanFormat } from '../api'
import { LAPORAN_FORMAT_OPTIONS } from '../constants'

type LaporanExportPanelProps = {
  canExport: boolean
  scopeLabel: string
  disabled: boolean
  disabledReason?: string
  exportingFormat: LaporanFormat | null
  exportError: string | null
  exportSuccess: string | null
  onExport: (format: LaporanFormat) => void
}

export function LaporanExportPanel({
  canExport,
  scopeLabel,
  disabled,
  disabledReason,
  exportingFormat,
  exportError,
  exportSuccess,
  onExport,
}: LaporanExportPanelProps) {
  if (!canExport) {
    return (
      <Alert>
        <AlertTitle>Mode baca laporan</AlertTitle>
        <AlertDescription>
          Anda dapat melihat laporan di asrama aktif, tetapi belum memiliki izin{' '}
          <strong>can_export</strong> untuk mengunduh berkas. Hubungi pengelola asrama untuk
          mendapatkan izin tersebut.
        </AlertDescription>
      </Alert>
    )
  }

  return (
    <Card size="sm">
      <CardHeader className="gap-1">
        <h2 id="laporan-export-heading" className="font-heading leading-none font-semibold">
          Unduh laporan
        </h2>
        <p className="text-sm text-muted-foreground">
          Unduhan dibuat server sesuai filter aktif dan lingkup <strong>{scopeLabel}</strong>.
        </p>
      </CardHeader>
      <CardContent className="flex flex-col gap-3">
        <div className="flex flex-wrap gap-2" role="group" aria-labelledby="laporan-export-heading">
          {LAPORAN_FORMAT_OPTIONS.map((option) => {
            const isExporting = exportingFormat === option.value
            return (
              <Button
                key={option.value}
                type="button"
                variant={option.value === 'xlsx' ? 'default' : 'outline'}
                disabled={disabled || exportingFormat !== null}
                title={option.description}
                onClick={() => onExport(option.value)}
              >
                <Download aria-hidden="true" />
                {isExporting ? `Mengunduh ${option.label}…` : `Unduh ${option.label}`}
              </Button>
            )
          })}
        </div>
        {disabled && disabledReason ? (
          <p className="text-xs text-muted-foreground">{disabledReason}</p>
        ) : (
          <p className="text-xs text-muted-foreground">
            Setiap unduhan tercatat di Audit tanpa menyertakan isi data laporan.
          </p>
        )}
        {exportError ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal mengunduh laporan</AlertTitle>
            <AlertDescription>{exportError}</AlertDescription>
          </Alert>
        ) : null}
        {exportSuccess ? (
          <p className="text-sm font-medium text-success" role="status">
            {exportSuccess}
          </p>
        ) : null}
      </CardContent>
    </Card>
  )
}
