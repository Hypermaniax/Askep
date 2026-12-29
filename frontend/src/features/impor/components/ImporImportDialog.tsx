import { FileDown } from 'lucide-react'
import { useState, type ChangeEvent, type FormEvent } from 'react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FormField } from '@/components/ui/form-field'
import { Input } from '@/components/ui/input'
import { formatUkuranBerkas } from '@/lib/format'

import type { ImportResult, ImporJenis } from '../api'
import {
  IMPOR_FILE_ACCEPT,
  IMPOR_JENIS_LABEL,
  IMPOR_JENIS_NOUN,
  MAX_IMPOR_ROWS,
} from '../constants'
import { useImporActions } from '../hooks/useImporActions'
import { getImportFileError } from '../schemas'
import { formatImporCount, parseImporError } from '../utils'
import { ImporImportErrors } from './ImporImportErrors'

type ImporImportDialogProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  jenis: ImporJenis
  scopeName: string
}

export function ImporImportDialog({
  open,
  onOpenChange,
  jenis,
  scopeName,
}: ImporImportDialogProps) {
  const { downloadTemplate, importFile } = useImporActions()
  const [file, setFile] = useState<File | null>(null)
  const [clientError, setClientError] = useState<string | null>(null)
  const [result, setResult] = useState<ImportResult | null>(null)
  const [templateSuccess, setTemplateSuccess] = useState<string | null>(null)

  const parsedServerError = importFile.error
    ? parseImporError(importFile.error, 'Import gagal. Coba lagi.')
    : null
  const templateError = downloadTemplate.error
    ? parseImporError(downloadTemplate.error, 'Template gagal diunduh. Coba lagi.')
    : null
  const fileError = clientError ?? parsedServerError?.fileError ?? null
  const showErrorAlert =
    parsedServerError !== null &&
    (parsedServerError.rows.length > 0 ||
      parsedServerError.generalMessages.length > 0 ||
      !parsedServerError.fileError)

  const handleFileChange = (event: ChangeEvent<HTMLInputElement>) => {
    const nextFile = event.target.files?.[0] ?? null
    setFile(nextFile)
    setClientError(nextFile ? getImportFileError(nextFile) : 'File wajib dipilih.')
    setResult(null)
    importFile.reset()
  }

  const handleTemplateDownload = () => {
    setTemplateSuccess(null)
    downloadTemplate.mutate(jenis, {
      onSuccess: () => {
        setTemplateSuccess(`Template ${IMPOR_JENIS_LABEL[jenis]} berhasil diunduh.`)
      },
    })
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const validationError = getImportFileError(file)
    if (!file || validationError) {
      setClientError(validationError ?? 'File wajib dipilih.')
      return
    }
    setClientError(null)
    importFile.mutate(
      { jenis, file },
      {
        onSuccess: (data) => setResult(data),
      },
    )
  }

  const isImporting = importFile.isPending
  const isDownloadingTemplate = downloadTemplate.isPending
  const submitDisabled = !file || Boolean(fileError) || isImporting

  return (
    <Dialog
      open={open}
      onOpenChange={(nextOpen) => {
        if (!isImporting) onOpenChange(nextOpen)
      }}
    >
      <DialogContent
        className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-2xl"
        showCloseButton={!isImporting}
      >
        <DialogHeader>
          <DialogTitle>Import {IMPOR_JENIS_LABEL[jenis]}</DialogTitle>
          <DialogDescription>
            Tambahkan data {IMPOR_JENIS_NOUN[jenis]} ke {scopeName}. Semua baris diproses sekaligus:
            jika ada satu baris tidak valid, tidak ada data yang disimpan.
          </DialogDescription>
        </DialogHeader>

        {result ? (
          <>
            <div className="flex flex-col gap-3 rounded-base border-2 border-border bg-card p-4">
              <div role="status" className="flex flex-col gap-1">
                <p className="font-semibold text-success">Import berhasil</p>
                <p className="text-sm text-muted-foreground">
                  Data {IMPOR_JENIS_NOUN[jenis]} berhasil diimpor ke {scopeName}.
                </p>
              </div>
              <dl className="grid grid-cols-1 gap-2 text-center sm:grid-cols-3">
                <div className="rounded-base border-2 border-border bg-background p-2">
                  <dt className="text-xs text-muted-foreground">Jumlah baris</dt>
                  <dd className="font-heading text-base font-semibold">
                    {formatImporCount(result.jumlah_baris)}
                  </dd>
                </div>
                <div className="rounded-base border-2 border-border bg-background p-2">
                  <dt className="text-xs text-muted-foreground">Berhasil</dt>
                  <dd className="font-heading text-base font-semibold text-success">
                    {formatImporCount(result.sukses)}
                  </dd>
                </div>
                <div className="rounded-base border-2 border-border bg-background p-2">
                  <dt className="text-xs text-muted-foreground">Gagal</dt>
                  <dd className="font-heading text-base font-semibold">
                    {formatImporCount(result.gagal)}
                  </dd>
                </div>
              </dl>
              <p className="text-xs text-muted-foreground">
                Semua baris diproses dalam satu transaksi; tidak ada data yang disimpan sebagian.
              </p>
            </div>
            <DialogFooter>
              <Button type="button" onClick={() => onOpenChange(false)}>
                Tutup
              </Button>
            </DialogFooter>
          </>
        ) : (
          <form noValidate onSubmit={handleSubmit} className="flex flex-col gap-4">
            <section
              aria-labelledby="impor-template-heading"
              className="flex flex-col gap-2 rounded-base border-2 border-border bg-muted/40 p-3"
            >
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="flex flex-col gap-1">
                  <h3 id="impor-template-heading" className="font-heading text-sm font-semibold">
                    Unduh template
                  </h3>
                  <p className="text-xs text-muted-foreground">
                    Gunakan template resmi agar kolom dan format data sesuai.
                  </p>
                </div>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={handleTemplateDownload}
                  disabled={isDownloadingTemplate || isImporting}
                >
                  <FileDown aria-hidden="true" />
                  {isDownloadingTemplate ? 'Mengunduh template…' : 'Unduh template'}
                </Button>
              </div>
              {templateError ? (
                <Alert variant="destructive">
                  <AlertTitle>Template gagal diunduh</AlertTitle>
                  <AlertDescription>{templateError.summary}</AlertDescription>
                </Alert>
              ) : null}
              {templateSuccess ? (
                <p className="text-xs font-medium text-success" role="status">
                  {templateSuccess}
                </p>
              ) : null}
            </section>

            <FormField
              id="impor-file"
              label="File data"
              error={fileError ?? undefined}
              hint={`Format .xlsx atau .csv, maksimal 5 MB dan ${formatImporCount(MAX_IMPOR_ROWS)} baris data.`}
            >
              <Input
                id="impor-file"
                type="file"
                accept={IMPOR_FILE_ACCEPT}
                onChange={handleFileChange}
                disabled={isImporting}
                aria-invalid={Boolean(fileError)}
                aria-describedby={fileError ? 'impor-file-error' : 'impor-file-hint'}
              />
            </FormField>

            {file && !fileError ? (
              <p className="text-xs text-muted-foreground">
                File dipilih: <span className="font-medium">{file.name}</span> (
                {formatUkuranBerkas(file.size)})
              </p>
            ) : null}

            {showErrorAlert && parsedServerError ? (
              <ImporImportErrors error={parsedServerError} />
            ) : null}

            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
                disabled={isImporting}
              >
                Batal
              </Button>
              <Button type="submit" disabled={submitDisabled}>
                {isImporting ? 'Mengimpor…' : 'Import data'}
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  )
}
