# LRC Translate

Aplikasi web untuk membuat lirik tersinkron (`.lrc`) berlapis: lirik asli, terjemahan, dan romaji pada timestamp yang sama. Ditujukan bagi pendengar yang ingin memahami atau menyanyikan lagu berbahasa asing di pemutar musik atau aplikasi karaoke. Tidak perlu akun.

## Fitur utama

- Cari lagu di [LRCLIB](https://lrclib.net), atau tempel dan unggah LRC sendiri. Lagu terakhir diingat di browser.
- Terjemahkan satu lagu sekaligus dengan AI. Proses berjalan di server, ada retry untuk baris gagal dan riwayat tiap run. Terjemahan yang ditulis sendiri tidak ditimpa.
- Edit lirik, terjemahan, romaji, dan timestamp per baris. Baris yang belum diperiksa ditandai, dan baris yang meragukan ditunjuk oleh AI reviewer.
- Minta AI merevisi terjemahan dengan kalimat biasa, lalu terima atau tolak tiap usulan.
- Romanisasi lirik Jepang (Kagome, atau AI bila diminta).
- Opsi lanjutan: impor terjemahan dari halaman lirik dan cocokkan ke baris lagu.
- Salin atau unduh `.lrc`. Antarmuka bahasa Indonesia dan Inggris.

Server juga membatasi permintaan AI per hari dan menyediakan halaman publik `/stats` berisi total pemakaian AI.

## Tech stack

| Bagian | Teknologi |
|---|---|
| Backend | Go, Gin, GORM dengan `glebarez/sqlite` (pure Go), goquery, Kagome, `robotstxt`, Prometheus client |
| Frontend | React 19, TypeScript, Vite, Tailwind CSS 4, TanStack Query, Zustand, React Router, i18next, Motion |
| Tooling | Air, Oxlint, `concurrently` |
| Runtime | Satu image Alpine, user non-root |

## Cara kerja

```mermaid
flowchart LR
    B[Browser: React SPA] -->|/api| G[Server Go]
    G --> D[(SQLite)]
    G --> L[LRCLIB]
    G --> A[Provider AI, berurutan]
    G --> W[Halaman lirik]
```

Di production satu container menjalankan server Go yang juga melayani frontend hasil build. Detail ada di [ARCHITECTURE](docs/ARCHITECTURE.md).

Terjemahan memakai server apa pun dengan API OpenAI-compatible, sampai lima provider yang dicoba berurutan. Lirik, judul, dan nama artis dapat dikirim ke setiap provider yang dikonfigurasi. Tanpa provider, pencarian, editor, dan export tetap berfungsi.

## Memulai

### Prasyarat

- Go 1.26.5 atau lebih baru (CI memakai 1.27.5)
- Node.js dengan npm (CI memakai 26.13.1)
- [Air](https://github.com/air-verse/air) untuk `npm run dev` di root
- Docker atau Podman untuk stack standalone

### Instalasi

```sh
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
npm install
npm --prefix frontend install
```

Isi `AI_1_URL` dan `AI_1_MODELS` di `backend/.env` agar bisa menerjemahkan.

### Menjalankan

```sh
npm run dev
```

Frontend ada di `http://localhost:5173` dan meneruskan `/api` ke backend di `http://localhost:8500`. Database dibuat di `backend/data/db.sqlite`. Cara menjalankan terpisah dan daftar environment variable ada di [GUIDE](docs/GUIDE.md).

Untuk container:

```sh
cp .env.example .env
docker compose up -d --build
```

Aplikasi terbit di `127.0.0.1:8080` (ubah dengan `APP_BIND` dan `APP_PORT`). Data disimpan di volume `app-data`. Bila dibuka ke publik, letakkan di belakang reverse proxy ber-HTTPS.

## Pengujian

```sh
cd backend
go test ./...
```

Frontend belum punya tes otomatis. Pemeriksaan lengkap ada di [TESTING](docs/TESTING.md).

## Dokumentasi

| Dokumen | Dibaca saat |
|---|---|
| [PRD](docs/PRD.md) | Ingin tahu kebutuhan, status fitur, dan rencana |
| [ARCHITECTURE](docs/ARCHITECTURE.md) | Memahami susunan dan alur aplikasi |
| [DECISIONS](docs/DECISIONS.md) | Bertanya mengapa dibuat begitu |
| [CASE-STUDY](docs/CASE-STUDY.md) | Ingin ringkasan tantangan teknisnya |
| [GUIDE](docs/GUIDE.md) | Menyiapkan, memakai, mengonfigurasi, dan mengubah aplikasi |
| [API](docs/API.md) | Memakai endpoint |
| [DATABASE](docs/DATABASE.md) | Melihat tabel dan migrasi |
| [TESTING](docs/TESTING.md) | Menguji perubahan dan menilai kualitas terjemahan |
| [DEPLOYMENT](docs/DEPLOYMENT.md) | Merilis dan rollback |
| [OPERATIONS](docs/OPERATIONS.md) | Memantau, backup, dan menangani gangguan |
| [PRODUCT](PRODUCT.md), [DESIGN](DESIGN.md) | Arah produk dan design system |
| [SECURITY](SECURITY.md) | Melaporkan celah keamanan |
| [CHANGELOG](CHANGELOG.md) | Melihat riwayat perubahan |

## Status

Aktif dikembangkan. Batasan penting:

- Tidak ada akun: siapa pun yang memegang link sebuah lagu bisa mengeditnya.
- Hanya satu instance server. Terjemahan yang sedang berjalan hilang saat server restart.
- Hasil impor dari halaman lirik adalah tebakan posisi dan wajib diperiksa.
- Timestamp tidak bisa dibuat untuk lagu yang tidak punya lirik tersinkron.

## Repository terkait

| Repository | Peran |
|---|---|
| [platform-workflows](https://github.com/Rizz404/platform-workflows) | Workflow CI/CD bersama |
| [platform-infra](https://github.com/Rizz404/platform-infra) | Runtime deployment dan catatan deployment |
| [centralized-monitoring-deployment](https://github.com/Rizz404/centralized-monitoring-deployment) | Metrik, dashboard, dan alert |
