# Audit 04 — Deploy

> **Peran dokumen:** Checklist verifikasi lulus/gagal setelah [task-04](../tasks/task-04-deploy.md).  
> **Diisi oleh:** 👤 user (cek) + 🤖 agent (bukti).  
> **Kapan dipakai:** setelah task-04 dikerjakan.  
> **Jangan:** dijadikan instruksi kerja — instruksi ada di task-04.

## 👤 Anda

- [ ] Staging: alur bisnis kritis lulus smoke test; halaman publik `/`, `/berita`, `/kegiatan` dapat diakses tanpa login dan hanya menampilkan konten terbit
- [ ] Secret tidak ada di repo
- [ ] Backup / restore plan ada
- [ ] QA manual fitur MVP lulus
- [ ] Rollback sudah diuji di staging
- [ ] Production hanya setelah staging lulus

## 🤖 Agent

- [ ] Transport aman + akses resource dibatasi
- [ ] Command `migrate` (GORM AutoMigrate) tersimpan di versi kontrol; tidak ada perubahan skema manual di production
- [ ] [keamanan-checklist.md](../keamanan-checklist.md) dijalankan & temuan kritis ditutup
- [ ] Semua test & build lulus (bukti tercatat)

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
