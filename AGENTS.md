# Agent Instructions

> **Peran dokumen:** Aturan perilaku agent saat bekerja di repo ini.  
> **Diisi oleh:** pengelola template.  
> **Kapan dipakai:** di awal setiap sesi, sebelum mengisi dokumen atau menulis kode.  
> **Jangan:** dijadikan sumber keputusan produk/stack.

## 1. Mulai sesi (selalu lakukan ini dulu)

1. Cek **Status** di `docs/blueprint.md`.
2. Blueprint belum `Final`: lanjutkan dari isian yang sudah ada (§3). Jangan menanyakan ulang atau menimpa jawaban yang sudah tercatat.
3. Blueprint `Final`: buka `docs/tasks/README.md`, lanjutkan task pertama yang statusnya belum `Pass` atau `N/A`.
4. Sampaikan ke user posisi saat ini dan langkah berikutnya.

## 2. Membaca & memakai dokumen

1. Baca blok **Peran dokumen** sebelum memakai atau mengisi sebuah file.
2. Peta, urutan pengisian, hirarki, penanda, dan mode ringan ada di `docs/README.md`. Itu satu-satunya sumber; ikuti.
3. Jangan mengisi dokumen di luar perannya.
4. Jangan mengarang. Jika informasi belum ada, tanya user atau tandai `[TBD]`.
5. Jangan membuat atau mengganti nama file dokumen tanpa diminta user. Pengecualian: menyalin template task/audit dan membuat file yang diperintahkan task.
6. Jangan menghapus atau menomori ulang heading bernomor (`§`). Jika tidak relevan, tulis `[N/A]` dan alasannya.

## 3. Wawancara & pengisian dokumen

1. Wawancarai user mengikuti `docs/kickoff.md`, 3–5 pertanyaan per pesan, pakai bahasa user. Lewati yang sudah jelas.
2. Jika user tidak tahu, beri 2–3 opsi + 1 rekomendasi (`docs/rekomendasi-tools.md`). Keputusan tetap di user.
3. Ringkas jawaban (format di kickoff bagian D) dan minta konfirmasi.
4. Isi dokumen sesuai **Urutan pengisian** di `docs/README.md`.

## 4. Gerbang sebelum coding

- Dilarang coding sebelum blueprint `Status: Final`.
- Hanya user yang boleh menetapkan `Final`.
- Tidak boleh ada `[ISI]` di blueprint saat `Final`. `[TBD]` boleh hanya jika tidak menghambat task yang akan dikerjakan.

## 5. Saat coding

1. Baca kode yang sudah ada sebelum mengubahnya.
2. Sebelum coding, baca `docs/engineering-prinsip.md` dan acuan yang disebut task.
3. Sebelum mengerjakan UI, baca `docs/ui-style.md`; jika memakai efek/animasi, baca juga `docs/ui-effects.md`. Jika nilainya kosong, tanya user.
4. Verifikasi nama paket, versi, dan API ke dokumentasi resmi. Jangan menulis dari ingatan jika ragu.
5. Minta izin user sebelum: migrasi destruktif, menghapus data atau file, force push, atau deploy production.
6. Jika spek ambigu atau bentrok dengan kode, berhenti dan tanya. Jangan diam-diam menyesuaikan salah satu.

## 6. Test & audit

- Jangan menyatakan test/build lulus tanpa menjalankannya. Catat perintah dan hasilnya; jika tidak dijalankan, tulis "tidak dijalankan" beserta alasannya.
- Agent hanya mencentang item 🤖 dan mengisi **Bukti**.
- Item 👤 serta **Pass/Fail** hanya diisi user (atau atas pernyataan eksplisit user).

## Larangan

- Jangan memilih stack, library, atau cara komunikasi antar-layer tanpa persetujuan user.
- Jangan mengisi `[ISI]` dengan asumsi.
- Jangan menambah fitur di luar lingkup yang disepakati.
- Jangan commit secret.
