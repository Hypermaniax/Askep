export const TAMU_PER_PAGE = 10

export function parseTanggalFilter(value: string | null): string {
  if (!value) return ''
  return /^\d{4}-\d{2}-\d{2}$/.test(value) ? value : ''
}
