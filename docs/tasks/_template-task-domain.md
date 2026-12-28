# Task 03[x]-[BE/FE] — Modul domain: [ISI: nama modul]

> **Peran dokumen:** Kerangka task modul. **Setelah disalin, ganti blok ini dengan:**  
> *Peran dokumen: instruksi kerja modul. Bukan bukti lulus.*

**Tujuan:** [ISI: kemampuan yang selesai di modul ini]  
**Audit:** [ISI: tautan audit-03x-be/fe]  
**Prasyarat:** [ISI: BE/FE terkait; contoh: task-02-be (jika pakai auth), atau task-03x-be untuk FE]  
**Path:** [ISI: dari blueprint §7]  
**Acuan:** blueprint §4.2 & §5 · data-model [ISI: entity] · architecture §2 · **Pola wajib:** [BE](../patterns/be/_contoh-modul-domain.md) atau [FE](../patterns/fe/_contoh-fitur.md) (sesuai jenis task; sesuaikan path relatif menjadi `../../patterns/...` setelah disalin ke `be/`/`fe/`) · [ui-style.md](../ui-style.md) (jika ada UI)

---

## 03.1 Data & logika domain

- [ ] 🤖 Model / skema GORM untuk `[ISI: entity]` + AutoMigrate
- [ ] 🤖 Operasi inti: [ISI: list operasi]
- [ ] 🤖 Validasi aturan bisnis dari blueprint (server-side)
- [ ] 🤖 Transaksi / idempotensi jika operasi multi-langkah
- [ ] 🤖 Unit test logika domain (+ integration test jika query/transaksi non-trivial)

## 03.2 Antarmuka

- [ ] 🤖 Endpoint / kontrak data sesuai blueprint
- [ ] 🤖 Antarmuka pengguna: tampilan, aksi utama, dan state wajib sesuai [ui-style.md](../ui-style.md) (jika ada)
- [ ] 👤 Uji alur utama dengan data contoh
- [ ] 🤖 Cek [keamanan-checklist.md](../keamanan-checklist.md) untuk input/akses sensitif

## 03.3 Peran & izin

- [ ] 🤖 Operasi tulis dibatasi sesuai peran di blueprint
- [ ] 🤖 Isolasi tenant diterapkan (jika multi-tenant)

## 03.4 Larangan

- [ ] 🤖 Jangan kerjakan modul lain di task ini
- [ ] 🤖 Jangan percaya perhitungan/validasi penting dari klien
- [ ] 🤖 Jangan hard-delete dokumen yang sudah final

---

**Done ketika:** [ISI: alur utama modul bisa didemokan dan aturan blueprint terpenuhi]
