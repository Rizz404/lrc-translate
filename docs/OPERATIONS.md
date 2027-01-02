# Operasional

Memantau, mengelola, dan memulihkan aplikasi. Rilis dan rollback ada di [DEPLOYMENT.md](DEPLOYMENT.md), environment variable di [GUIDE.md](GUIDE.md#konfigurasi).

## Monitoring

- **AI:** halaman publik `/stats` menampilkan permintaan, kegagalan, fallback, waktu rata-rata, token, dan biaya per model (ADR-024).
- **Health:** `GET /api/health` membaca database utama lalu mengembalikan status dan model AI pertama. Bila database tidak terbaca, jawabannya `503` berstatus `unavailable` dan log menjelaskan sebabnya. Ia menunggu sampai 2 detik untuk database terkunci. Riwayat terjemahan dan AI tidak diuji.
- **Health container:** health check image memanggil `/api/health`, dan pada setup default juga memastikan file SQLite bisa dibaca dan ditulis. Tiga kegagalan berturut-turut berjarak 30 detik menandai container unhealthy.
- **Metrik:** set `METRICS_ADDR` untuk membuka `/metrics` di port terpisah. Jangan publikasikan port itu.
- **Staging** di-scrape oleh [centralized-monitoring-deployment](https://github.com/Rizz404/centralized-monitoring-deployment).
- **Production** dipantau dengan probe HTTPS ke `/api/health`.

## Log

Riwayat terjemahan pengguna hanya berisi kode alasan. Log server memuat provider, model, durasi, dan status HTTP tiap percobaan, tanpa lirik atau key.

Provider AI diatur dengan `AI_n_*` dan butuh restart. Pada environment terkelola, ubah lewat konfigurasi host. File Compose di host harus meneruskannya, dan deployment tidak memperbarui file itu.

## Penanganan gangguan

| Gejala | Kemungkinan sebab | Tindakan |
|---|---|---|
| Riwayat menunjukkan alasan usage limit | Kuota model habis | Tunggu reset, atau tambah model atau provider |
| Pengunjung ditolak setelah sedikit pemakaian | Semua dihitung satu, atau batas rendah | Periksa [alamat pengunjung](#batas-pemakaian), lalu batasnya |
| Halaman lirik gagal dimuat | Bukan web server publik di port 80/443, atau butuh proxy | Cari baris log berawalan `scrape:` |
| Log `line times: ... cannot be read` | Ada timestamp tersimpan yang tidak berbentuk `[mm:ss.xx]` | Buka lagunya dan koreksi timestamp |
| Satu provider selalu dilewati | Server tidak terjangkau atau key ditolak | Cek alasan di riwayat lalu log. Di container, `127.0.0.1` adalah container itu sendiri |
| Model selalu "can't be reached" padahal server hidup | ID model salah | Bandingkan dengan `GET <URL>/models` |
| Model gagal dengan alasan "took too long" | Bagiannya dari `TRANSLATE_TIMEOUT` habis | Kurangi model, pakai yang lebih cepat, atau naikkan batas |
| Jawaban tidak lengkap atau format salah | Model tidak mengikuti format atau mencapai batas output | Pakai model lain |
| Riwayat selalu kosong | File riwayat tidak bisa dibuka atau ditulis | Cek log dan izin direktori data |
| Server keluar saat start menyebut `AI_n_` | Provider hanya terisi sebagian | Isi nilai yang disebut, atau kosongkan grupnya |
| Job container gagal di **Enforce vulnerability policy** | Base image atau dependency punya celah yang sudah ada perbaikannya | Perbarui digest image atau dependency |
| `/api/health` menjawab 503 | Database utama hilang, rusak, terkunci lama, atau tidak terbaca | Cari log berawalan `health:` dan periksa volume data |

## Batas pemakaian

Permintaan AI dibatasi per pengunjung dan per server per hari UTC (ADR-028). Set `AI_LIMIT_PER_VISITOR`, `AI_LIMIT_PER_DAY`, `CLIENT_IP_HEADER`, `CLIENT_IP_HOPS`, dan `OWNER_KEY` di konfigurasi host. `compose.production.yaml` di repository ini tidak meneruskannya, jadi file Compose di host harus menambahkannya:

```yaml
      AI_LIMIT_PER_VISITOR: ${AI_LIMIT_PER_VISITOR:-}
      AI_LIMIT_PER_DAY: ${AI_LIMIT_PER_DAY:-}
      CLIENT_IP_HEADER: ${CLIENT_IP_HEADER:-}
      CLIENT_IP_HOPS: ${CLIENT_IP_HOPS:-}
      OWNER_KEY: ${OWNER_KEY:-}
```

Tanpa `CLIENT_IP_HEADER`, aplikasi melihat alamat proxy sehingga semua pengunjung berbagi satu batas.

### Membaca alamat pengunjung

Sebut hanya header yang **diset atau ditambahkan** proxy-mu pada tiap request. Header yang sekadar diteruskan bisa diketik pengunjung.

1. Cari tahu apa yang ada di depan aplikasi (CDN, nginx, Apache) dan header mana yang membawa alamat. Dengan Cloudflare di depan, `CF-Connecting-IP` layak hanya bila server menolak koneksi yang melewati Cloudflare. Proxy yang diberi tahu alamat asli bisa mengirim `X-Real-IP`. Untuk `X-Forwarded-For`, set `CLIENT_IP_HOPS` ke jumlah proxy yang menambahkannya; nilai di atas 1 aman hanya bila tidak ada request yang bisa melompati proxy luar.
2. Restart dengan setelan itu dan `OWNER_KEY` acak yang panjang.
3. Buka sebuah lagu, **More tools**, **Daily AI limit**, lalu masukkan key. Alamat yang tampil harus alamat publikmu dan berubah saat berganti jaringan.
4. Coba palsukan dari luar. Jawaban harus tetap menunjukkan alamatmu. Dengan CDN, ulangi juga langsung ke server dengan menambahkan `--resolve <domain>:443:<server ip>`:

   ```sh
   curl -H "X-Owner-Key: $OWNER_KEY" -H "X-Forwarded-For: 203.0.113.9" -H "X-Real-IP: 203.0.113.9" -H "CF-Connecting-IP: 203.0.113.9" https://<domain>/api/limits
   ```

Tanpa key, `GET /api/limits` tetap menyebut header yang dibaca (`client.source`, atau `connection`) dan apakah alamatnya publik (`client.public`). `connection` atau `false` di belakang proxy berarti setelannya salah. Aplikasi tidak mencatat atau menyimpan alamat; proxy punya log sendiri.

Lima key salah dari satu alamat menutup akses pemilik selama satu jam.

## Daftar dan hapus track

Hanya pemilik (ADR-029). Tanpa `OWNER_KEY`, tidak ada yang bisa.

```sh
curl -H "X-Owner-Key: $OWNER_KEY" https://<domain>/api/tracks
curl -X DELETE -H "X-Owner-Key: $OWNER_KEY" https://<domain>/api/tracks/<id>
```

## Koreksi yang disetujui

Koreksi yang disetujui dikirim sebagai contoh untuk terjemahan baris serupa (ADR-023). Retrieval butuh `EMBED_URL` dan `EMBED_MODEL`, diteruskan oleh file Compose di host. Setujui dengan perintah di dalam container:

```sh
docker compose exec app /app/server corrections list
docker compose exec app /app/server corrections approve 12 15
docker compose exec app /app/server corrections approved
docker compose exec app /app/server corrections remove 12
```

`list` menampilkan baris yang terjemahan AI-nya diubah orang. Siapa pun bisa mengedit baris, jadi baca dulu tiap baris. `approve` menyimpan salinan. Bila riwayat tidak tahu bahasa tujuannya, tambahkan `-target id` (atau kode lain). Track yang dihapus tetap menyimpan salinan yang disetujui sampai kamu menghapusnya.

Koreksi disimpan di `translation-logs.sqlite`, yang ikut backup deployment. Setelah memulihkan hanya database utama, periksa `corrections approved`: baris baru bisa memakai ulang ID baris yang dibuat setelah backup.

## Backup dan pemulihan (standalone)

Environment terkelola di-backup oleh runtime deployment, hanya saat deployment atau rollback; pemulihannya manual dan dijelaskan di repository infrastruktur. Untuk standalone, hentikan aplikasi lalu salin:

```sh
docker compose stop app
docker compose cp app:/app/data/db.sqlite ./db-backup.sqlite
docker compose cp app:/app/data/translation-logs.sqlite ./translation-logs-backup.sqlite
docker compose start app
```

Untuk memulihkan, ganti file di volume `app-data` saat aplikasi berhenti dan pastikan user `10001` bisa menulisnya. Prosedur ini tidak diuji CI, jadi coba dulu sebelum mengandalkannya.
