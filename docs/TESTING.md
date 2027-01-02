# Pengujian

## Tes otomatis

Jalankan pemeriksaan untuk sisi yang diubah sebelum membuka pull request.

Backend:

```sh
cd backend
go vet ./...
go test ./...
```

Frontend:

```sh
cd frontend
npm ci
npm run lint
npm run build
```

- Tes backend ada di samping kodenya. HTTP client diuji terhadap server `httptest`, bukan layanan asli.
- Tes handler memakai file SQLite sementara. Ikuti `backend/internal/httpapi/update_line_test.go`, termasuk menutup database, yang diwajibkan Windows sebelum file bisa dihapus.
- Perbaikan bug sebaiknya disertai tes yang gagal tanpanya.

## CI

CI memeriksa format Go, vet, tes, build, verifikasi module, lint dan build frontend, `npm audit`, secret dan dependency, serta image container. Rincian job ada di [DEPLOYMENT.md](DEPLOYMENT.md#pipeline).

## Membandingkan kualitas terjemahan

`cmd/eval` menerjemahkan lagu di `backend/internal/evalset/songs`, memberi skor, dan menyimpan laporan di `backend/eval-runs/` (tidak di-commit). Ia membaca `AI_n_*`, juga dari `backend/.env`. Tiap lagu satu permintaan per model, dan satu lagi dengan judge. Perintah ini memanggil provider sungguhan.

```sh
cd backend
go run ./cmd/eval -models model-a,model-b -judge model-c
go run ./cmd/eval -compare eval-runs/<sebelumnya>.json
```

| Flag | Kegunaan |
|---|---|
| `-review <model>` | Mengukur AI reviewer: referensi disisipi kesalahan sengaja (`mistake` di file lagu), lalu dihitung yang ditemukan dan baris benar yang ditandai |
| `-retrieval` | Mengirim koreksi yang disetujui dari `DB_DSN` sebagai contoh, memakai `EMBED_*` |
| `-tools` | Memeriksa model mana yang bisa tool calling, sekitar tiga permintaan per model |
| `-songs`, `-instructions`, `-out`, `-timeout` | Pilih lagu, tambah instruksi, lokasi laporan, batas waktu |

Model yang tidak terdaftar di provider mana pun ditanyakan ke provider pertama.

| Kolom | Arti |
|---|---|
| CHRF | Tumpang tindih n-gram karakter dengan referensi, 0–100, tanpa model |
| JUDGE | Rata-rata skor baris dari model judge, 1–5. Pilih judge yang berbeda dari model yang diuji |
| TIME | Lama terjemahan |
| FAILURE | Alasan lagu tidak bisa diterjemahkan atau dinilai |

Satu run per lagu berisik, jadi anggap selisih kecil sebagai noise. Lirik evaluasi adalah teks asli yang ditulis untuk set ini; jangan tambahkan lirik berhak cipta. Referensi dihitung hanya setelah dibaca manusia dan `reference_status` diubah dari `draft` ke `approved`.

## Yang belum diuji

- Frontend belum punya tes otomatis (RM-22).
- Editor belum diperiksa di iOS Safari dan dengan screen reader (RM-21).
- Prosedur backup dan restore standalone tidak tercakup CI.
