import type { ReactNode } from 'react'

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { formatTanggalWaktu } from '@/lib/format'

import type { AuditLog } from '../api'
import { formatAuditDetailJson, getAuditActorLabel, getAuditAsramaLabel } from '../utils'

type AuditDetailDialogProps = {
  log: AuditLog
  open: boolean
  onOpenChange: (open: boolean) => void
}

function DetailRow({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1">
      <dt className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
        {label}
      </dt>
      <dd className="text-sm break-words">{children}</dd>
    </div>
  )
}

export function AuditDetailDialog({ log, open, onOpenChange }: AuditDetailDialogProps) {
  const detailJson = formatAuditDetailJson(log.detail)

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>Detail audit</DialogTitle>
          <DialogDescription>
            Catatan audit bersifat baca saja. Ringkasan ini hanya menampilkan data yang sudah
            disanitasi oleh server.
          </DialogDescription>
        </DialogHeader>

        <div className="flex max-h-[60vh] flex-col gap-4 overflow-y-auto pr-1">
          <dl className="grid gap-3 sm:grid-cols-2">
            <DetailRow label="Waktu">{formatTanggalWaktu(log.created_at) || '—'}</DetailRow>
            <DetailRow label="Aksi">
              <span className="font-mono text-xs">{log.aksi}</span>
            </DetailRow>
            <DetailRow label="Aktor">
              <span>{getAuditActorLabel(log)}</span>
              {log.user_id ? (
                <span className="mt-1 block text-xs break-all text-muted-foreground">
                  {log.user_id}
                </span>
              ) : null}
            </DetailRow>
            <DetailRow label="Asrama">
              <span>{getAuditAsramaLabel(log)}</span>
              {log.asrama_id ? (
                <span className="mt-1 block text-xs break-all text-muted-foreground">
                  {log.asrama_id}
                </span>
              ) : (
                <span className="mt-1 block text-xs text-muted-foreground">
                  Aksi global tanpa asrama
                </span>
              )}
            </DetailRow>
            <DetailRow label="Entitas">
              <span>{log.entitas}</span>
              {log.entitas_id ? (
                <span className="mt-1 block text-xs break-all text-muted-foreground">
                  {log.entitas_id}
                </span>
              ) : null}
            </DetailRow>
            <DetailRow label="ID log">
              <span className="font-mono text-xs break-all">{log.id}</span>
            </DetailRow>
          </dl>

          <div className="flex flex-col gap-2">
            <h3 className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
              Detail teknis
            </h3>
            {detailJson ? (
              <pre className="max-h-64 overflow-auto rounded-base border-2 border-border bg-muted p-3 text-xs break-all whitespace-pre-wrap">
                {detailJson}
              </pre>
            ) : (
              <p className="text-sm text-muted-foreground">Tidak ada detail tambahan.</p>
            )}
          </div>
        </div>

        <DialogFooter showCloseButton />
      </DialogContent>
    </Dialog>
  )
}
