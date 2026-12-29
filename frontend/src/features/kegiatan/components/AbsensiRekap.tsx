import type { RekapKehadiran } from '../api'
import { STATUS_KEHADIRAN_LABEL } from '../constants'

export function AbsensiRekap({ rekap }: { rekap: RekapKehadiran }) {
  const items = [
    { label: 'Total warga', value: rekap.total_warga },
    { label: STATUS_KEHADIRAN_LABEL.hadir, value: rekap.hadir },
    { label: STATUS_KEHADIRAN_LABEL.izin, value: rekap.izin },
    { label: STATUS_KEHADIRAN_LABEL.sakit, value: rekap.sakit },
    { label: STATUS_KEHADIRAN_LABEL.alpa, value: rekap.alpa },
    { label: 'Belum ditandai', value: rekap.jumlah_belum_ditandai },
  ]

  return (
    <section aria-labelledby="rekap-kehadiran-heading" className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="rekap-kehadiran-heading" className="text-base font-semibold">
          Rekap kehadiran
        </h2>
        <span className="text-xs text-muted-foreground">Dihitung server dari data absensi</span>
      </div>
      <dl className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
        {items.map((item) => (
          <div
            key={item.label}
            className="flex flex-col gap-2 rounded-base border-2 border-border bg-card p-3"
          >
            <dt className="text-xs text-muted-foreground">{item.label}</dt>
            <dd className="text-xl font-bold tabular-nums">{item.value}</dd>
          </div>
        ))}
      </dl>
      {rekap.belum_ditandai.length > 0 ? (
        <p className="text-xs text-muted-foreground">
          Belum ditandai:{' '}
          <span className="font-medium text-foreground">
            {rekap.belum_ditandai.map((item) => item.nama).join(', ')}
          </span>
        </p>
      ) : null}
    </section>
  )
}
