package id.cbtgo.ujian

import android.annotation.SuppressLint
import android.app.Activity
import android.app.ActivityManager
import android.content.ClipData
import android.content.ClipboardManager
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.view.ActionMode
import android.view.View
import android.view.WindowInsets
import android.view.WindowInsetsController
import android.view.WindowManager
import android.view.inputmethod.EditorInfo
import android.webkit.JavascriptInterface
import android.webkit.PermissionRequest
import android.webkit.RenderProcessGoneDetail
import android.webkit.ValueCallback
import android.webkit.WebChromeClient
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebSettings
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Button
import android.widget.EditText
import android.widget.ProgressBar
import android.widget.TextView
import android.widget.Toast
import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors
import android.window.OnBackInvokedDispatcher

/**
 * Satu layar: WebView yang membuka server cbt-go, layar setup alamat, layar galat koneksi,
 * dan penguncian ujian (EB-02, G-123). Antarmuka ujian tetap halaman web server.
 *
 * Selalu aktif: FLAG_SECURE (tangkapan/rekam layar dan pratinjau aplikasi terbaru hitam),
 * navigasi hanya ke server yang sama, tanpa popup/unduhan/pilih berkas/izin kamera-mikrofon.
 * Saat kunci ujian (dipanggil halaman /siswa/sesi/{id} lewat CBTGoUjian.mulaiKunci()):
 * pinning layar (lock task), bilah sistem disembunyikan, layar tetap menyala, tombol kembali
 * dan tekan lama ditolak, papan klip dikosongkan. Pindah aplikasi dan kehilangan fokus
 * dilaporkan ke halaman lewat jalur pelanggaran.js yang ada. Kunci lepas saat halaman
 * meninggalkan sesi ujian.
 */
class MainActivity : Activity() {
    private lateinit var web: WebView
    private lateinit var muat: ProgressBar
    private lateinit var panelMuat: View
    private lateinit var panelSetup: View
    private lateinit var panelGalat: View
    private lateinit var panelSematkan: View
    private lateinit var panelPerangkat: View
    private lateinit var daftarPerangkat: TextView
    private lateinit var isianAlamat: EditText
    private lateinit var galatAlamat: TextView
    private lateinit var teksAlamatDicoba: TextView

    private val prefs by lazy { getSharedPreferences(PREFS, MODE_PRIVATE) }
    private val utama = Handler(Looper.getMainLooper())
    private var alamat: String? = null

    /** Halaman ujian meminta kunci dan halaman aktif masih sesi ujian. */
    private var kunci = false
    /** Dialog pinning dari sistem sedang tampil; kehilangan fokus karenanya bukan pelanggaran. */
    private var mintaSematkan = false
    private var dilanjutkan = false
    /** Sematan pernah aktif selama kunci ini; hilang sesudahnya = dilepas siswa (EB-06). */
    private var pernahTersemat = false

    /** Pemeriksaan HP (EB-08) berjalan di thread latar; hasilnya diputuskan di thread UI. */
    private val pelaksana: ExecutorService = Executors.newSingleThreadExecutor()
    private var terblokir = false
    private var halamanDimulai = false
    private var tersimpan = false

    private val periksaBerkala = object : Runnable {
        override fun run() {
            if (!kunci) return
            periksaPerangkat()
            utama.postDelayed(this, JEDA_PERIKSA_PERANGKAT_MS)
        }
    }

    private val periksaSematan = object : Runnable {
        override fun run() {
            if (!kunci) return
            if (tersematkan()) {
                pernahTersemat = true
            } else if (pernahTersemat && !mintaSematkan) {
                pernahTersemat = false
                laporKeHalaman(Kunci.JENIS_LEPAS_SEMATAN)
                perbaruiPanelSematkan()
            }
            utama.postDelayed(this, JEDA_PERIKSA_SEMAT_MS)
        }
    }

    private val batasMuat = Runnable {
        if (panelMuat.visibility == View.VISIBLE) {
            tampilGalat()
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        // Sebelum setContentView: isi layar tidak pernah tampil di tangkapan, rekaman, atau daftar aplikasi terbaru.
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        setContentView(R.layout.activity_utama)

        web = findViewById(R.id.web)
        muat = findViewById(R.id.muat)
        panelMuat = findViewById(R.id.panel_muat)
        panelSetup = findViewById(R.id.panel_setup)
        panelGalat = findViewById(R.id.panel_galat)
        panelSematkan = findViewById(R.id.panel_sematkan)
        panelPerangkat = findViewById(R.id.panel_perangkat)
        daftarPerangkat = findViewById(R.id.daftar_perangkat)
        isianAlamat = findViewById(R.id.isian_alamat)
        galatAlamat = findViewById(R.id.galat_alamat)
        teksAlamatDicoba = findViewById(R.id.teks_alamat_dicoba)

        findViewById<Button>(R.id.tombol_simpan).setOnClickListener { simpanAlamat() }
        isianAlamat.setOnEditorActionListener { _, aksi, _ ->
            if (aksi == EditorInfo.IME_ACTION_GO) {
                simpanAlamat()
                true
            } else {
                false
            }
        }
        findViewById<Button>(R.id.tombol_coba_lagi).setOnClickListener {
            alamat?.let { buka(AlamatServer.urlMasuk(it)) }
        }
        findViewById<Button>(R.id.tombol_ubah_alamat).setOnClickListener { tampilSetup() }
        findViewById<Button>(R.id.tombol_sematkan).setOnClickListener { sematkan() }
        findViewById<Button>(R.id.tombol_periksa_lagi).setOnClickListener { periksaPerangkat() }

        siapkanWeb()
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            onBackInvokedDispatcher.registerOnBackInvokedCallback(OnBackInvokedDispatcher.PRIORITY_DEFAULT) {
                tanganiKembali()
            }
        }

        alamat = prefs.getString(KUNCI_ALAMAT, null) ?: AlamatServer.normalisasi(BuildConfig.SERVER_BAWAAN)
        tersimpan = savedInstanceState?.let { web.restoreState(it) } != null
        // Halaman server baru dimuat setelah HP lolos pemeriksaan (EB-08).
        panelMuat.visibility = View.VISIBLE
        periksaPerangkat()
    }

    private fun periksaPerangkat() {
        val konteks = applicationContext
        if (pelaksana.isShutdown) return
        pelaksana.execute {
            val temuan = PemeriksaanPerangkat.periksa(konteks)
            utama.post { if (!isDestroyed) hasilPeriksa(temuan) }
        }
    }

    private fun hasilPeriksa(dasar: List<Temuan>) {
        val temuan = if (isInMultiWindowMode) dasar + Temuan(Temuan.Jenis.MULTI_WINDOW) else dasar
        if (temuan.isNotEmpty()) {
            if (!terblokir) {
                terblokir = true
                // Pemeriksaan gagal di tengah ujian: soal ditutup dan pengawas melihatnya sebagai blur.
                laporKeHalaman("blur")
            }
            daftarPerangkat.text = temuan.joinToString("\n\n") { "• " + pesanTemuan(it) }
            panelMuat.visibility = View.GONE
            panelPerangkat.visibility = View.VISIBLE
            findViewById<Button>(R.id.tombol_periksa_lagi).requestFocus()
            return
        }
        terblokir = false
        panelPerangkat.visibility = View.GONE
        if (!halamanDimulai) {
            halamanDimulai = true
            val awal = alamat
            when {
                awal == null -> tampilSetup()
                tersimpan -> tampilWeb()
                else -> buka(AlamatServer.urlMasuk(awal))
            }
        }
    }

    private fun pesanTemuan(t: Temuan): String = when (t.jenis) {
        Temuan.Jenis.AKSESIBILITAS -> getString(R.string.temuan_aksesibilitas, t.detail.orEmpty())
        Temuan.Jenis.OPSI_PENGEMBANG -> getString(R.string.temuan_opsi_pengembang)
        Temuan.Jenis.DEBUG_USB -> getString(R.string.temuan_debug_usb)
        Temuan.Jenis.ROOT -> getString(R.string.temuan_root)
        Temuan.Jenis.EMULATOR -> getString(R.string.temuan_emulator)
        Temuan.Jenis.HOOK -> getString(R.string.temuan_hook)
        Temuan.Jenis.DEBUGGABLE -> getString(R.string.temuan_debuggable)
        Temuan.Jenis.LAYAR_EKSTERNAL -> getString(R.string.temuan_layar_eksternal)
        Temuan.Jenis.MULTI_WINDOW -> getString(R.string.temuan_multi_window)
        Temuan.Jenis.DEBUGGER -> getString(R.string.temuan_debugger)
        Temuan.Jenis.RUANG_TIRUAN -> getString(R.string.temuan_ruang_tiruan)
    }

    @SuppressLint("SetJavaScriptEnabled", "JavascriptInterface")
    private fun siapkanWeb() {
        WebView.setWebContentsDebuggingEnabled(BuildConfig.DEBUG)
        web.settings.apply {
            javaScriptEnabled = true
            domStorageEnabled = true
            allowFileAccess = false
            allowContentAccess = false
            setGeolocationEnabled(false)
            setSupportMultipleWindows(false)
            javaScriptCanOpenWindowsAutomatically = false
            setSupportZoom(false)
            builtInZoomControls = false
            displayZoomControls = false
            mixedContentMode = WebSettings.MIXED_CONTENT_NEVER_ALLOW
            userAgentString = "$userAgentString $PENANDA_UA/${BuildConfig.VERSION_NAME}"
        }
        // Sentuhan ditolak bila ada jendela lain (overlay) menutupi WebView.
        web.filterTouchesWhenObscured = true
        // Layanan isi-otomatis dan penangkap isi layar (Android 8+/11+) tidak boleh membaca atau mengisi halaman ujian.
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            window.decorView.importantForAutofill = View.IMPORTANT_FOR_AUTOFILL_NO_EXCLUDE_DESCENDANTS
        }
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            window.decorView.importantForContentCapture = View.IMPORTANT_FOR_CONTENT_CAPTURE_NO_EXCLUDE_DESCENDANTS
        }
        web.addJavascriptInterface(Jembatan(), NAMA_JEMBATAN)
        web.setDownloadListener { _, _, _, _, _ -> beriTahu(R.string.blok_unduhan) }
        // Saat kunci: tekan lama tidak membuka seleksi teks, menu salin, atau "telusuri".
        web.setOnLongClickListener { kunci }
        web.isLongClickable = true

        web.webChromeClient = object : WebChromeClient() {
            override fun onPermissionRequest(request: PermissionRequest) {
                request.deny()
            }

            override fun onShowFileChooser(
                webView: WebView,
                filePathCallback: ValueCallback<Array<android.net.Uri>>,
                fileChooserParams: FileChooserParams,
            ): Boolean {
                filePathCallback.onReceiveValue(null)
                return true
            }
        }

        web.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                val server = alamat ?: return true
                if (AlamatServer.samaAsal(server, request.url.toString())) {
                    return false
                }
                if (request.isForMainFrame) {
                    beriTahu(R.string.blok_tautan_luar)
                }
                return true
            }

            override fun onPageStarted(view: WebView, url: String, favicon: android.graphics.Bitmap?) {
                muat.visibility = View.VISIBLE
                // Redirect server ke luar tidak lewat shouldOverrideUrlLoading pada semua versi.
                val server = alamat
                if (server != null && !AlamatServer.samaAsal(server, url)) {
                    view.stopLoading()
                    beriTahu(R.string.blok_tautan_luar)
                    return
                }
                if (kunci && !AlamatServer.halamanUjian(url)) {
                    lepasKunci()
                }
            }

            override fun onPageFinished(view: WebView, url: String) {
                muat.visibility = View.GONE
                val server = alamat
                if (!terblokir && server != null && AlamatServer.samaAsal(server, url) && panelMuat.visibility == View.VISIBLE) {
                    utama.removeCallbacks(batasMuat)
                    tampilWeb()
                }
            }

            override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceError) {
                if (request.isForMainFrame) {
                    tampilGalat()
                }
            }

            override fun onRenderProcessGone(view: WebView, detail: RenderProcessGoneDetail): Boolean {
                // Renderer WebView mati (memori habis): buat ulang Activity; jawaban aman di antrean localStorage.
                recreate()
                return true
            }
        }
    }

    /** Dipanggil ujian.js. Metode berjalan di thread jembatan; semua kerja dipindah ke thread UI. */
    private inner class Jembatan {
        @JavascriptInterface
        fun mulaiKunci() {
            utama.post {
                val url = web.url ?: return@post
                val server = alamat ?: return@post
                if (AlamatServer.samaAsal(server, url) && AlamatServer.halamanUjian(url)) {
                    masukKunci()
                }
            }
        }

        @JavascriptInterface
        fun selesaiKunci() {
            utama.post {
                val url = web.url ?: return@post
                if (Kunci.bolehLepasDariJembatan(AlamatServer.halamanUjian(url))) {
                    lepasKunci()
                }
            }
        }

        @JavascriptInterface
        fun versi(): String = BuildConfig.VERSION_NAME

        /**
         * Bukti APK asli (EB-07, G-127): hasil dikirim ke window.CBTGoUjianBukti({rantai:[...]})
         * atau ({}) bila gagal. Hanya untuk halaman di server yang dibuka APK; tantangan diikat
         * ke asal server itu sehingga halaman dari server lain tidak bisa memakai buktinya.
         */
        @JavascriptInterface
        fun buktikan(nonce: String) {
            utama.post {
                val url = web.url
                val server = alamat
                val asal = server?.let { BuktiAplikasi.asal(it) }
                if (url == null || server == null || asal == null ||
                    !AlamatServer.samaAsal(server, url) || !BuktiAplikasi.nonceSah(nonce)
                ) {
                    kirimBukti(emptyList())
                    return@post
                }
                val tantangan = BuktiAplikasi.tantangan(asal, nonce)
                if (pelaksana.isShutdown) return@post
                pelaksana.execute {
                    val rantai = try {
                        BuktiAplikasi.buatRantai(tantangan)
                    } catch (_: Exception) {
                        // HP tanpa dukungan attestation atau Keystore bermasalah: server tidak menerima apa pun.
                        emptyList()
                    }
                    utama.post { if (!isDestroyed) kirimBukti(rantai) }
                }
            }
        }
    }

    private fun kirimBukti(rantai: List<String>) {
        val hasil = JSONObject()
        if (rantai.isNotEmpty()) hasil.put("rantai", JSONArray(rantai))
        web.evaluateJavascript("window.CBTGoUjianBukti && window.CBTGoUjianBukti($hasil)", null)
    }

    private fun masukKunci() {
        if (kunci) {
            terapkanKunci()
            return
        }
        kunci = true
        pernahTersemat = false
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        kosongkanPapanKlip()
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            window.setHideOverlayWindows(true)
        }
        terapkanKunci()
        utama.removeCallbacks(periksaSematan)
        utama.post(periksaSematan)
        utama.removeCallbacks(periksaBerkala)
        utama.postDelayed(periksaBerkala, JEDA_PERIKSA_PERANGKAT_MS)
    }

    private fun terapkanKunci() {
        sembunyikanBilahSistem(true)
        if (!tersematkan()) {
            sematkan()
        }
    }

    private fun lepasKunci() {
        if (!kunci) return
        kunci = false
        pernahTersemat = false
        utama.removeCallbacks(periksaSematan)
        utama.removeCallbacks(periksaBerkala)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            window.setHideOverlayWindows(false)
        }
        window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        panelSematkan.visibility = View.GONE
        sembunyikanBilahSistem(false)
        if (tersematkan()) {
            try {
                stopLockTask()
            } catch (_: RuntimeException) {
                // Tidak dalam lock task milik app ini.
            }
        }
    }

    private fun sematkan() {
        // Dialog sematan sistem (Samsung: "Aktifkan Sematkan jendela", hanya pertama kali) menjeda
        // Activity; WebView lalu memicu visibilitychange. Halaman dijeda dulu agar itu tidak dihitung.
        mintaSematkan = true
        jedaHalaman(true)
        try {
            startLockTask()
        } catch (_: RuntimeException) {
            // Perangkat menolak lock task (mis. profil kerja); jalur pelanggaran tetap aktif.
            akhiriMintaSematkan()
            return
        }
        utama.postDelayed({
            // Tanpa dialog (sudah diizinkan sebelumnya) fokus tidak pernah hilang: akhiri jeda di sini.
            if (mintaSematkan && (hasWindowFocus() || tersematkan())) {
                akhiriMintaSematkan()
            }
            perbaruiPanelSematkan()
        }, JEDA_CEK_SEMAT_MS)
    }

    private fun akhiriMintaSematkan() {
        mintaSematkan = false
        jedaHalaman(false)
    }

    private fun jedaHalaman(jeda: Boolean) {
        web.evaluateJavascript("window.CBTGoUjianJeda && window.CBTGoUjianJeda($jeda)", null)
    }

    private fun tersematkan(): Boolean {
        val am = getSystemService(ACTIVITY_SERVICE) as ActivityManager
        return am.lockTaskModeState != ActivityManager.LOCK_TASK_MODE_NONE
    }

    private fun perbaruiPanelSematkan() {
        panelSematkan.visibility = if (kunci && !tersematkan()) View.VISIBLE else View.GONE
    }

    private fun kosongkanPapanKlip() {
        val papan = getSystemService(CLIPBOARD_SERVICE) as ClipboardManager
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            papan.clearPrimaryClip()
        } else {
            papan.setPrimaryClip(ClipData.newPlainText("", ""))
        }
    }

    @Suppress("DEPRECATION")
    private fun sembunyikanBilahSistem(sembunyi: Boolean) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            val ctl = window.insetsController ?: return
            if (sembunyi) {
                ctl.systemBarsBehavior = WindowInsetsController.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
                ctl.hide(WindowInsets.Type.systemBars())
            } else {
                ctl.show(WindowInsets.Type.systemBars())
            }
        } else {
            window.decorView.systemUiVisibility = if (sembunyi) {
                View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY or View.SYSTEM_UI_FLAG_FULLSCREEN or
                    View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
            } else {
                View.SYSTEM_UI_FLAG_VISIBLE
            }
        }
    }

    /** Teruskan ke pelanggaran.js (jenis yang sudah ada); dedup/cooldown dan antrean offline diurus di sana. */
    private fun laporKeHalaman(jenis: String) {
        if (!kunci) return
        web.evaluateJavascript("window.CBTGoUjianLapor && window.CBTGoUjianLapor('$jenis')", null)
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (!kunci) return
        if (hasFocus) {
            if (mintaSematkan) {
                akhiriMintaSematkan()
                perbaruiPanelSematkan()
            }
            terapkanKunciTanpaMinta()
        } else if (dilanjutkan && !mintaSematkan) {
            // Bilah notifikasi ditarik, dialog sistem, atau jendela lain di atas aplikasi.
            laporKeHalaman(Kunci.jenisKeluar(tersematkan(), "blur"))
        }
    }

    private fun terapkanKunciTanpaMinta() {
        sembunyikanBilahSistem(true)
        perbaruiPanelSematkan()
    }

    private fun buka(url: String) {
        utama.removeCallbacks(batasMuat)
        web.stopLoading()
        web.visibility = View.VISIBLE
        panelSetup.visibility = View.GONE
        panelGalat.visibility = View.GONE
        panelMuat.visibility = View.VISIBLE
        muat.visibility = View.VISIBLE
        utama.postDelayed(batasMuat, BATAS_MUAT_MS)
        web.loadUrl(url)
    }

    private fun tampilWeb() {
        panelMuat.visibility = View.GONE
        panelSetup.visibility = View.GONE
        panelGalat.visibility = View.GONE
        web.visibility = View.VISIBLE
    }

    private fun tampilSetup() {
        utama.removeCallbacks(batasMuat)
        web.stopLoading()
        web.visibility = View.GONE
        muat.visibility = View.GONE
        panelMuat.visibility = View.GONE
        panelGalat.visibility = View.GONE
        panelSetup.visibility = View.VISIBLE
        galatAlamat.visibility = View.GONE
        isianAlamat.setText(alamat?.removeSuffix("/")?.removePrefix("http://") ?: "")
        isianAlamat.setSelection(isianAlamat.text.length)
        isianAlamat.requestFocus()
    }

    private fun tampilGalat() {
        utama.removeCallbacks(batasMuat)
        web.stopLoading()
        web.visibility = View.GONE
        muat.visibility = View.GONE
        panelMuat.visibility = View.GONE
        panelSetup.visibility = View.GONE
        panelGalat.visibility = View.VISIBLE
        teksAlamatDicoba.text = getString(R.string.galat_alamat, alamat ?: "")
        findViewById<Button>(R.id.tombol_coba_lagi).requestFocus()
    }

    private fun simpanAlamat() {
        val baru = AlamatServer.normalisasi(isianAlamat.text.toString())
        if (baru == null) {
            galatAlamat.visibility = View.VISIBLE
            isianAlamat.requestFocus()
            return
        }
        prefs.edit().putString(KUNCI_ALAMAT, baru).apply()
        if (baru != alamat) {
            web.clearHistory()
        }
        alamat = baru
        buka(AlamatServer.urlMasuk(baru))
    }

    private fun beriTahu(pesan: Int) {
        Toast.makeText(this, pesan, Toast.LENGTH_LONG).show()
    }

    private fun tanganiKembali() {
        if (kunci) {
            // EB-02: dialog PIN keluar di halaman ujian; halaman lama tanpa dialog = tolak saja.
            web.evaluateJavascript(
                "window.CBTGoUjianMintaKeluar ? (window.CBTGoUjianMintaKeluar(), 1) : 0",
            ) { hasil -> if (hasil != "1") beriTahu(R.string.blok_kembali) }
            return
        }
        if (web.visibility == View.VISIBLE && web.canGoBack()) {
            web.goBack()
            return
        }
        moveTaskToBack(true)
    }

    // Android 7-12: tombol kembali masih lewat onBackPressed; Android 13+ memakai callback di onCreate.
    @SuppressLint("GestureBackNavigation", "MissingSuperCall")
    @Deprecated("Hanya untuk Android 7-12")
    override fun onBackPressed() {
        tanganiKembali()
    }

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        web.saveState(outState)
    }

    override fun onResume() {
        super.onResume()
        dilanjutkan = true
        web.onResume()
        if (kunci) {
            terapkanKunciTanpaMinta()
            // Kembali ke aplikasi tanpa sematan (dialog ditolak): minta lagi tanpa menunggu tombol.
            if (!mintaSematkan && !tersematkan()) {
                sematkan()
            }
        }
        // Pengguna bisa mengubah pengaturan (aksesibilitas, opsi pengembang) lalu kembali ke aplikasi.
        if (halamanDimulai) periksaPerangkat()
    }

    // Saat kunci ujian aktif, tutup paksa bilah aksi teks (Salin/Tempel/Telusuri/Terjemahkan).
    override fun onActionModeStarted(mode: ActionMode?) {
        if (kunci) {
            mode?.finish()
            return
        }
        super.onActionModeStarted(mode)
    }

    @Deprecated("Dipertahankan untuk kompatibilitas Android 7+")
    override fun onMultiWindowModeChanged(isInMultiWindowMode: Boolean) {
        @Suppress("DEPRECATION")
        super.onMultiWindowModeChanged(isInMultiWindowMode)
        if (halamanDimulai) periksaPerangkat()
    }

    override fun onPause() {
        dilanjutkan = false
        // Lapor sebelum WebView dijeda; layar mati (tombol daya) juga memicu onPause dan
        // tetap dihitung, sama seperti visibilitychange di browser.
        if (kunci && !mintaSematkan) {
            laporKeHalaman(Kunci.jenisKeluar(tersematkan(), "pindah_tab"))
        }
        web.onPause()
        super.onPause()
    }

    override fun onStop() {
        // Activity tertutup penuh (Home/aplikasi lain) saat dialog sematan tampil: jeda tidak
        // boleh jadi celah, jadi tetap dihitung pindah aplikasi.
        if (kunci && mintaSematkan) {
            akhiriMintaSematkan()
            laporKeHalaman(Kunci.jenisKeluar(tersematkan(), "pindah_tab"))
        }
        super.onStop()
    }

    override fun onDestroy() {
        utama.removeCallbacksAndMessages(null)
        pelaksana.shutdownNow()
        web.destroy()
        super.onDestroy()
    }

    companion object {
        const val PENANDA_UA = "CBTGoUjian"
        private const val NAMA_JEMBATAN = "CBTGoUjian"
        private const val PREFS = "cbt_ujian"
        private const val KUNCI_ALAMAT = "alamat_server"
        private const val BATAS_MUAT_MS = 15_000L
        private const val JEDA_CEK_SEMAT_MS = 1_500L
        private const val JEDA_PERIKSA_SEMAT_MS = 1_000L
        private const val JEDA_PERIKSA_PERANGKAT_MS = 10_000L
    }
}
