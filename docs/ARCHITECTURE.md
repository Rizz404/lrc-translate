# Arsitektur

Susunan aplikasi saat ini. Alasannya ada di [DECISIONS.md](DECISIONS.md), environment variable di [GUIDE.md](GUIDE.md), endpoint di [API.md](API.md).

## Gambaran umum

```mermaid
flowchart LR
    B[Browser: React SPA] -->|/api| G[Server Go: Gin]
    G --> D[(SQLite: lagu)]
    G --> H[(SQLite: riwayat dan data AI)]
    G --> L[LRCLIB]
    G --> T[Provider AI, berurutan]
    G --> W[Halaman lirik]
    P[Prometheus] -->|port terpisah| G
```

Di production satu container menjalankan server Go yang juga melayani frontend hasil build (`STATIC_DIR`). Path tak dikenal di luar `/api/` mengembalikan `index.html` agar route client tetap hidup setelah refresh. Saat development, Vite melayani frontend dan mem-proxy `/api`.

Tidak ada akun. URL track berisi UUID acak, dan siapa pun yang punya URL bisa mengeditnya. Daftar dan hapus track butuh owner key (ADR-029).

## Komponen

Entry point `backend/cmd/server/main.go` memuat konfigurasi, membuka database, menyusun daftar provider AI, memuat kamus Jepang, lalu menjalankan server.

| Komponen | Tanggung jawab | Lokasi |
|---|---|---|
| `config` | Environment variable dan default | `backend/internal/config` |
| `db` | Model, koneksi, migrasi, perbaikan waktu baris | `backend/internal/db` |
| `httpapi` | Route, handler, bentuk request dan response | `backend/internal/httpapi` |
| `lrclib`, `lrc` | Client LRCLIB; parsing dan format LRC | `backend/internal/` |
| `openaicompat` | Client server AI OpenAI-compatible | `backend/internal/openaicompat` |
| `gemini` | API Gemini, hanya untuk setelan `GEMINI_*` lama | `backend/internal/gemini` |
| `llmprompt`, `llmerr` | Prompt dan parsing jawaban; kode alasan kegagalan | `backend/internal/` |
| `retrieval`, `revise` | Koreksi serupa yang disetujui; tool dan batas asisten revisi | `backend/internal/` |
| `quota`, `aiusage` | Batas harian; hitungan token dan biaya | `backend/internal/` |
| `romanize` | Jepang ke romaji dengan Kagome | `backend/internal/romanize` |
| `scrape`, `align` | Ambil halaman lirik; cocokkan teks ke baris | `backend/internal/` |
| `observability` | Metrik Prometheus | `backend/internal/observability` |
| `cmd/eval`, `evalset` | Pembanding kualitas terjemahan | `backend/cmd/eval`, `backend/internal/evalset` |
| Halaman | Cari, editor, pemantauan AI | `frontend/src/pages` |
| Komponen UI | Editor baris, navigator review, panel | `frontend/src/components` |
| Store | Track terbuka dan toggle romaji; pencarian | `frontend/src/store` |
| API client | Fetch dan tipe tulisan tangan yang mencerminkan `httpapi/dto.go` | `frontend/src/api` |
| i18n | Teks Inggris dan Indonesia; fallback Indonesia | `frontend/src/i18n` |
| Util | Teks LRC export, lagu terakhir (`localStorage`) | `frontend/src/utils` |

`lrc` dan `align` tidak melakukan I/O sehingga bisa dites tanpa jaringan atau database.

TanStack Query memuat data dan menjalankan mutation. Setelah dimuat, track hidup di store editor dan response mutation menambalnya per baris. Refetch saat focus dan reconnect dimatikan karena akan mereset editor.

## Alur utama

### Impor

LRC berasal dari entri LRCLIB, atau dari teks tempel/unggah (maksimum 200 KB dan 500 baris). Server mem-parse, menerapkan `[offset:]`, membuang tag per kata, menebak apakah liriknya Jepang (minimal sepersepuluh karakter kana dan Han adalah kana), lalu menyimpan track baru. Untuk teks tempel, judul dan artis diambil dari form, lalu dari `[ti:]` dan `[ar:]`. Baris dengan beberapa timestamp menjadi beberapa baris.

"Create & translate" meneruskan bahasa pilihan ke editor lewat memori, sehingga refresh tidak memulai terjemahan lagi.

### Terjemahan

Request dijawab segera (atau ditolak bila batas harian habis), pekerjaan berjalan di latar belakang, dan editor menanyakan statusnya tiap dua detik.

1. Muat track dan pilih teks sumber: lirik asli, atau terjemahan impor bila ada.
2. Lewati baris yang diterjemahkan manual dan baris yang sudah dalam bahasa tujuan.
3. Kelompokkan per bahasa sumber dan kirim tiap kelompok sebagai satu permintaan, dengan judul dan artis sebagai konteks berkutip. Bila retrieval aktif, koreksi serupa ditambahkan sebagai contoh.
4. Bila model gagal, kirim ke model berikutnya. Server yang tidak terjangkau atau key yang ditolak melewati model lain di server itu.
5. Simpan hasil sebagai `ai` dan tandai perlu diperiksa, hanya bila baris belum berubah sejak langkah 1.
6. Catat run di file riwayat. Kegagalan di sini hanya masuk log.
7. Laporkan selesai, lalu minta AI menunjuk baris meragukan (ADR-026).

Model yang gagal bukan error HTTP: hasil berisi baris gagal dengan kode alasan. Jawaban harus berupa JSON array dengan jumlah entri sama dengan jumlah baris. Instruksi gaya pengguna dikutip dalam prompt dan berada di bawah aturan format ini.

Romanisasi AI memakai pola yang sama: semua baris dalam satu permintaan, tidak menulis apa pun bila jumlah baris jawaban tidak cocok, dan melewati baris yang diedit selama berjalan.

### Revisi

Permintaan pengguna dikirim bersama tiga tool: baca baris, cari baris, dan usulkan perubahan (ADR-027). Usulan disimpan di memori sampai diterima atau ditolak. Menerima hanya menulis bila baris belum berubah sejak dibaca model.

### Scrape dan align

1. **Scrape** hanya mengambil halaman dari web server publik, memeriksa `robots.txt` untuk tiap alamat, dan menyimpan teks mentahnya (ADR-030). utatime.com punya parser khusus yang juga membaca romaji; halaman lain memakai ekstraksi generik.
2. **Align** memakai strategi pertama yang cocok. Jeda adalah baris tanpa huruf atau angka dan tidak pernah menerima teks.
   1. panjang sama dengan jeda di posisi sama: satu lawan satu;
   2. jumlah baris teks sama dengan jumlah baris berkata atau total baris: berurutan ke baris berkata;
   3. jumlah blok sama: blok per blok;
   4. selain itu: proporsional.

Semua baris hasil align ditandai. Terjemahan manual dipertahankan.

### Simpan dan export

Terjemahan tersimpan 800 ms setelah berhenti mengetik; meninggalkan field, baris, atau halaman menyimpan yang tertunda. Export berjalan di browser dari state editor. Waktu baris selalu dibaca dari timestamp (ADR-031).

## Struktur folder

```text
backend/
  cmd/server/          Entry point, pemilihan provider, command corrections
  cmd/eval/            Pembanding kualitas terjemahan
  internal/            Paket pada tabel di atas
frontend/src/          Aplikasi React
.github/workflows/     CI dan deployment
Dockerfile             Build multi-stage frontend dan backend
docker-compose.yml     Stack standalone
compose.staging.yaml   Staging
compose.production.yaml Production
deploy/smoke.env       Environment smoke test lama, lihat RM-23 di PRD
docs/                  Dokumentasi
```

## Data dan penyimpanan

Dua file SQLite: database utama berisi lagu, dan `translation-logs.sqlite` berisi riwayat dan data AI (ADR-020). Detailnya di [DATABASE.md](DATABASE.md).

### Asal tiap baris

`method` mencatat asal terjemahan:

| Nilai | Sumber |
|---|---|
| `none` | Belum ada terjemahan |
| `mt` | LibreTranslate, sudah dihapus; hanya di data lama |
| `ai` | Terjemahan AI |
| `scrape` | Terjemahan terbitan yang dicocokkan otomatis |
| `manual` | Diedit pengguna |

`romanized_source` melakukan hal serupa untuk romaji: `internal` (Kagome), `ai`, `scrape`, atau `manual`. Romanisasi otomatis dan AI melewati dua yang terakhir.

`needs_review` menandai teks yang belum dikonfirmasi. Diset oleh translate, align, dan revert. Dihapus dengan mengedit terjemahan, mengonfirmasi baris, menghapus terjemahan, atau mereset track. Edit manual pertama menyimpan terjemahan sebelumnya di field `suggested_*` sebagai sumber Revert.

## Layanan eksternal

| Layanan | Timeout | Percobaan | Bila gagal |
|---|---|---|---|
| LRCLIB | 10 detik | 1 | Pencarian atau impor menampilkan error |
| Halaman lirik | 15 detik per request, 30 detik per impor | 1 | Pesan umum ke pengguna, alasan di log server |
| Model AI | Bagian dari `TRANSLATE_TIMEOUT` (10 menit) | 1, atau 3 untuk model terakhir | Fallback ke model berikutnya, lalu baris gagal bisa dicoba lagi |

Tiap model mendapat bagian yang sama dari sisa waktu (ADR-018). Hanya model terakhir yang di-retry, untuk rate limit, error server, gangguan jaringan, dan jawaban yang tidak bisa dipakai.

## Keamanan

- Secret hanya ada di environment server. Log tidak memuat lirik, key, atau alamat pengunjung.
- Pengambilan halaman hanya ke alamat publik pada port 80 dan 443 (ADR-030).
- Riwayat terjemahan hanya berisi kode alasan, bukan error mentah (ADR-016).
- Pelaporan celah: [SECURITY.md](../SECURITY.md).

## Batasan yang diketahui

- Satu proses server dengan dua file SQLite. Terjemahan berjalan hidup di memori, jadi restart mengakhirinya. Beberapa replica tidak didukung.
- Tiap request hanya menulis kolom yang diubah, dan proses lama melewati baris yang diedit. Dua edit pada field yang sama tetap last-write-wins.
- Perubahan banyak baris adalah satu transaksi, dibuka hanya untuk menulis, setelah panggilan AI atau jaringan.
- Endpoint AI reference dan komponen `ScrapeReference` disimpan tetapi tidak bisa dijangkau (ADR-008).

## Menjaga dokumen tetap sinkron

| Perubahan | Dokumen |
|---|---|
| Fitur ditambah, diubah, atau dihapus | [PRD](PRD.md), [CHANGELOG](../CHANGELOG.md), daftar fitur README |
| Komponen atau alur data | Dokumen ini |
| Model database | [DATABASE](DATABASE.md) |
| Endpoint | [API](API.md) |
| Environment variable, tooling, konvensi | [GUIDE](GUIDE.md), `.env.example` |
| Tes dan pengukuran | [TESTING](TESTING.md) |
| CI dan rilis | [DEPLOYMENT](DEPLOYMENT.md) |
| Monitoring dan pemulihan | [OPERATIONS](OPERATIONS.md) |
| Pilihan yang mahal dibalik | [DECISIONS](DECISIONS.md) |
| Pengguna, voice, prinsip; warna, layout, komponen | [PRODUCT](../PRODUCT.md); [DESIGN](../DESIGN.md) |
