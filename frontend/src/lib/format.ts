const dateFormatter = new Intl.DateTimeFormat('id-ID', {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
  timeZone: 'UTC',
})

const jakartaDateFormatter = new Intl.DateTimeFormat('id-ID', {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
  timeZone: 'Asia/Jakarta',
})

export function formatTanggal(value: string | null | undefined): string {
  if (!value) {
    return ''
  }
  const match = /^(\d{4})-(\d{2})-(\d{2})/.exec(value.trim())
  if (!match) {
    const parsed = new Date(value)
    return Number.isNaN(parsed.getTime()) ? '' : jakartaDateFormatter.format(parsed)
  }
  const date = new Date(Date.UTC(Number(match[1]), Number(match[2]) - 1, Number(match[3]), 12))
  return dateFormatter.format(date)
}

const jakartaDateTimeFormatter = new Intl.DateTimeFormat('id-ID', {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
  timeZone: 'Asia/Jakarta',
})

export function formatTanggalWaktu(value: string | null | undefined): string {
  if (!value) {
    return ''
  }
  const parsed = new Date(value)
  return Number.isNaN(parsed.getTime()) ? '' : `${jakartaDateTimeFormatter.format(parsed)} WIB`
}

export function formatPublishedAt(value: string | null | undefined): string {
  if (!value) {
    return ''
  }
  const parsed = new Date(value)
  return Number.isNaN(parsed.getTime()) ? '' : jakartaDateFormatter.format(parsed)
}

export function formatWaktu(mulai: string, selesai?: string | null): string {
  const start = mulai.trim()
  const end = selesai?.trim()
  if (!start) {
    return ''
  }
  return end ? `${start}–${end} WIB` : `${start} WIB`
}

const rupiahFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
})

export function formatRupiah(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) {
    return ''
  }
  return rupiahFormatter.format(value).replace(/\s/g, '')
}

const byteFormatter = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 1 })

export function formatUkuranBerkas(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return ''
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${byteFormatter.format(bytes / 1024)} KB`
  return `${byteFormatter.format(bytes / (1024 * 1024))} MB`
}
