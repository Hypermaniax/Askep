import { Megaphone, Pencil, Trash2 } from 'lucide-react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader } from '@/components/ui/card'
import { formatPublishedAt } from '@/lib/format'

import type { Pengumuman } from '../api'
import { PengumumanStatusBadge } from './PengumumanStatusBadge'

type PengumumanCardProps = {
  item: Pengumuman
  canWrite: boolean
  showAsrama?: boolean
  isToggling?: boolean
  onEdit: (item: Pengumuman) => void
  onTogglePublish: (item: Pengumuman) => void
  onDelete: (item: Pengumuman) => void
}

export function PengumumanCard({
  item,
  canWrite,
  showAsrama = false,
  isToggling = false,
  onEdit,
  onTogglePublish,
  onDelete,
}: PengumumanCardProps) {
  return (
    <article aria-label={`Pengumuman ${item.judul}`}>
      <Card>
        <CardHeader>
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div className="flex min-w-0 flex-col gap-1.5">
              <h2 className="font-heading text-lg leading-none font-semibold">{item.judul}</h2>
              <CardDescription className="text-xs text-muted-foreground">
                {showAsrama && item.asrama_nama ? `${item.asrama_nama} · ` : ''}
                Oleh {item.pembuat_nama || 'Pengelola'} · dibuat{' '}
                {formatPublishedAt(item.created_at)}
                {item.is_published && item.published_at
                  ? ` · terbit ${formatPublishedAt(item.published_at)}`
                  : ''}
              </CardDescription>
            </div>
            <PengumumanStatusBadge isPublished={item.is_published} />
          </div>
        </CardHeader>
        <CardContent className="flex flex-col gap-4">
          <p className="text-sm break-words whitespace-pre-line">{item.isi}</p>
          {canWrite ? (
            <div className="flex flex-wrap items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="xs"
                onClick={() => onTogglePublish(item)}
                disabled={isToggling}
                aria-label={`${item.is_published ? 'Jadikan draf' : 'Terbitkan'} pengumuman ${item.judul}`}
              >
                <Megaphone aria-hidden="true" />
                {isToggling ? 'Memproses…' : item.is_published ? 'Jadikan draf' : 'Terbitkan'}
              </Button>
              <Button
                type="button"
                variant="outline"
                size="xs"
                onClick={() => onEdit(item)}
                disabled={isToggling}
                aria-label={`Ubah pengumuman ${item.judul}`}
              >
                <Pencil aria-hidden="true" />
                Ubah
              </Button>
              <Button
                type="button"
                variant="destructive"
                size="xs"
                onClick={() => onDelete(item)}
                disabled={isToggling}
                aria-label={`Hapus pengumuman ${item.judul}`}
              >
                <Trash2 aria-hidden="true" />
                Hapus
              </Button>
            </div>
          ) : null}
        </CardContent>
      </Card>
    </article>
  )
}

export function PengumumanActionError({ message }: { message: string | null }) {
  if (!message) return null
  return (
    <Alert variant="destructive">
      <AlertTitle>Aksi pengumuman gagal</AlertTitle>
      <AlertDescription>{message}</AlertDescription>
    </Alert>
  )
}
