# Rencana Perbaikan UI (2026-12-10)

> Rencana perbaikan UI yang sudah ada, **bukan redesign**. Identitas visual sekarang (tema gelap, palet OKLCH di [index.css](../../frontend/src/index.css), glow rose/peach, Inter + JetBrains Mono, Motion) dipertahankan. Acuan produk: [PRODUCT.md](../../PRODUCT.md).
>
> Dasar temuan: review statis kode di `frontend/src` (halaman Search, Editor, dan komponennya). Belum ada pemeriksaan visual di browser atau perangkat nyata. Fase 0 memverifikasi temuan itu sebelum ada perubahan.

## Status (2026-12-10)

Fase 0-4 sudah dikerjakan di branch `feat/ui-refinement`. Keputusan yang diambil saat implementasi:

- **B1** diperbaiki. Glow dan gradien logo kembali ke peach; teks `warning-400` kembali berwarna.
- **R1:** `PUT /tracks/:id/lines/:lineId` menerima `"needs_review": false`. Metode baris (MT/AI/scrape) tidak berubah. Tes: [update_line_test.go](../../backend/internal/httpapi/update_line_test.go). Tanpa "batalkan" dan tanpa "tandai semua" (keputusan terbuka 2 dijawab: belum perlu).
- **R2:** komponen [ReviewNavigator.tsx](../../frontend/src/components/ReviewNavigator.tsx) loncat ke baris berikutnya/sebelumnya dan memfokuskan barisnya tanpa membuka keyboard.
- **M2:** bukan menu atau bottom sheet. Di bawah `sm`, toolbar tidak lagi sticky; yang sticky hanya ReviewNavigator satu baris. Di `sm` ke atas toolbar tetap sticky dan navigator ada di dalamnya. Ini menjawab keputusan terbuka 3 dengan perubahan paling kecil.
- **M1/M3:** aturan global di [index.css](../../frontend/src/index.css): field minimal 16px dan utility `tap` (target 44px), keduanya hanya untuk `pointer: coarse`. Desktop tidak berubah.
- **A3:** `:focus-visible` global di `@layer base`, dan ring fokus input dinaikkan dari 15% ke 40%.
- **Kontras:** `neutral-500` dinaikkan dari L 0.55 ke 0.60 (sekitar 4.0:1 jadi 5.0:1 di atas `neutral-950`). Placeholder dipindah dari `neutral-600` ke `neutral-500`.
- **Tambahan:** ikon search ternyata tertutup lapisan blur input sejak awal; diperbaiki dengan `z-10`.
- **A6:** `ApiError` membawa status HTTP; [errorMessage.ts](../../frontend/src/utils/errorMessage.ts) memetakan error jaringan, 404, dan 5xx ke teks i18n. Pesan 4xx dari backend tetap ditampilkan apa adanya karena sudah spesifik.

Belum diverifikasi: perilaku di iOS Safari asli (zoom, target sentuh) dan pembaca layar. Screenshot hanya diambil di viewport 375px dan 1280px di browser desktop.

## Tujuan

Sesuai prinsip di PRODUCT.md:

1. **Review hanya baris yang perlu.** Pengguna bisa menemukan, mengecek, dan menyelesaikan baris yang ditandai tanpa membaca ulang seluruh lagu.
2. **Mobile kelas satu.** Editor nyaman dipakai di ponsel: tidak ada zoom otomatis, target sentuh cukup besar, toolbar tidak memakan layar.
3. **Aksesibel dan dwibahasa.** Semua kontrol punya nama yang terbaca screen reader, fokus terlihat, motion menghormati `prefers-reduced-motion`, dan semua teks baru tersedia di EN dan ID.

Di luar lingkup: palet atau arah visual baru, fitur baru di luar alur review, dan mengaktifkan lagi `ScrapeReference` atau "Bandingkan dengan AI" (keputusan KISS 2026-08-26 tetap berlaku).

## Temuan

### Bug

| # | Temuan | Lokasi | Dampak |
|---|---|---|---|
| B1 | `--color-secondary-400` didefinisikan dua kali; yang kedua (hue 80) seharusnya `--color-warning-400`. | [index.css:94](../../frontend/src/index.css#L94) | `warning-400` tidak ada, jadi `text-warning-400` di [RomanizeButton.tsx:80](../../frontend/src/components/RomanizeButton.tsx#L80), [SongCandidateList.tsx:79](../../frontend/src/components/SongCandidateList.tsx#L79), dan [EditorPage.tsx:232](../../frontend/src/pages/EditorPage.tsx#L232) tidak menghasilkan warna. Selain itu `secondary-400` (glow body, gradien logo) jadi kuning brass, bukan peach. |

### Alur review (masalah UX terbesar)

| # | Temuan | Lokasi |
|---|---|---|
| R1 | Tanda "perlu dicek" hanya hilang kalau terjemahan **diedit**. Baris yang sudah benar tidak bisa dikonfirmasi apa adanya. Kalau pengguna mengetik ulang teks yang sama, metode berubah jadi `manual` dan asal terjemahannya (MT/AI/scrape) hilang. | [tracks_handler.go:193-209](../../backend/internal/httpapi/tracks_handler.go#L193-L209) |
| R2 | Tidak ada cara loncat ke baris berikutnya yang perlu dicek. Di lagu 60+ baris, pengguna harus scroll dan mencari border kuning. | [EditorPage.tsx](../../frontend/src/pages/EditorPage.tsx) |
| R3 | Banner "needs review" berupa satu paragraf panjang (4 kalimat) dan tidak menunjukkan progres. | `editor.needsReview_*` di [locales](../../frontend/src/i18n/locales/) |
| R4 | Baris scrape tidak punya badge metode, dan baris yang ditandai hanya dibedakan lewat warna border. Informasi yang hanya disampaikan lewat warna tidak memenuhi WCAG 1.4.1. | [LineRow.tsx](../../frontend/src/components/LineRow.tsx), [MethodBadge.tsx](../../frontend/src/components/MethodBadge.tsx) |

### Mobile

| # | Temuan | Lokasi |
|---|---|---|
| M1 | Input timestamp (`text-xs`) dan textarea terjemahan (`text-sm`) di bawah 16px, sehingga iOS Safari zoom otomatis saat fokus. | [LineRow.tsx:190](../../frontend/src/components/LineRow.tsx#L190), [LineRow.tsx:216](../../frontend/src/components/LineRow.tsx#L216) |
| M2 | Toolbar sticky berisi Copy, Download, Opsi, Romanize, toggle Original/Romaji, pilihan sumber, bahasa, Clear, dan Translate. Di layar sempit semuanya wrap jadi beberapa baris dan menetap di atas, ditambah keyboard virtual. | [EditorPage.tsx](../../frontend/src/pages/EditorPage.tsx) (blok `sticky top-0`) |
| M3 | Banyak target sentuh di bawah 44px: language switcher, toggle Original/Romaji, tombol revert per baris (`p-1.5` + ikon 14px), dan tombol reset. | [LanguageSwitcher.tsx](../../frontend/src/components/LanguageSwitcher.tsx), [RomanizeButton.tsx](../../frontend/src/components/RomanizeButton.tsx), [LineRow.tsx](../../frontend/src/components/LineRow.tsx) |
| M4 | Penjelasan penting hanya ada di atribut `title` (tooltip hover), yang tidak muncul di layar sentuh. Contoh: alasan baris romaji dilindungi, penjelasan Reset, dan sumber terjemahan. | `title=` di RomanizeButton, TranslatePanel, EditorPage |

### Aksesibilitas

| # | Temuan | Lokasi |
|---|---|---|
| A1 | Input pencarian, input timestamp, textarea lirik/terjemahan, dan `<select>` bahasa tidak punya label (hanya placeholder atau tanpa nama sama sekali). | SearchPage, LineRow, [TranslatePanel.tsx:177](../../frontend/src/components/TranslatePanel.tsx#L177) |
| A2 | Toggle Original/Romaji dan pilihan sumber tidak punya `aria-pressed`, padahal pola ini sudah dipakai benar di LanguageSwitcher. | RomanizeButton, TranslatePanel |
| A3 | `<select>` memakai `outline-none` dan hanya mengganti warna border saat fokus, sehingga indikator fokus lemah. | [TranslatePanel.tsx:180](../../frontend/src/components/TranslatePanel.tsx#L180) |
| A4 | Tidak ada dukungan `prefers-reduced-motion`. Transisi halaman, stagger hasil pencarian, dan `layout` di setiap LineRow tetap jalan. | [App.tsx](../../frontend/src/App.tsx) |
| A5 | Status async (tersalin, sedang menyimpan, error simpan, hasil translate) tidak diumumkan ke screen reader. | CopyDownloadBar, LineRow, TranslatePanel |
| A6 | Error menampilkan pesan mentah dari server (`error.message`), tidak diterjemahkan dan tanpa langkah lanjut. | SearchPage, EditorPage, LineRow |

### Konsistensi kecil

| # | Temuan | Lokasi |
|---|---|---|
| C1 | Judul halaman "lrc-translate", sedangkan nama produk "LRC Translate". | [SearchPage.tsx:89](../../frontend/src/pages/SearchPage.tsx#L89) |
| C2 | Simpan otomatis lirik dan timestamp terjadi saat blur, tapi terjemahan memakai debounce. Selain spinner kecil di pojok, tidak ada tanda "tersimpan". | [LineRow.tsx](../../frontend/src/components/LineRow.tsx) |

## Fase

Setiap fase menjadi satu PR kecil dan bisa dirilis terpisah.

### Fase 0: Verifikasi visual (tanpa perubahan kode)

- Jalankan aplikasi. Ambil screenshot Search dan Editor di 375px, 768px, dan 1280px, dengan lagu Jepang yang punya baris terscrape.
- Konfirmasi M1-M3 dan B1 secara visual. Hapus dari rencana temuan yang ternyata tidak terjadi.
- Opsional: jalankan `/impeccable document` untuk mencatat sistem desain sekarang ke `DESIGN.md` sebelum mulai mengubah.

### Fase 1: Perbaikan cepat (risiko rendah)

- **B1:** ganti nama baris 94 jadi `--color-warning-400`, lalu cek apakah ada yang bergantung pada `secondary-400` versi brass.
- **M1:** naikkan ukuran font input dan textarea ke minimum 16px di mobile (mis. `text-base sm:text-sm`).
- **A1-A3:** tambahkan `aria-label` atau label visual, `aria-pressed`, dan ring fokus `focus-visible` yang konsisten.
- **A4:** bungkus app dengan `<MotionConfig reducedMotion="user">`.
- **C1:** ganti judul jadi "LRC Translate".

### Fase 2: Alur review

- **R1:** tambahkan aksi "Tandai sudah dicek" per baris yang hanya menghapus `needs_review` tanpa mengubah metode. Ini butuh perubahan backend: field opsional baru di `PUT /tracks/:id/lines/:lineId`, mis. `"needs_review": false`, plus tes Go.
- **R2:** tambahkan navigator review di toolbar: "3 / 12 perlu dicek" dengan tombol berikutnya/sebelumnya yang scroll dan fokus ke baris tersebut.
- **R3:** ringkas banner jadi satu kalimat dengan hitungan dan progres. Pindahkan penjelasan panjangnya ke bagian yang bisa dibuka (disclosure).
- **R4:** tampilkan penanda teks atau ikon "Perlu dicek" di baris yang ditandai, jangan hanya border. Pertimbangkan mengembalikan badge `scrape` dalam bentuk ringkas.
- Semua teks baru ditulis di `en.ts` dan `id.ts`.

### Fase 3: Toolbar dan mobile

- **M2:** di mobile, toolbar sticky hanya menyisakan aksi utama (Translate, Export, navigator review). Aksi sekunder pindah ke menu atau bottom sheet. Desktop tetap seperti sekarang.
- **M3:** jadikan target sentuh minimal 44px di mobile (perbesar area klik, ukuran ikon tidak harus berubah).
- **M4:** pindahkan informasi yang hanya ada di `title` ke teks yang terlihat atau popover yang bisa di-tap.

### Fase 4: Status dan error

- **A5:** tambahkan region `aria-live="polite"` untuk tersalin, tersimpan, dan hasil translate/romanize.
- **A6:** petakan error umum (jaringan, tidak ditemukan, rate limit provider) ke teks i18n dengan langkah lanjut. Pesan mentah tetap ditampilkan sebagai detail.
- **C2:** tambahkan indikator kecil "Tersimpan" atau "Gagal menyimpan, coba lagi" per baris.

## Verifikasi tiap fase

- `npm run lint` dan `npm run build` di `frontend/`. Kalau backend berubah (R1), jalankan juga `go test ./...` di `backend/`.
- Screenshot sebelum dan sesudah di 375px dan 1280px.
- Cek keyboard: Tab melewati semua kontrol, dengan fokus selalu terlihat.
- Uji end-to-end di browser (klik alur, isi form) hanya jika diminta.

## Keputusan terbuka

1. Target level WCAG: AA disarankan, tapi belum diputuskan (lihat PRODUCT.md).
2. R1: apakah "Tandai sudah dicek" juga perlu bisa dibatalkan, dan perlukah aksi "tandai semua sudah dicek"?
3. M2: bentuk aksi sekunder di mobile, menu dropdown atau bottom sheet?
