export type KamarCapacity = {
  kapasitas: number
  jumlah_penghuni: number
}

export function kamarSisa(kamar: KamarCapacity): number {
  return Math.max(0, kamar.kapasitas - kamar.jumlah_penghuni)
}

export function isKamarPenuh(kamar: KamarCapacity): boolean {
  return kamar.jumlah_penghuni >= kamar.kapasitas
}

export function formatKapasitasKamar(kamar: KamarCapacity): string {
  return `${kamar.jumlah_penghuni} / ${kamar.kapasitas} terisi`
}
