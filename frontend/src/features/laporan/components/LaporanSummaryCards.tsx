import { Card, CardHeader } from '@/components/ui/card'

import type { LaporanSummaryItem } from '../types'

export function LaporanSummaryCards({ items }: { items: LaporanSummaryItem[] }) {
  if (items.length === 0) return null
  return (
    <section aria-labelledby="laporan-ringkasan-heading" className="flex flex-col gap-3">
      <h2 id="laporan-ringkasan-heading" className="text-sm font-semibold">
        Ringkasan
      </h2>
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {items.map((item) => (
          <Card key={item.key} size="sm">
            <CardHeader className="gap-1">
              <h3 className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
                {item.label}
              </h3>
              <p className="font-display text-2xl leading-tight break-words">{item.value}</p>
              {item.hint ? <p className="text-xs text-muted-foreground">{item.hint}</p> : null}
            </CardHeader>
          </Card>
        ))}
      </div>
    </section>
  )
}
