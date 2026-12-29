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
