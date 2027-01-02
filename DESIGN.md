---
name: LRC Translate
description: A lyric editor that reads like the booklet inside an album.
colors:
  primary-300: "oklch(0.815 0.117 355)"
  primary-400: "oklch(0.725 0.158 355)"
  primary-500: "oklch(0.640 0.180 355)"
  secondary-300: "oklch(0.815 0.078 48)"
  neutral-100: "oklch(0.962 0.018 320)"
  neutral-200: "oklch(0.920 0.021 320)"
  neutral-300: "oklch(0.860 0.025 320)"
  neutral-400: "oklch(0.700 0.028 320)"
  neutral-600: "oklch(0.445 0.030 320)"
  neutral-700: "oklch(0.370 0.028 320)"
  neutral-800: "oklch(0.280 0.026 320)"
  neutral-900: "oklch(0.215 0.024 320)"
  neutral-950: "oklch(0.150 0.022 320)"
  success-300: "oklch(0.815 0.068 178)"
  warning-300: "oklch(0.815 0.085 80)"
  danger-300: "oklch(0.815 0.102 25)"
typography:
  display:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "2.125rem"
    fontWeight: 700
    lineHeight: 1.15
    letterSpacing: "-0.025em"
  display-wide:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "3rem"
    fontWeight: 700
    lineHeight: 1.15
    letterSpacing: "-0.025em"
  lyric:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "1.375rem"
    fontWeight: 500
    lineHeight: 1.45
  headline:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
  title:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 500
    lineHeight: 1.375
  body:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.5
  body-small:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
  label:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 600
  mono:
    fontFamily: "JetBrains Mono, ui-monospace, Consolas, monospace"
    fontSize: "0.875rem"
    fontWeight: 400
rounded:
  md: "6px"
  xl: "12px"
  2xl: "16px"
spacing:
  line-gap: "4px"
  control-gap: "8px"
  form-gap: "16px"
  page-gutter: "24px"
  verse-gap: "32px"
  column-gap: "48px"
components:
  button-primary:
    backgroundColor: "{colors.primary-500}"
    textColor: "{colors.neutral-950}"
    typography: "{typography.label}"
    rounded: "{rounded.xl}"
    padding: "0 16px"
    height: "44px"
  button-primary-hover:
    backgroundColor: "{colors.primary-400}"
  button-quiet:
    backgroundColor: "{colors.neutral-800}"
    textColor: "{colors.neutral-100}"
    typography: "{typography.label}"
    rounded: "{rounded.xl}"
    padding: "0 16px"
    height: "44px"
  button-quiet-hover:
    backgroundColor: "{colors.neutral-700}"
  button-text:
    textColor: "{colors.neutral-300}"
    typography: "{typography.label}"
    rounded: "{rounded.xl}"
    padding: "0 16px"
    height: "44px"
  field:
    backgroundColor: "oklch(0.150 0.022 320 / 0.5)"
    textColor: "{colors.neutral-100}"
    typography: "{typography.body-small}"
    rounded: "{rounded.xl}"
    padding: "0 12px"
    height: "44px"
  field-search:
    backgroundColor: "oklch(0.150 0.022 320 / 0.5)"
    textColor: "{colors.neutral-100}"
    rounded: "{rounded.2xl}"
    padding: "0 48px"
    height: "56px"
  lyric-line:
    textColor: "{colors.neutral-100}"
    typography: "{typography.lyric}"
    rounded: "{rounded.2xl}"
    padding: "8px 14px"
  lyric-line-open:
    backgroundColor: "{colors.neutral-800}"
  lyric-translation:
    textColor: "{colors.secondary-300}"
    typography: "{typography.body}"
  top-bar:
    backgroundColor: "{colors.neutral-900}"
    padding: "12px 24px"
  bottom-bar:
    backgroundColor: "{colors.neutral-900}"
    padding: "8px 24px"
---

# Design System: LRC Translate

## Overview

**Creative North Star: "The Album Lyric Booklet"**

Editor dibaca seperti lembar lirik, bukan formulir. Lagu adalah teks polos di halaman plum gelap, dikelompokkan per bait, dengan terjemahan berwarna peach. Kontrol tetap tenang sampai dibutuhkan. Mengetuk sebuah baris membuat teks yang sama bisa diedit di tempat.

Rancang untuk ponsel lebih dulu. Layar lebar menambah ruang dan menaruh lirik asli serta terjemahan berdampingan, seperti dua halaman berhadapan. Semua layar bekerja dalam bahasa Inggris dan Indonesia.

Pemilik menolak baris berkotak, banyak tombol yang sama nyaringnya, gradient dan glow dekoratif, panel kaca, serta tampilan generik ala tool AI.

**Key Characteristics:**
- Lirik adalah teks terbesar dan paling terang setelah judul.
- Daftar memakai ruang dan garis pemisah tipis, bukan card.
- Garis bawah titik-titik rose berarti terjemahan belum diperiksa siapa pun.
- Isian rose menandai langkah berikutnya: Translate dulu, lalu Copy dan Download.
- Export selalu berjarak satu tap.
- Permukaan datar tanpa shadow.

## Colors

Netral plum gelap mengisi halaman, rose menunjukkan aksi dan status, dan peach adalah suara terjemahan. Token ada di `frontend/src/index.css` dalam OKLCH. File itu juga memuat step yang tidak dipakai; yang tercantum di sini adalah sistemnya.

### Primary
- **Rose** (primary-500): isian tombol (atau pasangan yang disetujui) untuk langkah berikutnya, dan checkbox. Teksnya gelap (neutral-950), bukan putih.
- **Light Rose** (primary-400): hover tombol utama, focus, garis bawah titik-titik, dan garis bawah solid pada opsi switch aktif.
- **Pale Rose** (primary-300): spinner loading di pencarian.

### Secondary
- **Peach** (secondary-300): hanya terjemahan.

### Neutral
- **Plum Ground** (neutral-900): halaman dan kedua bar yang di-pin.
- **Raised Plum** (neutral-800): baris terbuka, dialog, tombol quiet, skeleton, dan pemisah daftar. Pada 50% menjadi isian hover baris.
- **Plum Line** (neutral-700): border field serta tepi bar bawah dan bagian tools. Juga isian hover di atas Raised Plum.
- **Plum Line Hover** (neutral-600): border field saat hover.
- **Deep Plum** (neutral-950): isian field 50%, backdrop dialog 70%, dan teks di atas rose.
- **Lyric White** (neutral-100): lirik, judul, teks field.
- **Soft White** (neutral-200): warna body default dan teks bar bawah.
- **Supporting Text** (neutral-300): deskripsi, label, nama artis, tombol teks.
- **Muted Text** (neutral-400): placeholder, opsi tidak aktif, terjemahan yang kosong. Ini warna teks paling redup; jangan lebih gelap.

### Status
- **Teal** (success-300), **Brass** (warning-300), dan **Coral** (danger-300) mewarnai teks dan ikon status. Status selalu juga ditulis dengan kata. Coral juga menandai tombol destruktif.

### Named Rules
**The Never Color Alone Rule.** Terjemahan yang belum diperiksa punya garis bawah titik-titik rose (2px, 6px di bawah teks) dan teks tersembunyi untuk screen reader. Terjemahan yang sudah diperiksa berwarna peach sama tanpa garis bawah.

**The Role Name Rule.** Pakai token peran (primary, neutral, danger). Jangan pakai warna default Tailwind atau nilai mentah.

## Typography

**Display and Body Font:** Inter, dengan fallback sistem dan Jepang

**Mono Font:** JetBrains Mono

**Character:** Satu keluarga font; ukuran dan weight yang bekerja. Mono hanya untuk data yang harus sejajar: timestamp, durasi, dan LRC yang ditempel.

### Hierarchy
- **Display** (700, 2.125rem, 1.15): judul halaman, satu per halaman. Menjadi 3rem mulai 1024px.
- **Lyric** (500, 1.375rem, 1.45): baris asli atau romaji.
- **Headline** (600, 1.125rem): judul bagian seperti Recent songs.
- **Title** (500, 1.125rem, 1.375): nama lagu di daftar.
- **Body** (400, 1rem, 1.5): terjemahan dan tagline.
- **Small body** (400, 0.875rem): petunjuk, label field, pesan status.
- **Label** (600, 0.875rem): tombol.
- **Mono** (400, 0.875rem): timestamp dan durasi.

### Named Rules
**The Same Type Rule.** Keadaan tertutup dan terbuka sebuah baris berbagi gaya teks yang sama. Ubah keduanya bersamaan.

**The 16px Field Rule.** Di layar sentuh, input, textarea, dan select minimal 16px agar iOS tidak zoom. Stylesheet global yang mengurusnya. Tambahkan `keep-size` hanya pada field yang memang sudah lebih besar.

Set `lang` pada lirik dan judul lagu agar browser memilih font yang tepat. Biarkan judul dan lirik membungkus, jangan dipotong.

## Layout

Satu kolom di tengah dengan gutter samping 24px, lebar maksimum 42rem. Editor melebar ke 64rem mulai 1024px, dan tiap baris menjadi dua kolom sama lebar dengan jarak 48px.

- **Verses:** 4px antar baris, 32px antar bait. Baris bertimestamp yang kosong menandai pemisah.
- **Row bleed:** baris yang bisa diklik melebar 14px melewati kolom teks, sehingga isian hover punya padding sementara teks tetap sejajar dengan halaman.
- **Editor order:** bar atas yang di-pin, judul, artis dan jumlah baris dengan Original/Romaji di sampingnya, bait, tool yang jarang dipakai, bar bawah yang di-pin. Tool yang jarang atau destruktif ditaruh di bagian tools, bukan di bar.
- **Daily AI limit:** satu baris tertutup di bagian tools, seperti riwayat. Batas yang habis diberi tahu di tempat aksinya dicoba, beserta kapan bisa dicoba lagi.
- **Forms:** satu kolom di ponsel, dua kolom atau satu baris mulai 640px.
- **Touch:** tiap kontrol tingginya minimal 44px. Tombol ikon berukuran 44px persegi, walau ikonnya 16px atau 20px.
- **Between the bars:** bungkus konten dengan `.between-bars` (di `index.css`). Scroll margin-nya menjaga kontrol yang fokus tidak tertutup kedua bar: 80px di atas, dan tinggi bar bawah terukur ditambah 12px di bawah. Jangan pakai scroll padding pada halaman, karena halaman ikut bergeser saat kontrol di dalam bar mendapat focus.

Label bahasa Indonesia bisa lebih panjang daripada bahasa Inggris. Biarkan teks membungkus dan jangan kunci lebar tombol.

## Elevation & Depth

Sistemnya datar tanpa shadow. Kedalaman datang dari tone: halaman Plum Ground, yang terbuka duduk di Raised Plum, dan field tenggelam ke Deep Plum. Bar yang di-pin berwarna Plum Ground solid, dan yang bawah punya garis di atasnya. Dialog opsi export menggelapkan halaman di belakangnya tanpa blur.

## Shapes

Sudut lembut dan mengikuti ukuran: 16px untuk baris, dialog, dan field besar; 12px untuk tombol dan field; 6px untuk focus ring di sekitar teks yang diedit di tempat. Border hanya milik field. Daftar dan bagian memakai satu garis pemisah.

## Components

Gaya bersama ada di `frontend/src/utils/ui.ts`. Pakai itu sebelum menulis yang baru. Ikon memakai Lucide, 16px di dalam tombol dan 20px bila berdiri sendiri.

**Focus.** Tiap kontrol menunjukkan focus keyboard: outline Light Rose 2px dengan offset 2px. Field memakai border Light Rose dan ring 2px 40%. Teks yang diedit di tempat memakai ring solid 2px.

**Motion.** Gerak singkat dan menjelaskan perubahan. Warna memudar 150ms, bagian tool terbuka 200ms, dan halaman bergeser 16px sambil fade 250ms. Dengan reduced motion, geser, perubahan tinggi, smooth scrolling, dan pulse skeleton berhenti.

### Buttons
- **Shape:** sudut 12px, tinggi minimal 44px, padding samping 16px.
- **Primary:** rose dengan teks gelap. Langkah berikutnya di tampilan itu.
- **Quiet:** Raised Plum dengan teks terang. Pilihan kedua.
- **Text:** tanpa isian sampai hover. Navigasi, batal, dan aksi kecil.
- **Destructive:** tombol quiet dengan teks Coral. Tanya dulu bila berdampak ke seluruh lagu.
- **Disabled:** opacity 50%. Saat loading, spinner menggantikan atau menemani ikon dan label tetap, kecuali saat terjemahan, yang menampilkan waktu berjalan.
- **Changing label:** sediakan ruang untuk label yang lebih panjang, agar lebar tombol tidak berubah saat Copy menjadi Copied.

**The One Primary Step Rule.** Tiap tampilan punya satu langkah utama, dan rose berpindah mengikutinya. Di editor, langkah itu Translate selama lagu belum punya terjemahan, lalu Copy dan Download, sementara Translate menjadi quiet. Copy dan Download adalah satu-satunya pasangan tombol primary yang disetujui.

### Text switch
Dua atau lebih opsi teks polos untuk mode: Original/Romaji, Search/Paste, bahasa. Yang aktif lebih terang, semibold, dan bergaris bawah rose solid. Solid berarti terpilih, titik-titik berarti belum diperiksa. Set `aria-pressed`.

### Fields
Border tipis neutral-700 di atas isian Deep Plum. Border lebih terang saat hover. Label di atasnya dengan Supporting Text kecil. Field pencarian lebih besar (tinggi 56px, teks 1.125rem, sudut 16px). Error tampil sebagai teks Coral di dekat field atau aksinya.

### Song lists
Dipakai untuk hasil pencarian dan lagu terakhir. Seluruh area lagu adalah target, judul di atas artis. Baris dipisah garis dan terisi tipis saat hover. Lagu yang tidak bisa dipakai tetap terlihat, diredupkan, dan menyebutkan alasannya.

### Lyric line (signature)
- **Timestamp:** di atas lirik pada kedua keadaan, mono kecil redup (0.875rem, Muted Text), agar lirik tetap dominan. Baris kosong menaruhnya di samping ikon not musik.
- **Doubtful:** baris yang diragukan AI reviewer punya ikon peringatan dan kata "Doubtful" berwarna Brass di samping timestamp. Alasannya hanya muncul di baris terbuka, di bawah teks. Garis titik-titik tetap ada karena baris masih belum diperiksa.
- **Closed:** seluruh baris adalah satu tombol polos. Terjemahan di bawah lirik, atau di sampingnya mulai 1024px. Baris kosong menampilkan not musik kecil.
- **Open:** teks yang sama menjadi bisa diedit di permukaan Raised Plum. Font, ukuran, line height, dan padding tetap, dan scroll halaman dikoreksi agar baris yang diketuk tidak bergeser. Field membesar mengikuti teks dan tanpa border.
- **Actions:** sumber terjemahan, status simpan, field timestamp, dan aksi baris hanya muncul saat terbuka. Satu baris terbuka pada satu waktu.
- **Saving:** edit tersimpan saat mengetik atau saat meninggalkan field. Escape menutup baris dan menyimpan.

### Top bar
Di-pin di semua ukuran layar. Back di kiri, hanya ikon di bawah 640px. Di kanan ada ikon opsi export, Copy, dan Download. Copy dan Download bekerja dengan satu tap tanpa dialog, dan selalu bergaya sama. Keduanya quiet sampai lagu punya terjemahan, lalu rose.

Setelah menyalin, tombol menampilkan centang dan "Copied" sebentar. Bila gagal, pesan Coral pendek muncul di bawahnya di atas Raised Plum.

### Bottom bar
Di-pin, datar, selebar layar, dengan isi sejajar halaman. Saat tertutup hanya satu baris: jumlah belum diperiksa dengan tombol sebelumnya dan berikutnya, serta Translate, yang mengisi baris di ponsel bila tidak ada yang dihitung. Setelah semua baris diperiksa, bar menyatakannya. Hitungan memakai garis titik-titik yang sama dengan baris. Ia menyebut berapa yang meragukan, dan panah mengunjungi yang itu dulu.

Setelan terjemahan tertutup sampai Translate ditekan, juga untuk lagu baru. Di ponsel tiap label ada di samping field-nya.

Progres dan hasil sukses menempati tempat hitungan sehingga tidak butuh baris sendiri; hasil menghilang setelah 8 detik. Setelah pemeriksaan baris meragukan, hasilnya adalah temuan pemeriksaan itu dalam satu kalimat, dan riwayat terjemahan menyimpannya. Hanya yang butuh perhatian mendapat baris tambahan di atas: kegagalan, interupsi, atau alasan terjemahan terblokir.

### Monitoring page
Satu kolom seperti halaman pencarian: judul, text switch untuk periode, lalu tiap model sebagai heading di atas daftar dua kolom label dan angka, dipisah garis. Hari berupa bagian tertutup di bawahnya. Tanpa grafik dan tanpa card.

### Export options
Sheet dari tepi bawah di ponsel, dan dialog di tengah selebar maksimum 28rem mulai 640px. Perubahan berlaku langsung dan diingat di browser, jadi tidak ada tombol simpan. Ditutup dengan tombolnya, Escape, atau tap di luar.

## Do's and Don'ts

### Do:
- **Do** biarkan lirik dan nama lagu memimpin. Kontrol lain tetap tenang.
- **Do** jaga Copy dan Download berjarak satu tap selagi mengedit.
- **Do** pakai garis titik-titik untuk terjemahan yang belum diperiksa, dan hanya untuk itu.
- **Do** biarkan teks tetap di tempat saat menjadi bisa diedit.
- **Do** jaga target sentuh 44px dan field sentuh 16px atau lebih.
- **Do** jaga focus keyboard terlihat dan hormati reduced motion.
- **Do** periksa layar baru di ponsel dan dalam bahasa Inggris serta Indonesia.

### Don't:
- **Don't** menaruh baris lirik atau item daftar dalam kotak berborder.
- **Don't** menampilkan beberapa tombol yang sama nyaringnya. Copy dan Download satu-satunya pengecualian.
- **Don't** menambah gradient, glow, shadow, atau panel kaca dekoratif.
- **Don't** memakai warna sebagai satu-satunya tanda status.
- **Don't** menaruh teks putih di tombol rose.
