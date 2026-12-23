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
      "Cari lagu atau paste LRC milikmu, lalu biarkan AI menerjemahkannya per baris - semua dalam satu editor.",
    modeLabel: "Cara memulai",
    modeSearch: "Cari lagu",
    modePaste: "Paste LRC",
    placeholder: "Cari judul lagu…",
    label: "Judul lagu",
  },

  candidates: {
    empty: "Tidak ada hasil. Coba judul lain.",
    noAlbum: "tanpa album",
    noSyncedLyrics: "tanpa synced lyrics",
  },

  editor: {
    back: "Cari lagu lain",
    resetScrape: "Reset pencarian scraping",
    resetScrapeTitle:
      "Bersihkan hasil pencarian scraping (URL, teks mentah, status alignment) tanpa mengubah baris yang sudah ter-alignment",
    resetAll: "Reset semua baris",
    resetAllTitle:
      "Hapus semua romanisasi/terjemahan, kembalikan tiap baris ke LRC asli",
    resetAllConfirm:
      "Hapus semua romanisasi/terjemahan dan kembalikan tiap baris ke LRC asli? Aksi ini tidak bisa dibatalkan.",
    reviewSummary_other: "{{count}} baris perlu dicek",
    reviewHint: "Edit barisnya, atau tandai sudah dicek kalau memang sudah benar.",
    reviewWhy: "Kenapa?",
    reviewExplain:
      "Baris ini berasal dari terjemahan mesin/AI, atau dari terjemahan hasil scrape yang posisinya hanya perkiraan dan bisa terpasang ke baris asli yang salah. Belum tentu salah, tapi belum ada yang mengonfirmasi.",
    reviewPosition: "{{current}} dari {{total}}",
    reviewPrev: "Baris sebelumnya yang perlu dicek",
    reviewNext: "Baris berikutnya yang perlu dicek",
  },

  line: {
    translationPlaceholder: "Terjemahan…",
    revertTitle: "Kembalikan ke saran awal (kalau ada)",
    timestampLabel: "Timestamp",
    lyricLabel: "Lirik",
    translationLabel: "Terjemahan",
    needsReview: "Perlu dicek",
    markChecked: "Tandai sudah dicek",
    saved: "Tersimpan",
  },

  method: {
    none: "belum diterjemahkan",
    mt: "MT",
    ai: "AI",
    scrape: "scrape",
    manual: "manual",
  },

  copyBar: {
    copy: "Copy LRC",
    copied: "Tersalin!",
    download: "Download .lrc",
    options: "Opsi export",
    copyFailed: "Gagal menyalin ke clipboard. Pilih teksnya manual.",
    mainLyricHint:
      "Lirik utama ikut tampilan editor saat ini: <mode>{{mode}}</mode> - ganti lewat tombol Asli/Romaji di sebelah Romanize.",
    includeTranslation: "Sertakan terjemahan",
    includeTranslationHint:
      "Ditambahkan sebagai baris kedua di timestamp yang sama.",
    wrapInParens: 'Bungkus dengan kurung "( )"',
  },

  romanize: {
    button: "Romanize",
    original: "Asli",
    romaji: "Romaji",
    modeLabel: "Tampilan lirik",
    protectedTitle_other:
      "{{count}} baris sudah pakai romanisasi resmi/manual - itu tidak akan ditimpa, cuma baris lain yang diproses.",
    protectedNote_other:
      "{{count}} baris romanisasi resmi/manual - tidak akan ditimpa",
    kept_other: "{{count}} baris dipertahankan",
  },

  translate: {
    button: "Translate",
    targetLabel: "Bahasa tujuan",
    sourceLabel: "Sumber terjemahan",
    sourceScrape: "Dari data scrape",
    sourceScrapeTitle:
      "Terjemahkan dari terjemahan hasil scrape yang sudah ada, bukan lirik asli",
    sourceOriginal: "Dari lirik asli",
    sourceOriginalTitle: "Terjemahkan dari lirik asli. Baris yang kamu edit dipertahankan.",
    alreadyInLang: " (sudah dalam bahasa ini)",
    blockedOriginal: "sama dengan bahasa lirik asli",
    blockedScrape: "sama dengan bahasa hasil scrape",
    clear: "Hapus translation",
    clearTitle: "Target lang {{reason}} - hapus translation sebagai gantinya",
    instructionsLabel: "Instruksi untuk AI",
    instructionsPlaceholder: "mis. lebih puitis, jangan terjemahkan nama",
    retryFailed_other: "Coba lagi {{count}} baris gagal",
    skippedManual_other: "{{count}} baris yang kamu edit dipertahankan.",
    skippedChanged_other: "{{count}} baris yang berubah selama proses tidak ditimpa.",
    inProgress: "Menerjemahkan… {{elapsed}}",
    captionLocalLlm:
      "Menerjemahkan pakai LLM lokal{{model}} - makin panjang lagunya, makin lama (bisa beberapa menit untuk lagu penuh).",
    captionGemini: "Menerjemahkan pakai Gemini{{model}}…",
    captionDefault: "Menerjemahkan…",
    result_other: "{{count}} baris diterjemahkan · selesai dalam {{elapsed}}.",
    resultWithFailed_other:
      "{{count}} baris diterjemahkan, {{failed}} gagal · selesai dalam {{elapsed}}.",
    errorAfter: "{{message}} (setelah {{elapsed}})",
    cleared_other: "{{count}} baris dihapus translation-nya",
  },

  scrape: {
    title: "Lanjutan: ambil terjemahan yang sudah ada dari web",
    disclaimer:
      'Opsi terakhir - pakai Translate (AI) dulu. Fitur ini memasangkan terjemahan dari web hanya berdasarkan posisi, jadi baris bisa terpasang ke lirik yang salah meski kalimatnya tetap masuk akal. Hasilnya selalu ditandai <em>"perlu dicek"</em>, bukan hasil verifikasi.',
    auto: "Cari otomatis (utatime.com)",
    align: "Terapkan Alignment",
    languagePrompt:
      "Situs ini bukan utatime.com - bahasa hasil scrape gak bisa dideteksi otomatis. Isi kode bahasanya (mis. <code>en</code>) biar fitur translate tahu ini bahasa apa:",
    languagePlaceholder: "en",
    autoDiscovered: "Ditemukan otomatis: ",
    source: "Sumber: ",
    romanizedTaken:
      "Romanisasi resmi dari situs ini ikut terambil - akan menggantikan romanisasi otomatis pada baris yang ter-alignment.",
    showRaw_other: "Lihat teks mentah hasil scrape ({{count}} baris)",
    hideRaw_other: "Sembunyikan teks mentah hasil scrape ({{count}} baris)",
    aligned_other:
      "{{count}} baris ter-alignment (terjemahan) - cek satu-satu, baris ditandai amber di bawah.",
    alignedWithRomanized_other:
      "{{count}} baris ter-alignment (terjemahan + romanisasi) - cek satu-satu, baris ditandai amber di bawah.",
    pasteLink: "atau paste link halaman manual →",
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

  history: {
    title: "Riwayat terjemahan AI",
    success: "Berhasil",
    partial: "Sebagian gagal",
    failed: "Gagal",
    lines: "{{done}} dari {{total}} baris",
    model: "Model: {{model}}",
    fallback: "Dipakai sebagai cadangan karena {{model}} gagal.",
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
  },

  errors: {
    network: "Tidak bisa terhubung ke server. Periksa koneksi lalu coba lagi.",
    notFound: "Data tidak ditemukan. Mungkin sudah dihapus.",
    server: "Terjadi kesalahan di server. Coba lagi sebentar lagi. ({{detail}})",
  },
};
