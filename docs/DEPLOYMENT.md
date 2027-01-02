# Deployment

## Environment

| Environment | File | Catatan |
|---|---|---|
| Standalone | `docker-compose.yml` | Hanya aplikasi, di-build lokal, default di `127.0.0.1:8080` |
| Staging | `compose.staging.yaml` | `127.0.0.1:${APP_PORT:-18081}`, bergabung ke network `lrc-staging-metrics` |
| Production | `compose.production.yaml` | `127.0.0.1:${APP_PORT:-8081}`, volume dan network eksternal |

## Prasyarat

File staging dan production wajib `APP_IMAGE`. Staging juga wajib `APP_ENV_FILE`; production wajib `APP_DATA_VOLUME` dan `APP_NETWORK`. Nilainya ada di host, bukan di repository.

Staging dan production berjalan pada host yang dikelola [platform-infra](https://github.com/Rizz404/platform-infra). Jangan build ulang atau restart container terkelola dengan tangan.

Image berjalan sebagai UID 10001, tetapi `compose.production.yaml` sementara menimpanya dengan `100:101` agar cocok dengan kepemilikan volume yang sudah ada.

## Pipeline

`.github/workflows/ci.yaml` memakai workflow bersama dari [platform-workflows](https://github.com/Rizz404/platform-workflows) yang di-pin per commit. File itu sumber kebenaran untuk versi.

| Job | Tugas |
|---|---|
| PR validation plan | Menentukan job mana yang perlu berjalan |
| Backend | Format, vet, tes, build, verifikasi module |
| Frontend | Install bersih, lint, build, `npm audit` |
| Source Security | Pemindaian secret dan dependency |
| Container | Build image, pemindaian, SBOM, smoke test; di `main` juga publish dan sign |
| Build and Test | Status check wajib yang menggabungkan hasil |
| Image Scan | Hanya flash release: pemindaian di samping deployment |
| Delivery | Staging lalu production, dengan catatan deployment |

Perubahan yang hanya menyentuh `*.md` di root, `docs/`, `frontend/README.md`, atau `.github/dependabot.yaml` hanya menjalankan pemindaian secret dan **tidak dirilis**. **Re-run all jobs** pada run `main` terbaru tetap merilisnya.

Pull request melewati job container bila hanya menyentuh `README.md`, `docs/*.md`, source `ts`/`tsx`/`css` frontend, atau file Go di `align`, `gemini`, atau `httpapi`.

## Rilis

1. Buka pull request ke `main` dan tunggu **Build and Test**.
2. Squash merge.
3. Pipeline menerbitkan image, men-deploy ke staging, memverifikasi, lalu mempromosikan digest yang sama ke production.

Merge perubahan aplikasi ke `main` berarti rilis ke production, dan rilis mengakhiri terjemahan yang sedang berjalan.

Runtime deployment mem-backup database, memasang image, memeriksa health, dan memulihkan image sebelumnya bila gagal. Ia juga menolak promosi atau rollback bila skema database utama berbeda dari yang dicatatnya; rilis yang mengubah skema butuh pekerjaan operator di host dulu, dan ada tes yang gagal saat skema berubah. `translation-logs.sqlite` tidak ikut pemeriksaan itu. Backup deployment menyertakannya, tanpa secret hitungan pengunjung, setelah setelan host `sqlite_extra_databases` menyebutnya. Rollback tidak memulihkan database mana pun.

### Flash release

Untuk perubahan yang sudah pasti, beri label pull request lalu merge tanpa menunggu check:

```sh
gh pr edit <nomor> --add-label flash
gh pr merge <nomor> --squash --admin
```

Smoke test dan staging dilewati. Pemindaian image berjalan di samping deployment: bila gagal, rilis sudah live, jadi perbaiki atau jalankan **Rollback production**. Tes, pemindaian secret, backup, dan health check server tetap berjalan. Versi yang tidak sehat diganti kembali oleh server, tetapi production bisa down beberapa menit.

Jalur normal dipakai bila perubahan menyentuh migrasi, skema, atau file SQL, bila perubahan sebelumnya belum sampai production, atau bila run adalah re-run (aturan ini ada di workflow bersama). Jangan pakai flash untuk perubahan autentikasi atau pembayaran. Staging tetap di versi lama sampai rilis normal berikutnya. Perubahan skema utama wajib memperbarui `main-schema.sql`, yang juga membawanya ke jalur normal.

## Verifikasi

Pastikan `GET /api/health` mengembalikan `ok` dan job **Delivery** selesai.

## Rollback

Jalankan dari halaman GitHub Actions pada `main`:

| Workflow | Kegunaan |
|---|---|
| Deploy production | Promosikan rilis yang sedang aktif di staging |
| Rollback production | Kembali ke rilis terverifikasi sebelumnya |
| Synchronize deployment record | Koreksi catatan di platform-infra tanpa redeploy |
