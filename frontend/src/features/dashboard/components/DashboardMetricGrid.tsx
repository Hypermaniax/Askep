import {
  BedDouble,
  CalendarDays,
  ClipboardList,
  ReceiptText,
  Users,
  Wallet,
  Wrench,
} from 'lucide-react'
import type { ComponentType } from 'react'

import { Card, CardContent, CardDescription, CardHeader } from '@/components/ui/card'
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'

import type { DashboardRingkasan } from '../api'
import { buildDashboardMetrics } from '../utils'

const metricIcons: Record<string, ComponentType<{ className?: string }>> = {
  pendaftaran_pending: ClipboardList,
  penghuni_aktif: Users,
  kamar: BedDouble,
  tagihan_belum_lunas: ReceiptText,
  pembayaran_pending: Wallet,
  inventaris_rusak: Wrench,
  kegiatan_terdekat: CalendarDays,
}

export function DashboardMetricGrid({
  ringkasan,
  compact = false,
}: {
  ringkasan: DashboardRingkasan | null | undefined
  compact?: boolean
}) {
  const metrics = buildDashboardMetrics(ringkasan)
  if (metrics.length === 0) {
    return (
      <Empty>
        <EmptyHeader>
          <EmptyTitle>Belum ada ringkasan</EmptyTitle>
          <EmptyDescription>
            Belum ada widget yang dapat ditampilkan untuk izin Anda pada asrama ini.
          </EmptyDescription>
        </EmptyHeader>
      </Empty>
    )
  }

  return (
    <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
      {metrics.map((metric) => {
        const Icon = metricIcons[metric.key]
        return (
          <Card key={metric.key} size={compact ? 'sm' : 'default'}>
            <CardHeader>
              <div className="flex items-center gap-2">
                {Icon ? (
                  <span className="flex size-8 shrink-0 items-center justify-center rounded-base border-2 border-border bg-secondary">
                    <Icon className="size-4" aria-hidden="true" />
                  </span>
                ) : null}
                <p className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
                  {metric.label}
                </p>
              </div>
            </CardHeader>
            <CardContent className="flex flex-col gap-1">
              <p className="font-display text-2xl leading-none">{metric.value}</p>
              {metric.detail ? (
                <CardDescription className="text-xs text-muted-foreground">
                  {metric.detail}
                </CardDescription>
              ) : null}
            </CardContent>
          </Card>
        )
      })}
    </div>
  )
}
