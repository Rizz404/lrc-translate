# Panduan

Menyiapkan, memakai, mengonfigurasi, dan mengubah LRC Translate.

## Setup

Prasyarat dan langkah cepat ada di [README](../README.md#memulai). Untuk menjalankan backend dan frontend terpisah:

```sh
cd backend
go run ./cmd/server
```

```sh
cd frontend
npm install
npm run dev
```

Frontend berjalan di `http://localhost:5173` dan mem-proxy `/api` ke `http://localhost:8500`. Set `PORT=8500` di `backend/.env`, atau set `VITE_API_BASE_URL` di `frontend/.env` bila backend ada di alamat lain.

## Memakai aplikasi

1. Cari judul lagu lalu pilih versi yang punya lirik tersinkron, atau tempel/unggah LRC.
2. Ketuk sebuah baris untuk mengedit lirik, terjemahan, atau timestamp. Perubahan tersimpan otomatis.
3. Tekan Translate, pilih bahasa tujuan, dan tambahkan instruksi gaya bila perlu.
4. Lompati baris yang belum diperiksa dari bar bawah. Baris yang meragukan dikunjungi dulu.
5. Untuk lirik Jepang, pakai toggle Original/Romaji.
6. Salin atau unduh dari bar atas.

Alat lain ada di bagian bawah editor: revisi dengan AI, riwayat terjemahan, batas AI harian, romanisasi ulang, impor terjemahan dari halaman lirik, dan reset.

## Konfigurasi

Backend membaca environment variable dan, saat development, `backend/.env`.

| Variable | Default | Kegunaan |
|---|---|---|
| `PORT` | `8080` | Port HTTP |
| `DB_DRIVER` | `sqlite` | Driver database, hanya `sqlite` |
| `DB_DSN` | `data/db.sqlite` | Path database |
| `LRCLIB_BASE_URL` | `https://lrclib.net/api` | Base URL LRCLIB |
| `AI_n_URL` | kosong | Base URL provider `n` (1–5), termasuk `/v1` bila dipakai |
| `AI_n_MODELS` | kosong | Daftar ID model dipisah koma, dicoba berurutan |
| `AI_n_API_KEY` | kosong | Bearer token bila diperlukan |
| `AI_n_NAME` | `ai-n` | Label di log server |
| `EMBED_URL` | kosong (mati) | Server embedding untuk [koreksi yang disetujui](OPERATIONS.md#koreksi-yang-disetujui) |
| `EMBED_MODEL` | kosong | ID model embedding |
| `EMBED_API_KEY` | kosong | Token untuk server embedding |
| `TRANSLATE_TIMEOUT` | `10m` | Batas satu terjemahan, dibagi semua model |
| `AI_LIMIT_PER_VISITOR` | `60` | Permintaan AI per pengunjung per hari UTC |
| `AI_LIMIT_PER_DAY` | `300` | Permintaan AI seluruh server per hari UTC |
| `CLIENT_IP_HEADER` | kosong (koneksi) | Header alamat pengunjung dari proxy tepercaya, lihat [Operasional](OPERATIONS.md#batas-pemakaian) |
| `CLIENT_IP_HOPS` | `1` | Alamat ke berapa dari kanan header itu |
| `OWNER_KEY` | kosong (mati) | Secret minimal 16 karakter: mengangkat batas per pengunjung, wajib untuk daftar dan hapus track |
| `ALLOWED_ORIGIN` | `http://localhost:5173` | Origin CORS |
| `STATIC_DIR` | kosong | Folder frontend hasil build untuk dilayani |
| `METRICS_ADDR` | kosong (mati) | Alamat listener metrik, misalnya `:9091` |

`LOCAL_LLM_*`, `GEMINI_*`, dan `TRANSLATE_PROVIDER` sudah deprecated dan hanya dibaca bila tidak ada `AI_n_*`.

Contoh dua provider:

```sh
AI_1_NAME=omniroute
AI_1_URL=https://omniroute.example.com/v1
AI_1_API_KEY=<api-key>
AI_1_MODELS=main-model,backup-model

AI_2_NAME=gemini
AI_2_URL=https://generativelanguage.googleapis.com/v1beta/openai
AI_2_API_KEY=<api-key>
AI_2_MODELS=gemini-3.5-flash-lite
```

File Compose tidak meneruskan `EMBED_*`. Untuk memakainya di container, tambahkan ke `environment` pada file Compose yang dijalankan. Stack standalone juga membaca `APP_PORT` dan `APP_BIND` dari `.env` di root, lihat [`.env.example`](../.env.example).

Jangan commit API key. File `.env` diabaikan Git dan tidak masuk Docker build context.

## Mengubah aplikasi

### Konvensi

- Bekerja di branch dari `main`, dengan Conventional Commits satu baris: `type(scope): description`.
- Pilih perubahan terkecil yang menyelesaikan masalah.
- Fitur yang tidak dipakai dikomentari dengan alasan singkat dan nomor ADR, tidak langsung dihapus.
- Tambahkan tiap teks antarmuka ke `en.ts` dan `id.ts`.
- Komentar menjelaskan alasan. Rujuk keputusan dengan nomornya, misalnya `docs/DECISIONS.md (ADR-006)`.
- Perbaikan bug disertai tes yang gagal tanpanya.
- Perbarui dokumen di pull request yang sama dengan kodenya.
- Jangan publikasikan celah yang belum diperbaiki, karena repository ini publik. Cukup sebut pekerjaannya; langkah reproduksi disimpan di `docs/private/`, yang diabaikan Git.
- Ikuti aturan portabilitas database pada ADR-002.

### Menambah atau mengubah endpoint

1. Definisikan request dan response di `httpapi/dto.go`.
2. Tambahkan handler dan daftarkan di `router.go`.
3. Cerminkan tipe di `frontend/src/api/types.ts` dan pemanggilnya di `client.ts`.
4. Tambahkan tes handler.
5. Perbarui [API.md](API.md).

### Mengubah model database

Edit `db/models.go`. `AutoMigrate` menambah tabel dan kolom saat start, tetapi tidak menghapus, mengganti nama, atau mengonversi data. Perubahan seperti itu butuh migrasi eksplisit yang diuji pada salinan data nyata. Jaga kompatibel dengan rilis sebelumnya agar rollback tetap bisa.

### Menambah provider AI

Server OpenAI-compatible cukup lewat konfigurasi. Untuk API lain:

1. Implementasikan `Translator` dari `httpapi/router.go`. `TranslateBatch` harus mengembalikan satu hasil per baris, berurutan, dan hanya bertanya sekali.
2. Pakai `internal/llmprompt`, dan klasifikasikan kegagalan dengan `internal/llmerr` agar fallback tahu harus apa.
3. Tambahkan setelan di `config` dan `resolveProviders` di `main.go`.
4. Perbarui kedua `.env.example`, file Compose, dan panduan ini.

### Mengubah prompt terjemahan

Edit `llmprompt/prompt.go`. Prompt satu baris dan satu lagu berbagi aturan, jadi ubah keduanya. Unit test tidak bisa menilai kualitas: [bandingkan hasil](TESTING.md#membandingkan-kualitas-terjemahan) sebelum dan sesudah, lalu lihat beberapa lagu nyata.

## Pemecahan masalah

- Port 8080 bisa masuk rentang yang dicadangkan Hyper-V atau WSL di Windows. Karena itu proxy Vite mengharapkan backend di port 8500.
- Git menyimpan file Go dengan LF. `gofmt -l` bisa mendaftar file yang di-checkout dengan CRLF walau isi yang di-commit sudah benar.
- Hasil lint atau build aneh setelah pull: jalankan `npm ci` lagi.

Gangguan di server ada di [OPERATIONS.md](OPERATIONS.md#penanganan-gangguan).
