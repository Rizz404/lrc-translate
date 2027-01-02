# Studi kasus: LRC Translate

## Ringkasan

Aplikasi web yang mengubah judul lagu atau LRC menjadi file `.lrc` berisi lirik asli, terjemahan, dan romaji. Backend Go, frontend React, dua file SQLite, satu container. Dikembangkan sejak Agustus 2026.

## Latar belakang

Lirik tersinkron berbahasa asli mudah didapat, tetapi versi dengan terjemahan pada timestamp yang sama jarang ada. Produk ini juga harus jujur: teks mesin dan hasil pencocokan otomatis tidak boleh terlihat seolah sudah benar.

## Peranku

Solo developer: produk, backend, frontend, CI/CD, dan operasional.

## Tantangan dan solusi

### Mencocokkan terjemahan terbitan ke baris lagu

**Masalah:** penerbit menggabung dan memecah baris, sehingga pencocokan berdasarkan posisi bergeser tanpa terlihat salah.

**Solusi:** strategi pencocokan diperbaiki, jeda instrumental dijaga kosong, semua baris hasil align wajib diperiksa, dan jalur ini diturunkan menjadi jalan terakhir di bawah terjemahan AI.

**Hasil:** kesalahan pencocokan tidak lagi tampil sebagai teks terkonfirmasi. Pencocokannya sendiri tetap tebakan.

**Bukti:** `bc99960`, `cff0959`, `e8f8990`; `backend/internal/align`, ADR-006 dan ADR-008.

### Terjemahan lama di belakang batas waktu proxy

**Masalah:** satu request web terikat batas proxy terpendek, sehingga model cadangan kehabisan waktu dan menutup halaman menghentikan pekerjaan.

**Solusi:** awalnya seluruh request diberi satu anggaran waktu, lalu terjemahan dipindah ke latar belakang dengan polling dan fallback berurutan.

**Hasil:** terjemahan berlanjut walau halaman ditutup. Progres masih hilang saat server restart.

**Bukti:** `19fb043`, `6f4a9df`; `backend/internal/httpapi/translate_run.go`, ADR-017 dan ADR-021.

### Romaji yang bisa dinyanyikan

**Masalah:** っ yang jatuh di batas token Kagome salah diromanisasi, partikel ditulis menurut ejaan, dan akhiran kata kerja terpisah.

**Solusi:** penanganan sokuon lintas token, lalu tabel Hepburn sendiri, aturan pelafalan partikel, dan penggabungan akhiran.

**Hasil:** romaji mengikuti ucapan. Pilihan bacaan masih bisa salah, sehingga romaji AI ditawarkan sebagai alternatif.

**Bukti:** `38d307d`, `7522d35`, `3e73d82`; `backend/internal/romanize` beserta tesnya.

### Membatasi biaya AI di aplikasi tanpa akun

**Masalah:** satu klik bisa menjadi banyak permintaan berbayar lewat retry, fallback, dan reviewer.

**Solusi:** hitungan dipasang di HTTP transport client AI, bukan di endpoint, dengan pengunjung disimpan sebagai hash harian.

**Hasil:** tiap permintaan keluar terhitung, termasuk dari fitur baru. Orang dalam satu jaringan bisa berbagi batas.

**Bukti:** `614bcd0`; `backend/internal/quota`, ADR-028.

## Hasil

Alur cari, terjemahkan, periksa, dan export berjalan dalam satu editor dua bahasa. Status tiap fitur ada di [PRD.md](PRD.md). Tidak ada data pemakaian, karena aplikasi tidak punya analytics.

## Langkah berikutnya

- Tes frontend (RM-22).
- Pemeriksaan di iOS Safari dan screen reader (RM-21).
- Timeout server dan graceful shutdown (RM-17).
