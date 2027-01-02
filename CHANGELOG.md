# Changelog

Dikelompokkan per tanggal atau bulan karena belum ada release bernomor.

## 2026-12-29

### Ditambahkan

- Jalur flash release untuk mengirim perubahan langsung ke production.

## 2026-12-25

### Diubah

- Daftar dan penghapusan lagu hanya bisa dilakukan pemilik server.
- Menghapus semua terjemahan sekarang meminta konfirmasi.
- Perubahan banyak baris tersimpan seluruhnya atau tidak sama sekali.

### Diperbaiki

- Urutan export mengikuti timestamp yang diedit; timestamp yang tidak terbaca ditolak.
- Jeda instrumental tetap kosong saat mencocokkan terjemahan impor.
- Lirik Mandarin tidak lagi dideteksi sebagai bahasa Jepang.
- Pencarian yang gagal dan revert ke baris kosong menampilkan status yang benar.
- Health check gagal bila database utama tidak bisa dibaca.

### Keamanan

- Pengambilan halaman lirik dibatasi ke halaman web publik, dengan batas ukuran dan waktu.

## 2026-12-24

### Ditambahkan

- Timestamp terlihat di baris tertutup.
- Judul dan artis dikirim ke AI sebagai konteks.
- Romanisasi dengan AI sebagai pilihan.
- AI reviewer yang menandai baris meragukan, dengan hasil yang tersimpan di riwayat.
- Contoh dari koreksi yang disetujui pemilik untuk terjemahan baru.
- Revisi terjemahan dengan kalimat biasa, diterima atau ditolak per baris.
- Halaman publik `/stats` berisi total pemakaian AI.
- Batas permintaan AI per pengunjung dan per server setiap hari.
- Command developer untuk membandingkan kualitas terjemahan.

### Diubah

- Bar bawah editor di ponsel tinggal satu baris.

### Diperbaiki

- Ejaan dan spasi romaji mengikuti cara lagu dinyanyikan.
- Model yang menolak `temperature` diingat sehingga tidak diberi lagi.

## 2026-12-23

### Ditambahkan

- Buat lagu dari LRC yang ditempel atau diunggah, dan daftar lagu terakhir.
- Beberapa provider AI berurutan, masing-masing dengan model cadangan.
- Terjemahan berjalan di latar belakang, retry baris gagal, instruksi gaya, dan riwayat terjemahan.

### Diubah

- Tampilan dirombak menjadi gaya booklet lirik.
- Terjemahan hanya memakai AI.

### Dihapus

- LibreTranslate.

## 2026-12-11

### Diubah

- Alur review diperbaiki: lompat antar baris yang perlu diperiksa dan konfirmasi tanpa mengedit, serta perbaikan di ponsel dan aksesibilitas.

## 2026-12-01 sampai 2026-12-09

### Ditambahkan

- Deployment staging dan promosi production otomatis, dengan rollback.

### Keamanan

- Rilis image ditandatangani dan resource container production dibatasi.

## 2026-11

### Ditambahkan

- Antarmuka bahasa Indonesia dan Inggris dengan pemilih bahasa.
- Metrik Prometheus pada listener terpisah.
- Pipeline CI dan definisi stack production.

### Diubah

- Palet warna baru.

## 2026-09

### Ditambahkan

- Provider LLM lokal, progres dan waktu berjalan saat menerjemahkan.

### Diubah

- Satu lagu diterjemahkan dalam satu permintaan agar konsisten.
- Hasil terjemahan otomatis ditandai perlu diperiksa.

## 2026-08

### Ditambahkan

- Pencarian LRCLIB, editor per baris, romanisasi Jepang, dan terjemahan mesin.
- Impor terjemahan dari halaman lirik, termasuk utatime.com beserta romajinya.
- Reset track, toggle Original/Romaji, dan opsi export.
- Deployment dengan Docker dan Gemini sebagai provider terjemahan.
