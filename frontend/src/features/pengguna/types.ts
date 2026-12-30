export type PenggunaCredential = {
  kind: 'create' | 'reset'
  nama: string
  email?: string
  password: string
  revokedSessions?: number
}
