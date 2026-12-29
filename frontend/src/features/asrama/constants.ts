export const JENIS_ASRAMA_OPTIONS = [
  { value: 'putra', label: 'Putra' },
  { value: 'putri', label: 'Putri' },
] as const

export const PERIODE_TAGIHAN_OPTIONS = [
  { value: 'bulanan', label: 'Bulanan' },
  { value: 'triwulanan', label: 'Triwulanan' },
  { value: 'semesteran', label: 'Semesteran' },
  { value: 'tahunan', label: 'Tahunan' },
] as const

export function labelJenisAsrama(value: string): string {
  return JENIS_ASRAMA_OPTIONS.find((item) => item.value === value)?.label ?? value
}

export function labelPeriodeTagihan(value: string): string {
  return PERIODE_TAGIHAN_OPTIONS.find((item) => item.value === value)?.label ?? value
}
