// Source of truth for translation keys - src/i18n/i18next.d.ts derives the
// typed `t()` keys from this file, so a typo'd key fails at compile time.
// en.ts must mirror these keys (plural forms aside: Indonesian has only
// `_other`, English also needs `_one`).
export const id = {
  common: {
    language: "Bahasa",
  },

  search: {
    tagline:
      "Cari lagu atau paste LRC milikmu. AI menerjemahkannya, kamu tinggal mengecek baris yang perlu.",
    modeLabel: "Cara memulai",
    modeSearch: "Cari lagu",
    modePaste: "Paste LRC",
    placeholder: "Cari judul lagu",
    label: "Judul lagu",
  },

  candidates: {
    empty: "Tidak ada hasil. Coba judul lain, atau paste LRC sendiri.",
    noAlbum: "Tanpa album",
    noSyncedLyrics: "Tidak ada lirik tersinkron, jadi tidak bisa dibuka",
  },

  editor: {
    back: "Kembali",
    resetScrape: "Reset pencarian scraping",
    resetScrapeTitle:
      "Bersihkan hasil pencarian scraping (URL, teks mentah, status alignment) tanpa mengubah baris yang sudah ter-alignment",
    lineCount_other: "{{count}} baris",
    tools: "Alat lain",
    resetAll: "Reset semua baris",
    resetAllTitle:
      "Menghapus semua terjemahan dan romaji. Lirik asli dan timestamp tetap ada.",
    resetAllConfirm:
      "Hapus semua terjemahan dan romaji di lagu ini? Aksi ini tidak bisa dibatalkan.",
    reviewSummary_other: "{{count}} baris perlu dicek",
    reviewSummaryDoubtful_other: "{{count}} perlu dicek, {{doubtful}} meragukan",
    reviewDone: "Semua terjemahan sudah dicek",
    reviewPosition: "{{current}} dari {{total}} perlu dicek",
    reviewExplain:
      "Garis bawah titik-titik berarti terjemahannya belum dicek siapa pun. Belum tentu salah, tapi terjemahan dari web bisa terpasang ke baris yang keliru.",
    reviewPrev: "Baris sebelumnya yang perlu dicek",
    reviewNext: "Baris berikutnya yang perlu dicek",
  },

  line: {
    gap: "Jeda tanpa lirik, {{time}}",
    openLabel: "Baris {{time}}",
    translationPlaceholder: "Tulis terjemahan",
    timestampLabel: "Timestamp",
    lyricLabel: "Lirik",
    translationLabel: "Terjemahan",
    needsReview: "Perlu dicek",
    doubtful: "Meragukan",
    unchecked: "belum dicek",
    markChecked: "Sudah benar",
    edit: "Edit",
    revert: "Kembalikan saran",
    close: "Tutup",
    saved: "Tersimpan",
  },

  method: {
    none: "Belum diterjemahkan",
    mt: "Terjemahan mesin",
    ai: "Terjemahan AI",
    scrape: "Terjemahan dari web, posisinya perkiraan",
    manual: "Diedit manual",
  },

  copyBar: {
    title: "Opsi export",
    copy: "Salin",
    copied: "Tersalin",
    download: "Download",
    copyFailed: "Gagal menyalin. Gunakan Download sebagai gantinya.",
    mainLyricHint: "Lirik utama mengikuti tampilan editor sekarang: <mode>{{mode}}</mode>.",
    includeTranslation: "Sertakan terjemahan",
    includeTranslationHint: "Jadi baris kedua di timestamp yang sama.",
    wrapInParens: 'Bungkus dengan kurung "( )"',
  },

  romanize: {
    button: "Buat ulang romaji",
    original: "Asli",
    romaji: "Romaji",
    modeLabel: "Tampilan lirik",
    protectedNote_other:
      "{{count}} baris memakai romaji resmi atau editanmu, dan tidak akan ditimpa.",
    aiButton: "Buat romaji dengan AI",
    aiHint: "AI membaca seluruh lagu untuk memilih cara baca. Romaji resmi dan editanmu tetap dipakai.",
    aiRunning: "Membuat romaji…",
    aiRunningModel: "Membuat romaji pakai {{model}}…",
    aiDone_other: "Romaji AI dibuat untuk {{count}} baris.",
    aiFailed: "Tidak ada romaji yang diubah.",
    aiInterrupted: "Terhenti karena server dimulai ulang. Coba lagi.",
    done_other: "Romaji dibuat untuk {{count}} baris.",
  },

  translate: {
    barLabel: "Terjemahan dan pengecekan",
    button: "Terjemahkan",
    start: "Mulai terjemahkan",
    cancel: "Batal",
    targetLabel: "Bahasa tujuan",
    sourceLabel: "Sumber terjemahan",
    sourceScrape: "Terjemahan dari web",
    sourceOriginal: "Lirik asli",
    alreadyInLang: " (sudah dalam bahasa ini)",
    blockedOriginal: "sama dengan bahasa lirik asli",
    blockedScrape: "sama dengan bahasa hasil scrape",
    clear: "Hapus terjemahan",
    clearConfirm: "Hapus semua terjemahan di lagu ini, termasuk baris yang kamu edit? Aksi ini tidak bisa dibatalkan.",
    clearTitle: "Bahasa tujuan {{reason}}. Pilih bahasa lain, atau hapus terjemahannya.",
    instructionsLabel: "Instruksi untuk AI",
    instructionsPlaceholder: "mis. lebih puitis, jangan terjemahkan nama",
    retryFailed_other: "Coba lagi {{count}} baris gagal",
    skippedManual_other: "{{count}} baris yang kamu edit dipertahankan.",
    skippedChanged_other: "{{count}} baris yang berubah selama proses tidak ditimpa.",
    captionModel: "Menerjemahkan pakai {{model}}. Halaman ini boleh ditutup, prosesnya tetap jalan.",
    captionShort: "Menerjemahkan pakai {{model}}…",
    busy: "Server sedang sibuk dengan terjemahan lain. Coba lagi sebentar lagi.",
    interrupted: "Terjemahan terhenti karena server dimulai ulang. Coba lagi.",
    captionDefault: "Menerjemahkan…",
    reviewNone: "Tidak ada baris yang meragukan.",
    reviewFound_other: "{{count}} baris meragukan ditemukan.",
    reviewRunning: "Mencari baris yang meragukan…",
    reviewFailed: "Pemeriksaan baris meragukan tidak berjalan.",
    reviewLimited: "Pemeriksaan baris meragukan tidak berjalan karena batas harian AI habis.",
    result_other: "{{count}} baris diterjemahkan · selesai dalam {{elapsed}}.",
    resultWithFailed_other:
      "{{count}} baris diterjemahkan, {{failed}} gagal · selesai dalam {{elapsed}}.",
  },

  scrape: {
    title: "Lanjutan: ambil terjemahan yang sudah ada dari web",
    disclaimer:
      'Opsi terakhir - pakai Terjemahkan (AI) dulu. Fitur ini memasangkan terjemahan dari web hanya berdasarkan posisi, jadi baris bisa terpasang ke lirik yang salah meski kalimatnya tetap masuk akal. Hasilnya selalu ditandai <em>"perlu dicek"</em>, bukan hasil verifikasi.',
    auto: "Cari otomatis (utatime.com)",
    align: "Terapkan Alignment",
    languagePrompt:
      "Situs ini bukan utatime.com - bahasa hasil scrape tidak bisa dideteksi otomatis. Isi kode bahasanya (mis. <code>en</code>) supaya terjemahannya memakai bahasa sumber yang benar:",
    languagePlaceholder: "en",
    autoDiscovered: "Ditemukan otomatis: ",
    source: "Sumber: ",
    romanizedTaken:
      "Romanisasi resmi dari situs ini ikut terambil - akan menggantikan romanisasi otomatis pada baris yang ter-alignment.",
    showRaw_other: "Lihat teks mentah hasil scrape ({{count}} baris)",
    hideRaw_other: "Sembunyikan teks mentah hasil scrape ({{count}} baris)",
    aligned_other:
      "{{count}} baris ter-alignment (terjemahan). Cek baris yang bergaris bawah titik-titik.",
    alignedWithRomanized_other:
      "{{count}} baris ter-alignment (terjemahan + romanisasi). Cek baris yang bergaris bawah titik-titik.",
    pasteLink: "atau paste link halamannya sendiri",
    pasteLinkPrompt:
      "Cari sendiri halaman yang berisi terjemahan lagu ini, lalu paste link-nya:",
    urlPlaceholder: "https://…",
    scrapePage: "Scrape halaman ini",
  },

  lrcImport: {
    textLabel: "Teks LRC",
    upload: "Upload file .lrc",
    title: "Judul",
    artist: "Artis",
    optional: "Opsional",
    createAndTranslate: "Buat & terjemahkan",
    createOnly: "Buat tanpa terjemahan",
    noTimestamps: "Timestamp tidak ditemukan. Tiap baris harus seperti [00:12.34]lirik.",
    tooLarge: "LRC terlalu besar. Maksimal 200 KB.",
    tooManyLines: "Baris LRC terlalu banyak. Maksimal 500.",
    notUtf8: "File tidak bisa dibaca. Simpan sebagai teks UTF-8, atau paste liriknya.",
  },

  recent: {
    title: "Lagu terakhir",
    remove: "Hapus {{title}} dari daftar ini",
    hint: "Hanya tersimpan di browser ini. Menghapus dari daftar tidak menghapus lagunya.",
  },

  revise: {
    title: "Revisi terjemahan dengan AI",
    label: "Apa yang perlu diubah?",
    placeholder: "mis. buat reffnya lebih puitis",
    button: "Usulkan perubahan",
    running: "Membaca lagu…",
    runningModel: "Membaca lagu pakai {{model}}…",
    proposals_other: "{{count}} usulan perubahan. Tidak ada yang disimpan sebelum kamu terima.",
    none: "Tidak ada usulan yang perlu diputuskan.",
    cut: "AI berhenti di batasnya, jadi mungkin masih ada yang perlu diubah.",
    cutDaily: "Prosesnya terpotong karena batas harian AI habis. Coba lagi setelah {{time}}.",
    failed: "Tidak ada perubahan yang diusulkan.",
    now: "Sekarang:",
    proposed: "Usulan:",
    accept: "Terima",
    reject: "Tolak",
    changed: "Baris ini sudah kamu ubah, jadi teksmu dipertahankan.",
  },

  stats: {
    title: "Pemantauan AI",
    intro: "Total permintaan AI yang dibuat server ini. Tidak ada lagu, lirik, atau data pribadi yang dicatat.",
    periodLabel: "Periode",
    period_7: "7 hari",
    period_30: "30 hari",
    period_all: "Semua",
    requests: "Permintaan",
    failures: "Gagal",
    fallbacks: "Menjawab sebagai cadangan",
    duration: "Rata-rata waktu",
    seconds: "{{value}} dtk",
    input: "Token masuk",
    output: "Token keluar",
    cost: "Biaya",
    unknown: "Tidak diketahui",
    partial: "{{value}} (dari {{known}} dari {{total}})",
    byDay: "Per hari",
    utc: "Hari dihitung dalam UTC.",
    loading: "Memuat…",
    empty: "Tidak ada permintaan AI pada periode ini.",
  },

  history: {
    title: "Riwayat terjemahan AI",
    success: "Berhasil",
    partial: "Sebagian gagal",
    failed: "Gagal",
    lines: "{{done}} dari {{total}} baris",
    model: "Model: {{model}}",
    attempt: "{{model}} gagal:",
  },

  reason: {
    not_configured: "Terjemahan AI belum diatur di server ini.",
    unavailable: "Server AI tidak bisa dihubungi. Mungkin sedang offline.",
    timeout: "AI terlalu lama menjawab.",
    rate_limited: "Batas pemakaian AI sudah tercapai. Coba lagi nanti.",
    auth: "AI menolak kunci akses server ini.",
    rejected: "AI menolak permintaan ini.",
    bad_response: "Jawaban AI tidak lengkap atau formatnya salah. Coba lagi.",
    canceled: "Terjemahan berhenti karena halaman ditutup atau koneksi terputus.",
    other: "Terjadi kesalahan tak terduga. Coba lagi.",
    same_language: "Baris ini sudah dalam bahasa tujuan.",
    visitor_limit: "Batas permintaan AI per pengunjung hari ini sudah habis.",
    server_limit: "Batas harian permintaan AI di server ini sudah habis.",
  },

  limits: {
    title: "Batas harian AI",
    visitor: "Kamu: {{used}} dari {{limit}} permintaan AI terpakai hari ini.",
    owner: "Kunci pemilik aktif: hanya batas seluruh server yang berlaku untukmu.",
    server: "Semua pengunjung: {{used}} dari {{limit}}.",
    reset: "Mulai lagi {{time}}.",
    explain:
      "Setiap permintaan yang dikirim ke AI dihitung, termasuk percobaan ulang. Satu terjemahan biasanya memakai dua: terjemahan dan pemeriksaan baris meragukan. Satu revisi memakai beberapa.",
    keyLabel: "Kunci pemilik",
    save: "Simpan kunci",
    remove: "Hapus kunci dari browser ini",
    rejected: "Kunci itu tidak diterima.",
    locked: "Terlalu banyak kunci salah. Coba lagi satu jam lagi.",
    address: "Server membaca alamatmu sebagai {{address}} (dari: {{source}}).",
  },

  errors: {
    retryAt: "Coba lagi setelah {{time}}.",
    invalidTimestamp: "Timestamp belum tersimpan. Tulis seperti [01:23.45].",
    noPageFound: "Lagu ini tidak ditemukan otomatis. Paste link halaman yang berisi terjemahannya.",
    network: "Tidak bisa terhubung ke server. Periksa koneksi lalu coba lagi.",
    notFound: "Data tidak ditemukan. Mungkin sudah dihapus.",
    server: "Terjadi kesalahan di server. Coba lagi sebentar lagi. ({{detail}})",
  },
};
