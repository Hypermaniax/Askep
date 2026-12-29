import { useState } from 'react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'

import type { AbsensiWargaItem, StatusKehadiran } from '../api'
import { STATUS_KEHADIRAN_OPTIONS } from '../constants'
import { useKegiatanActions } from '../hooks/useKegiatanActions'
import { describeKegiatanError } from '../utils'
import { KehadiranStatusBadge } from './KehadiranStatusBadge'

type DaftarHadirProps = {
  kegiatanId: string
  warga: AbsensiWargaItem[]
  canWrite: boolean
}

export function DaftarHadir({ kegiatanId, warga, canWrite }: DaftarHadirProps) {
  const { upsert } = useKegiatanActions()
  const [savedMessage, setSavedMessage] = useState<string | null>(null)

  const handleUpdate = async (item: AbsensiWargaItem, status: StatusKehadiran) => {
    setSavedMessage(null)
    try {
      await upsert.mutateAsync({ kegiatanId, userId: item.user_id, status })
      setSavedMessage(
        `Kehadiran ${item.nama} diperbarui menjadi ${STATUS_KEHADIRAN_OPTIONS.find((option) => option.value === status)?.label ?? status}.`,
      )
    } catch {
      return
    }
  }

  return (
    <section aria-labelledby="daftar-hadir-heading" className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="daftar-hadir-heading" className="text-base font-semibold">
          Daftar hadir warga aktif
        </h2>
        {!canWrite ? (
          <span className="text-xs text-muted-foreground">
            Mode baca — aksi tandai kehadiran disembunyikan.
          </span>
        ) : null}
      </div>

      {savedMessage ? (
        <p role="status" className="text-sm font-medium text-success">
          {savedMessage}
        </p>
      ) : null}
      {upsert.error ? (
        <Alert variant="destructive">
          <AlertTitle>Gagal menyimpan kehadiran</AlertTitle>
          <AlertDescription>
            {describeKegiatanError(upsert.error, 'Kehadiran gagal disimpan. Coba lagi.')}
          </AlertDescription>
        </Alert>
      ) : null}

      {warga.length === 0 ? (
        <p className="rounded-base border-2 border-dashed border-border p-4 text-sm text-muted-foreground">
          Belum ada warga aktif di asrama ini.
        </p>
      ) : (
        <ul className="flex flex-col gap-3">
          {warga.map((item) => {
            const isPendingRow = upsert.isPending && upsert.variables?.userId === item.user_id
            return (
              <li
                key={item.user_id}
                aria-busy={isPendingRow || undefined}
                className="flex flex-col gap-3 rounded-base border-2 border-border bg-card p-3 lg:flex-row lg:items-center lg:justify-between"
              >
                <div className="flex min-w-0 flex-col gap-1">
                  <span className="font-semibold">{item.nama}</span>
                  <span className="truncate text-xs text-muted-foreground">{item.email}</span>
                  <span className="text-xs text-muted-foreground">
                    {item.kamar_kode ? `Kamar ${item.kamar_kode}` : 'Belum ditempatkan di kamar'}
                  </span>
                </div>
                <div className="flex flex-col gap-2 lg:items-end">
                  <KehadiranStatusBadge status={item.status} />
                  {canWrite ? (
                    <div
                      role="group"
                      aria-label={`Status kehadiran ${item.nama}`}
                      className="flex flex-wrap gap-2"
                    >
                      {STATUS_KEHADIRAN_OPTIONS.map((option) => {
                        const active = item.status === option.value
                        return (
                          <Button
                            key={option.value}
                            type="button"
                            size="xs"
                            variant={active ? 'default' : 'outline'}
                            aria-pressed={active}
                            aria-label={`Tandai ${item.nama} sebagai ${option.label}`}
                            disabled={upsert.isPending}
                            onClick={() => void handleUpdate(item, option.value)}
                          >
                            {option.label}
                          </Button>
                        )
                      })}
                    </div>
                  ) : null}
                </div>
              </li>
            )
          })}
        </ul>
      )}
    </section>
  )
}
