# Keputusan teknis

Satu catatan per keputusan (ADR: architecture decision record). Nomornya permanen karena dirujuk oleh komentar kode. Bila keputusan berubah, tambahkan catatan baru dan tandai yang lama **Digantikan oleh ADR-NNN**. Memperbaiki redaksi atau link boleh.

Format catatan baru: judul `## ADR-NNN: ...`, lalu **Status** (dengan bulan), **Konteks**, **Keputusan**, dan **Konsekuensi**, ditambah satu baris di tabel [Bukti](#bukti).

## ADR-001: Backend Go dan frontend React terpisah

**Status:** Diterima, 2026-08

**Konteks:** Aplikasi butuh editor baris yang kaya serta akses server ke database, kamus, dan layanan luar.

**Keputusan:** Go dengan Gin untuk backend, React dengan TypeScript untuk frontend, dua project dalam satu repository. Tipe API ditulis tangan di kedua sisi.

**Konsekuensi:** Tiap sisi memakai tooling sendiri dan production tetap satu container. Mengubah response berarti mengedit `httpapi/dto.go` dan `api/types.ts`; tidak ada yang memeriksa kecocokannya. Bila sering meleset, buat tipe dari file OpenAPI.

## ADR-002: SQLite yang tetap portabel

**Status:** Diterima, 2026-08

**Konteks:** Satu instance kecil tidak butuh database server, tetapi pindah nanti jangan sampai berarti menulis ulang. Mesin development tidak punya C compiler.

**Keputusan:** SQLite lewat GORM dengan driver pure Go `glebarez/sqlite`. ID track adalah UUID buatan aplikasi. Model memakai tipe Go biasa dan query menghindari fitur khusus SQLite.

**Konsekuensi:** Build tanpa cgo dan backup cukup satu file. Pindah ke PostgreSQL atau MySQL butuh driver baru di `db.go` dan migrasi data, tetapi sebagian besar query tetap.

## ADR-003: Romanisasi di server, sumber yang lebih baik diutamakan

**Status:** Diterima, 2026-08; diperluas 2026-12. ADR-022 mengganti `gojp/kana`.

**Konteks:** Romanisasi butuh kamus Jepang besar. Romaji utatime.com umumnya lebih akurat daripada hasil otomatis.

**Keputusan:** Kagome memberi bacaan dan `gojp/kana` mengubahnya ke romaji, dengan kamus tertanam di server. Romaji dari scrape dan manual tidak pernah diganti hasil otomatis.

**Konsekuensi:** Browser tetap ringan dan tidak ada unduhan saat runtime. Binary server lebih besar dan memuat kamus saat start.

**Perluasan, romaji AI:** Kamus tidak bisa tahu cara sebuah kata dinyanyikan, jadi pengguna juga bisa meminta AI, yang membaca seluruh lagu dalam satu permintaan dan mengikuti ejaan ADR-022. Romaji otomatis tetap default. Jawaban hanya dipakai bila berisi satu baris romaji untuk tiap baris lirik, dan tidak mengganti romaji scrape atau manual. Berjalan di latar belakang seperti terjemahan (ADR-021). Biayanya satu permintaan AI, lirik dikirim ke provider, dan menjalankan romanisasi otomatis lagi menimpa hasil AI.

## ADR-004: File LRC dibuat di browser

**Status:** Diterima, 2026-08

**Konteks:** Sebagian pengguna hanya ingin lirik tersinkron asli, segera.

**Keputusan:** Copy dan Download memformat state editor di client. Tidak ada endpoint export.

**Konsekuensi:** Export instan dan sama dengan layar. Formatnya diimplementasikan di `lrcFormat.ts` dan paket Go `lrc`, jadi keduanya harus sejalan.

## ADR-005: Scrape hanya halaman yang diminta pengguna

**Status:** Diterima, 2026-08

**Konteks:** Rencana awal meng-crawl satu situs lirik. Kandidatnya melarang bot di `robots.txt` atau memblokir akses otomatis.

**Keputusan:** Ambil hanya halaman yang diberikan pengguna, atau satu hasil utatime.com terbaik untuk track yang terbuka. Identifikasi bot secara jujur dan periksa `robots.txt` dulu. `robots.txt` yang tidak ada atau tidak terjangkau dianggap mengizinkan; larangan eksplisit bersifat final.

**Konsekuensi:** Halaman apa pun yang terbaca bisa dipakai dan kebijakan situs dihormati. Ekstraksi generik kurang presisi dibanding parser khusus.

## ADR-006: Alignment adalah tebakan dan selalu perlu diperiksa

**Status:** Diterima, 2026-08

**Konteks:** Terjemahan terbitan menggabung dan memecah baris. Pada satu lagu nyata 61 baris, sekitar 30 baris berpasangan salah, dan sebagian besar tetap terbaca masuk akal (angka dari catatan lama). Menghitung baris tidak bisa mendeteksinya tanpa melihat makna.

**Keputusan:** Pertahankan strategi posisi yang sederhana dan tandai semua baris hasil align. Alignment berbasis kemiripan terjemahan mesin dipertimbangkan lalu ditunda.

**Konsekuensi:** Kode tetap kecil dan bisa dites, tetapi pengguna harus memeriksa lagu hasil align baris demi baris.

## ADR-007: Pilih satu provider terjemahan saat start

**Status:** Digantikan oleh ADR-015.

**Konteks:** LLM menghasilkan lirik lebih natural daripada LibreTranslate. LLM lokal tanpa kuota, Gemini berkuota, dan LibreTranslate selalu bisa di-self-host.

**Keputusan:** Pakai provider pertama yang terkonfigurasi dengan urutan LLM lokal, Gemini, LibreTranslate. `TRANSLATE_PROVIDER` mengganti urutan. Provider yang gagal tidak diganti otomatis.

**Konsekuensi:** Hasil satu lagu berasal dari satu mesin dan perilakunya bisa ditebak. Pulih dari gangguan atau kuota habis berarti mengubah setelan dan restart.

## ADR-008: Scraping adalah jalan terakhir

**Status:** Diterima, 2026-08

**Konteks:** Alat review dibuat untuk menutupi kesalahan alignment: chip baris scrape di sekitarnya dan terjemahan referensi AI per baris. Keduanya menambah kerumitan pada jalur yang sebaiknya dihindari.

**Keputusan:** Arahkan pengguna ke Translate dulu dan beri label scraping sebagai jalan terakhir. Nonaktifkan alat review dan route AI reference, tetapi simpan kodenya.

**Konsekuensi:** Editor lebih sederhana. Kode nonaktif tetap harus bisa dikompilasi dan mudah dikira aktif, jadi tiap tempat menyebut bahwa ia nonaktif dan menunjuk ke sini. Untuk mengaktifkan lagi: pulihkan route di `router.go`, mutation dan tombol di `EditorPage.tsx`, serta import, handler, dan pemakaian di `LineRow.tsx`.

## ADR-009: Satu lagu dalam satu permintaan

**Status:** Diterima, 2026-08

**Konteks:** Satu permintaan per baris lambat pada model reasoning lokal, yang membayar biaya berpikir tiap kali. Kata ganti dan frasa berulang juga tidak konsisten karena model tidak melihat baris lain.

**Keputusan:** Kirim semua baris berbahasa sumber sama sekaligus dan wajibkan JSON array dengan satu entri per baris. Jumlah lain ditolak. Cache per baris tidak berlaku lagi dan diputus, bukan dirancang ulang.

**Konsekuensi:** Terjemahan lebih konsisten dan lagu panjang butuh satu permintaan panjang. Kegagalan berdampak ke seluruh kelompok. Mengulang terjemahan memanggil provider lagi.

## ADR-010: Lirik informal tetapi ditulis baku

**Status:** Diterima, 2026-08

**Konteks:** Meminta lirik informal menghasilkan gaya chat seperti "udah" dan "gak".

**Keputusan:** Pisahkan aturan sapaan dan ejaan: sapa pendengar secara informal ("aku", "kamu") tetapi pakai ejaan dan kosakata baku. Kedua provider LLM memakai prompt yang sama.

**Konsekuensi:** Hasil terbaca seperti lirik terbitan. Perubahan prompt memengaruhi semua provider dan perlu dicoba pada lagu nyata.

## ADR-011: Hasil mesin belum terkonfirmasi sampai manusia menyatakannya

**Status:** Diterima, 2026-08; diperluas 2026-12

**Konteks:** Terjemahan mesin terlihat sudah jadi. Tanda hanya bisa dihapus dengan mengedit, yang sekaligus menghapus asal teks.

**Keputusan:** Tandai tiap baris hasil terjemahan, align, atau revert. Pengguna bisa mengonfirmasi baris apa adanya, yang menghapus tanda dan mempertahankan sumbernya.

**Konsekuensi:** Reviewer fokus pada baris bertanda dan asal teks tetap jujur. Lagu yang baru diterjemahkan seluruhnya bertanda.

## ADR-012: Retry singkat, beri waktu model lokal

**Status:** Diterima, 2026-08. Batas waktu kemudian diatur ADR-021.

**Konteks:** Menunggu satu menit penuh tidak menolong saat Gemini terus mengembalikan rate limit; kemungkinan penyebabnya kuota harian. Model reasoning lokal sebaliknya: lambat tetapi masih bekerja.

**Keputusan:** Retry singkat, total sekitar tujuh detik untuk Gemini. Beri LLM lokal sampai 15 menit per lagu dan anggaran token besar, sambil menampilkan waktu berjalan dan nama model.

**Konsekuensi:** Masalah kuota cepat terlihat. Model lokal yang macet bisa menahan permintaan lama.

## ADR-013: Di ponsel hanya navigator review yang di-pin

**Status:** Digantikan oleh ADR-025.

**Konteks:** Toolbar editor membungkus menjadi beberapa baris di layar sempit dan menutupi banyak ruang, terutama saat keyboard terbuka.

**Keputusan:** Pin toolbar penuh mulai breakpoint `sm`. Di bawahnya hanya navigator review satu baris.

**Konsekuensi:** Lirik tetap terlihat tanpa menu tambahan. Aksi lain dicapai dengan scroll ke atas.

## ADR-014: Dokumentasi hidup dan kecil

**Status:** Diterima, 2026-12. Pada 2027-01 indeks dokumen pindah ke [README](../README.md) dan nama file mengikuti satu standar.

**Konteks:** Catatan bertanggal per sesi saling mengulang, menjadi basi, dan menyembunyikan kondisi sekarang.

**Keputusan:** Pertahankan set dokumen tetap tanpa tanggal, masing-masing menjawab satu pertanyaan.

**Konsekuensi:** Satu tempat untuk dibaca dan diperbarui. Detail per sesi hanya ada di riwayat Git dan pull request.

## ADR-015: Terjemahkan hanya dengan AI, fallback antar provider AI

**Status:** Diterima, 2026-12. ADR-018 mengganti urutan provider dan setelannya.

**Konteks:** LibreTranslate berat untuk server dan hasilnya harfiah, tidak cocok untuk lirik. AI adalah arah produk. LLM lokal bisa offline, yang saat itu membuat semua terjemahan gagal sampai setelan diubah.

**Keputusan:** Hapus LibreTranslate. Pakai provider AI dengan urutan LLM lokal lalu Gemini, dan coba berikutnya saat gagal. `TRANSLATE_PROVIDER` masih bisa memaksa satu provider. Scraping tetap sebagai opsi lanjutan (ADR-008).

**Konsekuensi:** Server butuh jauh lebih sedikit memori dan CPU, dan gangguan satu provider bisa dilewati. Terjemahan tidak bisa tanpa provider AI. Baris satu lagu bisa berasal dari model berbeda antar run, dan lirik bisa dikirim ke Gemini saat LLM lokal gagal.

## ADR-016: Hasil terjemahan untuk pengguna, detail error tetap di server

**Status:** Diterima, 2026-12

**Konteks:** Tidak ada yang bisa tahu setelahnya apakah terjemahan AI berhasil. Error mentah provider bisa berisi alamat server privat, dan tanpa akun, apa pun yang dikembalikan API bersifat publik.

**Keputusan:** Simpan riwayat pendek per track berisi hasil, model, durasi, dan kode alasan seperti `unavailable` atau `rate_limited`. Detail teknis hanya ke log server: error jaringan, status HTTP, dan kode error pendek provider. Lirik dan key tidak pernah masuk log, sehingga body response tidak dilog dan query database dilog tanpa nilainya.

**Konsekuensi:** Pengguna mendapat alasan jelas dalam bahasanya tanpa membuka server. Mendiagnosis kegagalan tak biasa tetap butuh log server.

## ADR-017: Batasi satu permintaan terjemahan secara keseluruhan

**Status:** Digantikan oleh ADR-021.

**Konteks:** LLM lokal bisa butuh 15 menit per lagu dan me-retry jawaban buruk, dan lagu dua bahasa dikirim dua kali. Production berada di belakang Cloudflare, yang memutus request setelah 125 detik, dan nginx mengizinkan 300. Request yang terputus begitu tidak menampilkan alasan dan tidak pernah sampai ke fallback.

**Keputusan:** Beri satu request terjemahan total 110 detik, mencakup semua retry, provider, dan kelompok bahasa. Provider yang punya cadangan mendapat bagian sama dari sisa waktu; yang terakhir mendapat semuanya. Saat waktu habis, laporkan `timeout` dan catat run. `TRANSLATE_TIMEOUT` menaikkan batas bila tidak ada yang memutus lebih cepat. Default harus cocok untuk production, yang file Compose-nya tidak meneruskan variabel itu.

**Konsekuensi:** Pengguna mendapat jawaban dan alasan, bukan error gateway. Dengan dua provider, yang pertama punya sekitar 55 detik, jadi model lokal lambat sering berakhir di Gemini. Lagu sangat panjang bisa timeout; retry hanya mengirim baris gagal. Menghapus batas butuh terjemahan di latar belakang.

## ADR-018: Satu daftar berurutan provider OpenAI-compatible

**Status:** Diterima, 2026-12

**Konteks:** Aplikasi punya satu slot "local LLM" dan satu untuk Gemini. Slot lokal sudah memakai format OpenAI-compatible sehingga bisa menjangkau gateway seperti OmniRoute, tetapi LLM lokal yang sebenarnya jadi tidak punya tempat dan namanya salah. Gemini menawarkan format yang sama.

**Keputusan:** Konfigurasikan provider sebagai entri bernomor, masing-masing dengan URL, key, dan daftar model berurutan. Coba model satu provider dulu, lalu provider berikutnya. Lewati model sisanya bila provider tidak terjangkau atau menolak key. Sebut semuanya "AI providers". Entri pertama yang dimaksud pemilik adalah OmniRoute. Variabel bernomor dipilih ketimbang setelan JSON atau nama bebas karena mudah diedit dan bisa didaftar eksplisit di file Compose.

**Konsekuensi:** Server kompatibel apa pun bekerja tanpa kode baru, dan satu client menggantikan dua. Semua model berbagi satu batas waktu, jadi model lambat di daftar panjang mendapat waktu lebih sedikit. Hanya model terakhir yang di-retry. 404 atau 403 dihitung sebagai masalah model. Setelan `LOCAL_LLM_*` dan `GEMINI_*` masih berlaku bila tidak ada `AI_n_*`, sehingga server lama tetap jalan setelah upgrade. Lirik bisa dikirim ke tiap provider. Fitur khusus provider tidak tersedia. Model yang menolak `temperature` diminta ulang tanpanya dan tidak diberi lagi sampai server restart.

## ADR-019: Rombak layout, pertahankan identitas

**Status:** Diterima, 2026-12. Diwujudkan sebagai arah "booklet lirik" di [DESIGN.md](../DESIGN.md).

**Konteks:** Putaran antarmuka pertama memperbaiki aksesibilitas dan mobile tetapi sengaja mempertahankan tampilan, sehingga terasa sama seperti awal. Pemilik ingin perubahan terlihat yang tetap dikenali.

**Keputusan:** Ubah layout, hierarki, dan komponen; pertahankan nama, dasar plum gelap, aksen rose dan peach, dan typeface. Setujui mockup sebelum menulis kode, lalu catat di `DESIGN.md`.

**Konsekuensi:** Perubahan terasa tanpa membuat brand baru. Persetujuan menambah satu langkah tetapi menghindari redesign yang terlalu halus atau terlalu berbeda.

## ADR-020: Riwayat terjemahan di file SQLite sendiri

**Status:** Diterima, 2026-12

**Konteks:** Deployment production membuat fingerprint skema database utama dan menolak rilis yang mengubahnya agar rollback aman. Riwayat dari ADR-016 hanyalah data pelengkap.

**Keputusan:** Simpan di `translation-logs.sqlite` di direktori yang sama. File yang tidak bisa dibuka atau ditulis hanya dicatat di log.

**Konsekuensi:** Skema utama tidak berubah, jadi deployment dan rollback berjalan seperti biasa. Backup deployment menyalin kedua file, tetapi rollback tidak memulihkan keduanya. Menghapus track hanya membersihkan riwayatnya secara best-effort. Satu tes gagal bila skema utama berubah.

## ADR-021: Terjemahkan di latar belakang

**Status:** Diterima, 2026-12. Menggantikan ADR-017.

**Konteks:** Menerjemahkan di dalam satu request web mengikatnya pada batas proxy terpendek, 125 detik di production. Model cadangan mendapat waktu terlalu sedikit dan menutup halaman menghentikan pekerjaan.

**Keputusan:** Mulai terjemahan, jawab segera, dan biarkan editor menanyakan progres tiap dua detik. Satu terjemahan boleh total sepuluh menit; tiap model mendapat bagian sama dari sisa waktu dan yang terakhir mendapat semuanya. Satu terjemahan per track dan empat bersamaan di server. Simpan run di memori sampai satu jam.

**Konsekuensi:** Batas proxy tidak lagi berpengaruh dan pengguna bisa pergi lalu kembali. Progres hilang saat server restart, termasuk tiap deployment; terjemahan yang sudah tersimpan tetap ada. Masih bergantung pada satu proses server.

## ADR-022: Romaji ditulis seperti dinyanyikan

**Status:** Diterima, 2026-12

**Konteks:** Romaji dipakai untuk bernyanyi. Hasil otomatis mencampur sistem ejaan, menulis partikel menurut ejaan bukan ucapan, dan memisahkan akhiran kata kerja.

**Keputusan:** Pakai Hepburn (`shi`, `fu`, `ja`). Partikel mengikuti ucapan: `wa`, `e`, `o`. Vokal panjang ditulis seperti kana (`toukyou`, `nyuusu`) tanpa macron atau tanda hubung, ん ditulis `n'` sebelum vokal atau `y`. Akhiran kata kerja digabung dengan kata kerjanya, dan ば pengandaian mengakhiri kata. Tabel sendiri menggantikan `gojp/kana`; Kagome tetap (ADR-003).

**Konsekuensi:** Satu dependency berkurang dan satu tabel perlu dirawat. Romaji hasil scrape bisa memakai konvensi lain sehingga satu lagu bisa campur. Bacaan masih bisa salah. Romaji tersimpan baru berubah bila Romanize dijalankan lagi.

## ADR-023: Retrieval hanya memakai koreksi yang disetujui pemilik

**Status:** Diterima, 2026-12

**Konteks:** Koreksi menunjukkan pilihan kata yang disukai pemilik, tetapi tanpa akun siapa pun bisa mengedit baris.

**Keputusan:** Hanya koreksi yang disetujui pemilik di server yang dipakai sebagai contoh. Embedding berasal dari provider OpenAI-compatible dengan setelan opsional sendiri; tanpanya retrieval mati. Vektor disimpan di SQLite bersama nama model pembuatnya dan vektor beda model tidak dibandingkan.

**Konsekuensi:** Pengunjung tidak bisa memengaruhi terjemahan orang lain. Persetujuan manual membuat contoh bertambah lambat. Lirik juga dikirim ke provider embedding, dan mengganti modelnya berarti membuat vektor ulang.

**Detail:** Menyetujui menyalin teks ke file database kedua yang ikut di-backup. Server membuat embedding saat terjemahan pertama kali membutuhkannya. Maksimum lima contoh, hanya untuk pasangan bahasa yang sama dan di atas ambang kemiripan. Aplikasi hanya membedakan bahasa Jepang, jadi lirik lain berbagi bahasa sumber `auto`. Baris lagu evaluasi tidak pernah dipakai.

## ADR-024: Pemantauan AI bersifat publik dan hanya total

**Status:** Diterima, 2026-12

**Konteks:** Angkanya perlu mudah ditunjukkan ke orang lain, dan aplikasi tidak punya login.

**Keputusan:** Satu halaman baca-saja berisi total per model dan periode. Permintaan yang ditolak batas harian (ADR-028) tidak pernah terkirim, jadi tidak dihitung dan tidak disebut kegagalan model. Tidak pernah memuat judul, ID atau link track, lirik, instruksi pengguna, alamat server, key, atau pesan error mentah.

**Konsekuensi:** Siapa pun bisa melihat pemakaian dan biaya. Masalah pada satu lagu tetap butuh riwayat lagu itu atau log server.

**Detail:** Total disimpan per model dan hari UTC di file database kedua, terpisah dari riwayat. Hitungan dimulai sejak rilis yang menambahkan halaman. Satu request adalah satu pekerjaan yang diberikan ke satu model. Token dan biaya hanya dihitung bila server melaporkannya untuk semua jawaban; biaya 0 dianggap tidak diketahui karena gateway melaporkannya untuk model langganan. Model adalah ID yang diminta aplikasi. Total ikut backup deployment.

## ADR-025: Bar bawah satu baris di ponsel

**Status:** Diterima, 2026-12. Menggantikan ADR-013.

**Konteks:** ADR-013 menggambarkan toolbar yang sudah dihapus redesign (ADR-019). Bar bawah masih menutupi banyak layar ponsel: setelan terjemahan terbuka untuk tiap lagu baru dan pesan hasil punya baris sendiri.

**Keputusan:** Pin aksi export di atas dan satu bar di bawah pada semua ukuran layar. Bar bawah satu baris: jumlah belum diperiksa dengan panahnya, dan Translate. Setelan terjemahan tertutup sampai Translate ditekan. Progres dan hasil sukses sementara menggantikan hitungan. Terjemahan yang terblokir atau gagal mendapat baris tambahan berisi alasannya.

**Konsekuensi:** Lirik tetap terlihat. Menerjemahkan lagu baru butuh satu tap lagi dan pesan sukses bisa terlewat, walau riwayat menyimpannya.

## ADR-026: AI reviewer hanya menandai baris

**Status:** Diterima, 2026-12

**Konteks:** Lagu hasil terjemahan seluruhnya belum diperiksa (ADR-011), jadi kesalahan nyata terlihat sama dengan baris lain. Putaran model kedua bisa menunjuk yang mencurigakan, tetapi ia juga kadang salah.

**Keputusan:** Setelah terjemahan, satu permintaan lagi membaca asli dan hasil, lalu menyebut baris meragukan dengan alasan singkat dalam bahasa tujuan. Ia tidak mengubah teks dan tidak menandai baris sebagai sudah diperiksa. Berjalan setelah terjemahan dilaporkan, dengan batas sendiri empat sekaligus, dan kegagalannya tidak memengaruhi apa pun. Keraguan disimpan di file database kedua, terikat pada teks yang diperiksa sehingga hilang saat baris berubah. Akhir tiap pemeriksaan disimpan bersama run di riwayat; yang tidak sempat mulai atau terputus restart dihitung tidak berjalan, dan yang dihentikan batas harian menyebutkannya.

**Konsekuensi:** Reviewer mulai dari baris paling berisiko. Tiap terjemahan memakai satu permintaan lagi dan mengirim lirik ulang. Baris tanpa keraguan belum tentu benar. Skema utama tidak berubah (ADR-020).

## ADR-027: Asisten revisi mengusulkan, manusia menyimpan

**Status:** Diterima, 2026-12

**Konteks:** Catatan gaya hanya berlaku saat lagu diterjemahkan lagi, yang mengganti semua baris. Pengguna ingin mengubah sebagian terjemahan jadi dengan mengatakan keinginannya.

**Keputusan:** Panel di editor menerima satu permintaan. Model mendapat tiga tool: baca baris, cari baris, dan usulkan perubahan. Tidak ada tool untuk menyimpan. Dibatasi delapan giliran, 60.000 token, dan batas waktu terjemahan. Berjalan di latar belakang (ADR-021) dan usulan disimpan di memori. Usulan tersimpan hanya saat pengguna menerima baris itu, dan hanya bila baris masih seperti yang dibaca model. Baris yang diterima dianggap sudah diperiksa dan disimpan sebagai `ai`, kecuali baris tulisan tangan tetap `manual` agar tidak ditimpa terjemahan ulang.

**Konsekuensi:** Tidak ada perubahan mengejutkan dan edit yang dibuat sementara itu menang. Baris `manual` bisa berisi kata-kata usulan AI: editor tetap menyebutnya diedit tangan, Revert memulihkan saran sebelum edit tangan pertama, dan `server corrections list` bisa menampilkannya sebagai koreksi untuk dinilai pemilik. Butuh model dengan tool calling; model yang tidak memakai tool dihitung gagal dan berikutnya dicoba. `go run ./cmd/eval -tools` memeriksa model yang terkonfigurasi. Usulan hilang saat server restart. Satu permintaan memakan beberapa permintaan AI yang masing-masing dihitung ke batas harian (ADR-028); bila batas tercapai di tengah jalan, usulan yang ada tetap dan ditandai terpotong.

## ADR-028: Batasi permintaan AI di titik pengirimannya

**Status:** Diterima, 2026-12

**Konteks:** Siapa pun bisa membuka aplikasi dan memulai pekerjaan AI, dan satu klik bisa berarti banyak permintaan: retry, model cadangan, dan reviewer. Tidak ada akun, dan proxy di depan production bukan bagian repository ini.

**Keputusan:** Hitung tiap permintaan saat keluar, di HTTP transport client AI, terhadap 60 per pengunjung dan 300 per server per hari UTC. Permintaan ke server yang tidak pernah terjangkau dikembalikan. Memulai aksi ditolak bila sisa habis; run yang mencapai batas di tengah berhenti di situ. Hitungan hidup di memori dan ditulis ke file database kedua; bila file tidak bisa dibuka, hitungan tidak bertahan setelah restart. Pengunjung dibedakan berdasarkan alamat, dibaca dari satu header yang dikonfigurasi atau dari koneksi, dan hanya disimpan sebagai hash berkunci secret hari itu; hari sebelumnya dihapus. Alamat dalam satu `/64` IPv6 dihitung satu. Owner key opsional di header request hanya mengangkat batas per pengunjung.

**Konsekuensi:** Retry dan fallback tidak bisa melewati batas, dan fitur AI baru otomatis terhitung selama menyebut siapa yang membayar. Tanpa setelan header, semua di belakang proxy berbagi satu batas. Orang yang bisa membaca file bisa menghitung alamat hari ini dari secret di sampingnya. Orang dalam satu jaringan bisa berbagi batas, dan banyak alamat tetap bisa menghabiskan batas server. Backup deployment menyertakan hitungan tanpa secret, jadi memulihkannya pada hari yang sama mengembalikan total server lama dan memulai semua pengunjung dari nol. Bergantung pada satu proses server; skema utama tidak berubah (ADR-020).

## ADR-029: Hanya pemilik yang mendaftar dan menghapus track

**Status:** Diterima, 2026-12

**Konteks:** Aplikasi tanpa akun dan track dicapai lewat link-nya. Frontend tidak mendaftar atau menghapus track, jadi tidak ada yang perlu melakukannya selain pemilik.

**Keputusan:** `GET /api/tracks` dan `DELETE /api/tracks/:id` butuh owner key dari ADR-028, dengan pemeriksaan dan batas key salah yang sama. Tanpa key di server, keduanya tertutup. Membaca, mengedit, dan export lewat link tetap terbuka.

**Konsekuensi:** Pengunjung hanya melihat track yang link-nya ia punya. Siapa pun dengan link tetap bisa mengeditnya. Pemilik mendaftar dan menghapus dengan alat seperti `curl`. Smoke test deployment yang dulu membaca daftar track kini mengandalkan `/api/health`, yang membaca database utama tanpa key.

## ADR-030: Hanya ambil halaman web publik

**Status:** Diterima, 2026-12

**Konteks:** Server mengambil link yang diberikan pengunjung. Ia berjalan di samping layanan lain dan punya memori 512 MB.

**Keputusan:** Hanya terhubung ke alamat publik pada port 80 dan 443, diperiksa saat koneksi dibuat sehingga mencakup semua nama dan redirect. Proxy dari environment tidak dipakai. Link harus `http` atau `https` tanpa nama user, maksimum lima redirect, dan `robots.txt` diperiksa untuk tiap alamat. Halaman dibaca sampai 3 MB, `robots.txt` 500 KB, teks hasil ekstraksi 256 KB, dan satu impor paling lama 30 detik. Koneksi gagal memberi pengguna satu pesan umum; alasannya masuk log server.

**Konsekuensi:** Halaman lirik publik tetap bisa. Halaman di jaringan lokal, di port lain, atau hanya lewat proxy tidak bisa diimpor.

## ADR-031: Timestamp menentukan waktu baris

**Status:** Diterima, 2026-12

**Konteks:** Baris menyimpan timestamp sebagai teks dan milidetik. Edit hanya mengubah teks, sehingga export diurutkan dengan waktu lama, dan teks apa pun diterima.

**Keputusan:** Timestamp adalah nilai yang dilihat, diedit, dan di-export, jadi ia yang menentukan. Server menerima `mm:ss` dengan sampai tiga desimal, dengan atau tanpa kurung, menyimpannya sebagai `[mm:ss.xx]`, dan menurunkan `time_ms` darinya. Request tidak bisa menyetel waktu langsung. Saat start, server menulis ulang baris tersimpan yang berbeda tanpa mengubah waktu edit terakhirnya. Timestamp yang tidak terbaca dibiarkan dan hanya jumlahnya yang dilog.

**Konsekuensi:** Urutan export mengikuti edit dan kedua nilai tidak bisa melenceng. Waktu disimpan sampai seperseratus detik, juga saat impor. Perbaikan tidak butuh perubahan skema (ADR-020), aman diulang, dan memakan satu pembacaan semua baris saat start. Editor mempertahankan urutan baris lagu; hanya export yang diurutkan.

## Bukti

| ADR | Commit dan kode |
|---|---|
| 001 | `b50024a`, `59f1f3b`; `httpapi/dto.go`, `api/types.ts` |
| 002 | `1a193c7`; `db/db.go`, `db/models.go` |
| 003 | `6d41556`, `3e73d82`; `internal/romanize`, `romanize_ai_handler.go` |
| 004 | `524b03a`; `utils/lrcFormat.ts` |
| 005 | `131bb84`; `internal/scrape/scrape.go` |
| 006 | `bc99960`; `internal/align` |
| 007 | `b6732ed`, `8c4158c` |
| 008 | `cff0959`; `httpapi/router.go` |
| 009 | `9d1d260`; `llmprompt/prompt.go` |
| 010 | `2a0184e`; `llmprompt/prompt.go` |
| 011 | `304a67a`, `8400e55`; `update_line_test.go` |
| 012 | `bc99960`, `8c4158c`; `internal/gemini/client.go` |
| 013 | `8400e55` |
| 014 | `19fb043` |
| 015 | `19fb043`; `cmd/server/main.go` |
| 016 | `19fb043`; `translation_log_handler.go`, `internal/llmerr` |
| 017 | `19fb043` |
| 018 | `6f4a9df`; `config/ai.go` |
| 019 | `437ba7a`; `DESIGN.md` |
| 020 | `19fb043`; `db/db.go`, `db/db_test.go` |
| 021 | `6f4a9df`; `httpapi/translate_run.go` |
| 022 | `7522d35`; `romanize/kana.go` |
| 023 | `17fdb0b`; `internal/retrieval`, `cmd/server/corrections.go` |
| 024 | `51dd38a`; `httpapi/usage.go` |
| 025 | `c628bcc`; `TranslatePanel.tsx` |
| 026 | `5031bff`; `httpapi/review.go` |
| 027 | `9e09fc0`; `internal/revise` |
| 028 | `614bcd0`; `internal/quota` |
| 029 | `698f5bc`; `track_admin_test.go` |
| 030 | `1e90114`; `scrape/fetch.go` |
| 031 | `34720a9`; `db/repair.go` |
