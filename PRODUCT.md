# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Masyarakat umum: siapa pun yang ingin lirik tersinkron berlapis (`.lrc`) untuk sebuah lagu, berisi lirik asli, terjemahan, dan (untuk lagu Jepang) romaji pada tiap baris bertimestamp. Pemakaian khasnya adalah pendengar yang ingin memahami atau ikut menyanyikan lagu berbahasa asing di pemutar musik atau aplikasi karaoke yang membaca LRC. Pengguna datang tanpa akun, di desktop atau ponsel.

## Product Purpose

LRC Translate mengubah judul lagu atau LRC yang sudah ada menjadi file `.lrc` siap export: cari di LRCLIB atau tempel sendiri, terjemahkan dengan AI, tambahkan romaji, periksa dan edit, lalu salin atau unduh.

Keberhasilan adalah keseimbangan cepat dan teliti. Sesi berhasil bila pengguna cepat mendapat `.lrc` yang bisa dipakai, dan tiap baris yang isinya belum dikonfirmasi siapa pun (terjemahan mesin/AI, teks hasil scrape dan align) ditandai jelas sehingga pengguna hanya memeriksa baris itu, bukan seluruh lagu.

## Direction

Terjemahan AI adalah jalur utama. Pengguna membawa lagu dari LRCLIB atau LRC sendiri, dan AI menerjemahkannya secara utuh; mengimpor terjemahan terbitan lewat scraping adalah jalan terakhir untuk pengguna lanjutan.

## Positioning

Satu editor yang mempertahankan timing asli dari LRCLIB dan melapisi terjemahan serta romaji pada timestamp yang sama, dengan asal-usul per baris: tiap baris mencatat apakah terjemahannya dari AI, terjemahan terbitan hasil scrape, atau edit manual (MT hanya pada data lama), dan baris yang belum dikonfirmasi ditandai untuk diperiksa.

## Operating Context

- Alur: halaman cari, lalu halaman editor untuk satu track; export di akhir.
- Sumber data: LRCLIB untuk lirik tersinkron; halaman lirik eksternal (dengan parser khusus `utatime.com`) untuk terjemahan terbitan dan romaji.
- Terjemahan berjalan pada model AI yang dikonfigurasi di server, dicoba berurutan. Pengguna tidak memilih model.
- Hasil dipakai di luar produk, di pemutar musik atau aplikasi karaoke yang memuat `.lrc`; opsi export mengatur apakah terjemahan ditambahkan sebagai baris kedua pada timestamp yang sama dan apakah dibungkus kurung.

## Capabilities and Constraints

- Cari dan impor dari LRCLIB, atau buat track dari LRC yang ditempel atau diunggah; edit lirik asli, terjemahan, romaji, dan timestamp per baris; revert per baris dan reset seluruh track.
- Terjemahkan semua atau sebagian baris, dengan instruksi gaya opsional, retry baris gagal, dan riwayat run singkat. Terjemahan manual dipertahankan.
- Lagu terakhir diingat hanya di browser pengguna.
- Romanisasi lirik Jepang dengan Kagome; romaji resmi/manual tidak pernah ditimpa.
- Impor terjemahan terbitan dari halaman lirik dan cocokkan ke track (posisi, per blok, atau proporsional). Baris impor selalu ditandai untuk diperiksa.
- Salin atau unduh `.lrc`.
- Tanpa akun atau login. Data tersimpan di database SQLite server. Di-self-host sebagai satu container.
- Scraping wajib mematuhi `robots.txt` situs tujuan; URL yang dilarang ditolak.
- Tiap teks UI baru harus ada dalam bahasa Inggris dan Indonesia.
- Harus bekerja baik di ponsel, bukan hanya desktop.

## Brand Commitments

- Nama: "LRC Translate".
- Voice pada copy yang ada polos dan jujur soal ketidakpastian: menjelaskan mengapa sebuah baris perlu diperiksa (alignment tebakan atau terjemahan otomatis), bukan menyiratkan bahwa baris itu salah.
- Istilah yang dipakai: MT, AI, scrape, manual (badge metode terjemahan); Original/Romaji (toggle lirik utama); "needs review" untuk baris belum terkonfirmasi.

## Evidence on Hand

- Tidak ada testimoni, jumlah pengguna, studi kasus pengguna, atau liputan pers. Jangan mengarangnya.
- Konten nyata datang dari LRCLIB saat runtime; tidak ada lagu contoh bawaan di antarmuka.

## Product Principles

1. Jaga timing: timestamp LRC impor adalah tulang punggung; terjemahan dan romaji menempel pada baris, tidak mengubah bentuk lagu.
2. Tunjukkan asal-usul: pengguna selalu bisa tahu dari mana teks sebuah baris dan apakah sudah ada yang mengonfirmasinya.
3. Periksa hanya yang perlu: tandai baris tak pasti sehingga hasil teliti tidak menuntut membaca ulang seluruh lagu.
4. Hormati sumber: patuhi `robots.txt` dan jangan pernah menyajikan hasil scrape atau mesin sebagai terkonfirmasi.
5. Terbuka secara default: tanpa akun, bisa dipakai di perangkat apa pun, dalam bahasa Inggris atau Indonesia.

## Accessibility & Inclusion

- Antarmuka dwibahasa (Inggris, Indonesia) wajib untuk semua UI.
- Pemakaian di ponsel adalah kebutuhan utama.
- Level WCAG formal belum ditetapkan; ini keputusan terbuka.
