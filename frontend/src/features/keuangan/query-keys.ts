import type { PembayaranListParams, TagihanListParams } from './api'

export const keuanganKeys = {
  all: ['keuangan'] as const,
  tagihanScope: (scope: string) => [...keuanganKeys.all, 'tagihan', scope] as const,
  tagihanList: (scope: string, params: TagihanListParams) =>
    [...keuanganKeys.tagihanScope(scope), params] as const,
  pembayaranScope: (scope: string) => [...keuanganKeys.all, 'pembayaran', scope] as const,
  pembayaranList: (scope: string, params: PembayaranListParams) =>
    [...keuanganKeys.pembayaranScope(scope), params] as const,
}
