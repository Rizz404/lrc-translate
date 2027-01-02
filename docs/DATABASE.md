# Database

SQLite lewat GORM, dalam dua file di direktori yang sama (ADR-002, ADR-020). Model ada di `backend/internal/db/models.go`.

## ERD

```mermaid
erDiagram
    tracks ||--o{ lines : memiliki
    tracks ||--o{ scrape_sources : memiliki
    tracks ||--o{ translation_logs : "dirujuk (file kedua)"
    tracks ||--o{ line_reviews : "dirujuk (file kedua)"
    tracks ||--o{ approved_corrections : "dirujuk (file kedua)"
```

Hanya relasi `tracks`–`lines` yang dideklarasikan sebagai constraint (`OnDelete:CASCADE`). Relasi lain lewat `track_id`.

## Database utama

| Tabel | Isi |
|---|---|
| `tracks` | Metadata lagu, sumber (`lrclib` atau `manual`), bahasa terdeteksi, LRC mentah |
| `lines` | Satu baris per timestamp: asli, romaji, terjemahan, asal, saran untuk revert, status review |
| `scrape_sources` | Teks mentah dari halaman lirik |
| `translation_caches` | Hasil terjemahan per baris; hanya dipakai fitur AI reference yang nonaktif |

## `translation-logs.sqlite`

| Tabel | Isi |
|---|---|
| `translation_logs` | 20 run terakhir per track, dengan kode alasan, bukan error mentah |
| `line_reviews` | Keraguan AI reviewer |
| `approved_corrections` | Koreksi yang disetujui pemilik beserta vektornya |
| `ai_usages` | Total per model dan hari untuk `/stats` |
| `ai_quota`, `ai_quota_salts` | Hitungan permintaan AI hari ini per pengunjung (hash) dan secret hariannya |

File ini dibuka dengan satu koneksi agar penulisan antre. Bila gagal dibuka, aplikasi tetap berjalan tanpa riwayat.

## Index

| Tabel | Index |
|---|---|
| `lines`, `scrape_sources`, `translation_logs`, `line_reviews` | `track_id` |
| `approved_corrections` | unik `line_id`; `track_id`; `source_lang` + `target_lang` |
| `translation_caches` | unik `cache_key` |

## Migrasi

- Kedua file dimigrasi otomatis saat start dengan `AutoMigrate`.
- Skema database utama dikunci oleh tes terhadap `backend/internal/db/testdata/main-schema.sql`. Mengubahnya butuh pekerjaan operator di production, lihat [DEPLOYMENT.md](DEPLOYMENT.md#rilis).
- Saat start, waktu baris yang berbeda dari timestamp-nya diperbaiki (`db/repair.go`, ADR-031).
