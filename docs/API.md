# API

## Base URL dan autentikasi

Semua endpoint ada di bawah `/api`, dengan body dan response JSON. Tipe lengkap ada di `backend/internal/httpapi/dto.go`.

Tidak ada login. Track dicapai lewat ID (UUID). Owner key dikirim di header `X-Owner-Key`: wajib untuk mendaftar dan menghapus track, dan mengangkat batas AI per pengunjung. Lima key salah dari satu alamat menutup akses pemilik selama satu jam.

## Format error

```json
{ "error": "pesan" }
```

Bila batas AI harian habis, status `429` dengan header `Retry-After` dan body:

```json
{ "error": "today's limit of AI requests is used up", "reason": "<kode>", "retry_at": "<waktu>" }
```

Kegagalan model AI bukan error HTTP. Ia dilaporkan di run sebagai kode alasan per baris.

## Endpoint

| Method | Path | Kegunaan |
|---|---|---|
| `GET` | `/health` | Status dan model AI pertama; `503` bila database utama tidak terbaca |
| `GET` | `/limits` | Sisa batas AI hari ini |
| `GET` | `/ai-stats` | Total AI publik per model dan hari, `?days=7`, `30` (default), atau `all` |
| `GET` | `/search` | Cari di LRCLIB; butuh `title` atau `artist` |
| `GET` | `/tracks` | Daftar track (owner key) |
| `POST` | `/tracks/import` | Impor dari LRCLIB: `lrclib_id` |
| `POST` | `/tracks/import-lrc` | Buat dari teks LRC: `lrc`, `title`, `artist` (200 KB, 500 baris) |
| `GET`, `PUT` | `/tracks/:id` | Baca atau ubah `title`, `artist`, `album`, `language` |
| `DELETE` | `/tracks/:id` | Hapus track (owner key); `204` |
| `PUT` | `/tracks/:id/lines/:lineId` | Ubah `original`, `romanized`, `translation`, `timestamp`, `needs_review` |
| `POST` | `/tracks/:id/lines/:lineId/revert` | Revert baris |
| `POST` | `/tracks/:id/reset` | Hapus progres terjemahan dan romaji |
| `POST` | `/tracks/:id/translate` | Mulai terjemahan; `202` |
| `GET` | `/tracks/:id/translate` | Run yang berjalan atau terakhir, `null` bila tidak ada |
| `POST` | `/tracks/:id/translate/clear` | Hapus terjemahan: `line_ids` (kosong berarti semua) |
| `GET` | `/tracks/:id/translation-logs` | Run terjemahan terbaru |
| `POST` | `/tracks/:id/revise` | Mulai revisi: `instruction` (1–300 karakter); `202` |
| `GET` | `/tracks/:id/revise` | Run revisi dan usulan yang belum diputuskan |
| `POST` | `/tracks/:id/revise/:lineId/accept` | Simpan satu usulan: `run_id`; `409` bila baris sudah berubah |
| `POST` | `/tracks/:id/revise/:lineId/reject` | Buang satu usulan: `run_id`; `204` |
| `POST` | `/tracks/:id/romanize` | Romanisasi otomatis |
| `POST` | `/tracks/:id/romanize/ai` | Mulai romanisasi AI, hanya lirik Jepang; `202` |
| `GET` | `/tracks/:id/romanize/ai` | Run romanisasi AI |
| `POST` | `/tracks/:id/scrape` | Ambil teks halaman lirik: `source_url` (opsional) |
| `POST` | `/tracks/:id/align` | Cocokkan teks ke baris: `scrape_source_id`, `language` |

Bila `METRICS_ADDR` diset, `GET /metrics` pada listener terpisah memberi `http_server_requests_total` dan `http_server_request_duration_seconds`.

## Contoh

Mulai terjemahan:

```http
POST /api/tracks/<id>/translate
Content-Type: application/json

{ "target_lang": "id", "line_ids": [], "source": "original", "instructions": "lebih puitis" }
```

`line_ids` kosong berarti semua baris. `source` bernilai `original` (default) atau `scrape`. Response berisi `id`, `status` (`running` atau `finished`), `model`, `elapsed_ms`, `lines`, dan bila ada `failed`, `skipped_manual`, `skipped_changed`, `review`, `doubts`.

Health:

```json
{ "status": "ok", "translate_model": "<model>" }
```
