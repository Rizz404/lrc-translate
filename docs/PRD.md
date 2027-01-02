# Product Requirements Document

Apa yang harus dilakukan LRC Translate dan sejauh mana sudah ada. Pengguna, posisi produk, dan prinsipnya ada di [PRODUCT.md](../PRODUCT.md), cara kerja kodenya di [ARCHITECTURE.md](ARCHITECTURE.md).

## Daftar isi

- [Status fitur](#status-fitur)
- [Masalah](#masalah)
- [Target pengguna](#target-pengguna)
- [Tujuan](#tujuan)
- [Kebutuhan non-fungsional](#kebutuhan-non-fungsional)
- [Di luar cakupan](#di-luar-cakupan)
- [Kriteria keberhasilan](#kriteria-keberhasilan)
- [Pemeriksaan terbuka](#pemeriksaan-terbuka)
- [Keputusan yang masih terbuka](#keputusan-yang-masih-terbuka)
- [Detail fitur](#detail-fitur)

## Status fitur

"Selesai" berarti sudah ada di `main` pada tanggal commit yang membuatnya berperilaku seperti tertulis. ID bersifat permanen.

| ID | Fitur | Prioritas | Status | Selesai | Catatan |
|---|---|---|---|---|---|
| F1 | Cari di LRCLIB berdasarkan judul; kandidat menampilkan artis, album, durasi, dan menandai yang tanpa lirik tersinkron | P0 | Selesai | 2026-08-21 | - |
| F2 | Impor versi tersinkron menjadi track dengan URL sendiri | P0 | Selesai | 2026-08-21 | - |
| F3 | Kembali dari editor memulihkan pencarian dan posisi scroll | P2 | Selesai | 2026-08-25 | - |
| F4 | Buka lagi track terakhir tanpa tahu URL-nya | P1 | Selesai | 2026-12-23 | Hanya di browser yang sama |
| F5 | Buat track dari LRC yang ditempel atau diunggah | P0 | Selesai | 2026-12-23 | 200 KB, 500 baris |
| F6 | Langsung terjemahkan LRC yang ditempel, bahasa dipilih di awal | P1 | Selesai | 2026-12-23 | - |
| E1 | Edit lirik, romaji, terjemahan, dan timestamp per baris, tersimpan otomatis | P0 | Selesai | 2026-12-25 | Timestamp yang tidak terbaca ditolak |
| E2 | Revert terjemahan manual ke saran otomatis terakhir | P1 | Selesai | 2026-12-25 | Tanpa saran, baris menjadi kosong |
| E3 | Reset semua progres terjemahan dan romaji setelah konfirmasi | P2 | Selesai | 2026-08-24 | Lirik dan timestamp tetap |
| E4 | Timestamp terlihat tanpa membuka baris | P2 | Selesai | 2026-12-24 | - |
| E5 | Bar bawah kecil di ponsel | P1 | Selesai | 2026-12-24 | - |
| R1 | Romanisasi lirik Jepang bila diminta; tidak ditawarkan untuk Mandarin | P0 | Selesai | 2026-12-25 | - |
| R2 | Romaji dari scrape atau edit manual tidak ditimpa otomatis | P0 | Selesai | 2026-08-24 | - |
| R3 | Toggle lirik asli dan romaji di editor | P0 | Selesai | 2026-08-24 | - |
| R4 | Romanisasi dengan AI sebagai pilihan | P2 | Selesai | 2026-12-24 | Default tetap otomatis |
| T1 | Terjemahkan satu track ke Indonesia, Inggris, atau Jepang | P0 | Selesai | 2026-12-23 | - |
| T2 | Satu lagu diterjemahkan sekaligus agar konsisten | P1 | Selesai | 2026-09-01 | - |
| T3 | Sumber terjemahan: lirik asli atau terjemahan hasil impor | P2 | Selesai | 2026-08-24 | - |
| T4 | Tolak terjemahan ke bahasa yang sama dan tawarkan penghapusan dengan konfirmasi | P2 | Selesai | 2026-12-25 | - |
| T5 | Progres, waktu berjalan, dan nama model terlihat | P1 | Selesai | 2026-09-01 | - |
| T6 | Terjemahan manual tidak dibuang tanpa diminta | P0 | Selesai | 2026-12-23 | - |
| T7 | Retry hanya baris yang gagal | P1 | Selesai | 2026-12-23 | - |
| T8 | Hanya AI; bila satu provider gagal, coba berikutnya | P0 | Selesai | 2026-12-23 | - |
| T9 | Tiap run mencatat berhasil atau tidak, model, dan alasan gagal | P1 | Selesai | 2026-12-23 | 20 run terakhir per track |
| T10 | Instruksi gaya opsional | P2 | Selesai | 2026-12-23 | Maksimum 300 karakter |
| T11 | Beberapa provider AI, masing-masing dengan model cadangan berurutan | P1 | Selesai | 2026-12-23 | Maksimum 5 provider |
| T12 | Terjemahan berlanjut walau halaman ditutup | P1 | Selesai | 2026-12-23 | Hilang bila server restart |
| T13 | Judul dan artis dikirim sebagai konteks | P2 | Selesai | 2026-12-24 | - |
| T14 | Koreksi yang disetujui pemilik dipakai sebagai contoh | P2 | Selesai | 2026-12-24 | Nonaktif tanpa `EMBED_*` |
| T15 | Revisi dengan kalimat biasa, terima atau tolak per baris | P2 | Selesai | 2026-12-24 | Butuh model dengan tool calling |
| S1 | Cari halaman utatime.com otomatis, atau terima URL dari pengguna | P2 | Selesai | 2026-08-21 | - |
| S2 | Patuhi `robots.txt` | P0 | Selesai | 2026-08-21 | `robots.txt` yang tidak terbaca dianggap mengizinkan |
| S3 | Cocokkan teks ke track, tandai semua untuk diperiksa, jeda tetap kosong | P2 | Selesai | 2026-12-25 | Tebakan posisi |
| S4 | Disajikan sebagai jalan terakhir | P2 | Selesai | 2026-08-26 | - |
| V1 | Tiap baris mencatat asal terjemahan: MT, AI, scrape, atau manual | P0 | Selesai | 2026-09-01 | MT hanya ada di data lama |
| V2 | Baris belum dikonfirmasi ditandai tidak hanya dengan warna | P0 | Selesai | 2026-12-11 | - |
| V3 | Lompat ke baris bertanda berikutnya atau sebelumnya | P1 | Selesai | 2026-12-11 | - |
| V4 | Konfirmasi baris apa adanya tanpa mengubah sumbernya | P1 | Selesai | 2026-12-11 | - |
| V5 | AI kedua menunjuk baris meragukan beserta alasannya | P1 | Selesai | 2026-12-24 | Satu permintaan AI tambahan |
| X1 | Salin atau unduh `.lrc` tanpa ke server | P0 | Selesai | 2026-08-21 | - |
| X2 | Export mengikuti editor: asli atau romaji | P0 | Selesai | 2026-08-24 | - |
| X3 | Terjemahan sebagai baris kedua opsional, dengan atau tanpa kurung | P0 | Selesai | 2026-08-24 | - |
| X4 | Baris ditulis urut timestamp | P0 | Selesai | 2026-12-25 | - |
| M1 | Antarmuka Indonesia dan Inggris | P0 | Selesai | 2026-11-04 | - |
| M2 | Halaman publik `/stats`, hanya total per model | P2 | Selesai | 2026-12-24 | - |
| M3 | Batas permintaan AI per pengunjung dan per server | P0 | Selesai | 2026-12-24 | Hari UTC |
| M4 | Daftar dan hapus track hanya untuk pemilik | P0 | Selesai | 2026-12-25 | Lewat API |
| RM-17 | Timeout server dan graceful shutdown | P2 | Rencana | - | Perlu keputusan soal terjemahan yang sedang berjalan |
| RM-18 | Cache untuk terjemahan satu lagu | P3 | Rencana | - | Kunci harus mencakup teks, bahasa, provider, model, dan prompt |
| RM-19 | Bersihkan track tak terpakai dan teks scrape yang tertinggal | P3 | Rencana | - | Perlu masa simpan |
| RM-20 | Muat awal lebih kecil: pecah bundle per halaman, self-host font | P3 | Rencana | - | Perlu pengukuran di ponsel |
| RM-21 | Periksa editor di iOS Safari dan screen reader; tampilkan penjelasan yang kini hanya tooltip | P2 | Rencana | - | Perlu perangkat |
| RM-22 | Tes frontend, mulai dari format export dan autosave | P2 | Rencana | - | Perlu memilih test runner |
| RM-23 | Hapus `deploy/smoke.env` bila tidak dipakai | P3 | Rencana | - | Tidak dirujuk workflow atau Compose di repository ini; workflow luar perlu dipastikan |
| RM-34 | Hapus `LOCAL_LLM_*`, `GEMINI_*`, `TRANSLATE_PROVIDER`, dan client Gemini | P3 | Rencana | - | Setelah production memakai `AI_n_*` |

ID RM berikutnya: **RM-49**.

## Masalah

Lirik tersinkron mudah ditemukan dalam bahasa aslinya, tetapi jarang disertai terjemahan atau romaji pada timestamp yang sama. Menambahkannya sendiri berarti berpindah antara beberapa situs dan editor teks, dan hasil mesin tidak memberi tahu baris mana yang bisa dipercaya.

## Target pengguna

Siapa pun yang ingin LRC berlapis untuk sebuah lagu, tanpa akun, di desktop atau ponsel.

## Tujuan

Dari judul lagu sampai file `.lrc` yang bisa dipakai dalam satu sesi, dan pengguna hanya perlu memeriksa baris yang belum dikonfirmasi.

Alur utama: cari atau tempel LRC, perbaiki sumber bila salah, romanisasi dan terjemahkan, periksa baris bertanda, lalu salin atau unduh. Langkah di tengah opsional; export tepat setelah impor harus selalu bisa.

## Kebutuhan non-fungsional

| Area | Kebutuhan |
|---|---|
| Integritas data | Proses lama tidak menimpa edit yang dibuat selama ia berjalan. Aksi banyak baris mengubah semua atau tidak sama sekali. |
| Tampilan | Lirik dan aksi berikutnya paling menonjol, mengikuti [DESIGN.md](../DESIGN.md). |
| Mobile | Editor bisa dipakai di lebar 375px. Field minimal 16px dan target sentuh minimal 44px. |
| Aksesibilitas | Tiap kontrol punya accessible name, focus terlihat, perubahan status diumumkan, reduced motion dihormati. |
| Bahasa | Tiap teks antarmuka ada dalam Indonesia dan Inggris. |
| Error | Pesan menjelaskan apa yang terjadi dan langkah berikutnya dalam bahasa pengguna. |
| Kualitas AI | Perubahan model, prompt, atau retrieval dibandingkan pada set lagu tetap dengan `cmd/eval`, dengan terjemahan referensi yang disetujui manusia. |
| Pemantauan AI | Halaman publik menampilkan durasi, kegagalan, fallback, token, dan biaya per model, hanya total. |
| Batas pemakaian | Orang luar tidak bisa menghabiskan kuota. Aksi yang ditolak memberi tahu kapan bisa dicoba lagi; baca, edit, dan export tetap jalan. |
| Keamanan | Input tak tepercaya divalidasi di server. Secret tidak sampai ke browser, log, atau Git. |
| Portabilitas | Satu container dengan data di file SQLite, tanpa layanan berbayar wajib. Terjemahan butuh minimal satu server AI OpenAI-compatible. |

## Di luar cakupan

- Akun, peran, dan kolaborasi.
- Menyimpan atau memutar audio.
- Membuat timestamp untuk lagu tanpa lirik tersinkron.
- Menjelaskan kata dan tata bahasa per baris.
- Menampilkan terjemahan baris demi baris selagi dibuat.
- Pengunjung memilih provider terjemahan.
- Melewati `robots.txt` atau proteksi bot.

## Kriteria keberhasilan

Aplikasi tidak punya analytics, jadi keberhasilan dinilai dari kebutuhan di atas, bukan angka pemakaian.

## Pemeriksaan terbuka

- Editor belum diperiksa di iOS Safari dan dengan screen reader (RM-21).
- Frontend belum punya tes otomatis (RM-22).
- Prosedur restore standalone tidak diuji CI.

## Keputusan yang masih terbuka

1. Level WCAG yang dituju. AA disarankan, belum diputuskan.
2. Berapa lama track tak terpakai disimpan (RM-19).

## Detail fitur

### Cari dan impor (F1–F6)

- **Masalah:** sumber lirik tersinkron tersebar, dan tidak semua lagu ada di LRCLIB.
- **Hasil:** pencarian LRCLIB, impor, LRC tempel atau unggah, dan daftar lagu terakhir.
- **Batasan:** impor lagu yang sama dua kali membuat dua track terpisah.
- **Bukti:** `524b03a`, `19fb043`; `httpapi/tracks_handler.go`, `httpapi/search_handler.go`.

### Edit (E1–E5)

- **Masalah:** sumber lirik dan hasil mesin sering perlu dikoreksi.
- **Hasil:** edit per baris dengan autosave, revert, dan reset.
- **Batasan:** dua edit pada field yang sama tetap last-write-wins.
- **Bukti:** `34720a9`, `f34b47f`, `c628bcc`; `frontend/src/components/LineRow.tsx`, `update_line_test.go`.

### Romanisasi (R1–R4)

- **Masalah:** pengguna yang ingin ikut bernyanyi perlu romaji sesuai ucapan.
- **Hasil:** Kagome dengan tabel Hepburn sendiri, atau AI bila diminta.
- **Batasan:** bacaan bisa salah; romaji hasil scrape bisa memakai konvensi lain.
- **Bukti:** `7522d35`, `3e73d82`; `internal/romanize`.

### Terjemahan (T1–T15)

- **Masalah:** terjemahan per baris kehilangan konteks dan provider bisa gagal.
- **Hasil:** satu lagu per permintaan, fallback antar model, proses latar belakang, contoh koreksi, dan revisi dengan persetujuan.
- **Batasan:** empat terjemahan bersamaan per server; hasil run disimpan di memori paling lama satu jam.
- **Bukti:** `6f4a9df`, `17fdb0b`, `9e09fc0`; `httpapi/translate_run.go`, `internal/revise`.

### Impor terjemahan (S1–S4)

- **Masalah:** terjemahan terbitan sering lebih baik, tetapi tanpa timestamp.
- **Hasil:** ambil teks halaman, cocokkan ke baris, tandai semua.
- **Batasan:** penerbit sering menggabung atau memecah baris, sehingga pasangan bisa salah.
- **Bukti:** `bc99960`, `e8f8990`, `1e90114`; `internal/scrape`, `internal/align`.

### Review (V1–V5)

- **Masalah:** teks mesin terlihat sudah jadi walau belum diperiksa.
- **Hasil:** asal dan status tiap baris terlihat, baris meragukan diperiksa dulu.
- **Batasan:** baris tanpa tanda ragu belum tentu benar.
- **Bukti:** `8400e55`, `5031bff`, `87e854d`; `httpapi/review.go`, `ReviewNavigator.tsx`.

### Export (X1–X4)

- **Masalah:** hasil harus bisa langsung dipakai di pemutar lain.
- **Hasil:** file dibuat di browser dari isi editor.
- **Batasan:** presisi waktu seperseratus detik.
- **Bukti:** `05e62a4`, `34720a9`; `frontend/src/utils/lrcFormat.ts`.

### Bahasa, pemantauan, dan batas (M1–M4)

- **Masalah:** aplikasi terbuka tanpa akun, sehingga pemakaian AI dan data perlu dijaga.
- **Hasil:** dua bahasa antarmuka, `/stats`, batas harian, dan akses pemilik.
- **Batasan:** hanya untuk satu proses server; orang dalam satu jaringan bisa berbagi batas.
- **Bukti:** `7d8c1fa`, `51dd38a`, `614bcd0`, `698f5bc`; `internal/quota`, `httpapi/limits.go`.
