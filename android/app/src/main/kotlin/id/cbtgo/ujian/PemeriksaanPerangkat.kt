package id.cbtgo.ujian

import android.accessibilityservice.AccessibilityServiceInfo
import android.content.Context
import android.content.pm.ApplicationInfo
import android.content.pm.PackageManager
import android.hardware.display.DisplayManager
import android.os.Build
import android.os.Debug
import android.os.Process
import android.provider.Settings
import android.view.accessibility.AccessibilityManager
import java.io.File
import java.net.InetSocketAddress
import java.net.Socket

/** Satu hal yang membuat HP ditolak ikut ujian (EB-07 lokal, EB-08). */
data class Temuan(val jenis: Jenis, val detail: String? = null) {
    enum class Jenis {
        AKSESIBILITAS,
        OPSI_PENGEMBANG,
        DEBUG_USB,
        ROOT,
        EMULATOR,
        HOOK,
        DEBUGGABLE,
        LAYAR_EKSTERNAL,
        MULTI_WINDOW,
        DEBUGGER,
        RUANG_TIRUAN,
    }
}

data class LayananAksesibilitas(val paket: String, val sistem: Boolean)

/** Ciri `android.os.Build` yang dibaca untuk mengenali emulator. */
data class CiriBuild(
    val fingerprint: String,
    val model: String,
    val manufacturer: String,
    val brand: String,
    val device: String,
    val product: String,
    val hardware: String,
)

/**
 * Pemeriksaan lingkungan HP sebelum dan selama ujian. Ini penghalang di sisi klien: APK yang
 * dipatch bisa melewatinya, jadi bukti yang mengikat ada di server (attestation, EB-07).
 * Fungsi murni dipisah dari pemanggilan Android agar bisa dites unit.
 *
 * Build debug melewati pemeriksaan yang memang dibutuhkan pengembang (opsi pengembang,
 * debug USB, debuggable, emulator); root, alat hook, dan aksesibilitas tetap diperiksa.
 */
object PemeriksaanPerangkat {
    /** Paket manajer root/hook yang dikenal. Harus sama dengan `<queries>` di AndroidManifest (dijaga tes). */
    val PAKET_TERLARANG = listOf(
        "com.topjohnwu.magisk",
        "io.github.vvb2060.magisk",
        "io.github.huskydg.magisk",
        "me.weishu.kernelsu",
        "eu.chainfire.supersu",
        "com.noshufou.android.su",
        "com.koushikdutta.superuser",
        "com.thirdparty.superuser",
        "de.robv.android.xposed.installer",
        "org.lsposed.manager",
        "io.github.lsposed.manager",
        "org.meowcat.edxposed.manager",
        "com.saurik.substrate",
    )

    private val JALUR_SU = listOf(
        "/system/bin/su",
        "/system/xbin/su",
        "/sbin/su",
        "/system/sd/xbin/su",
        "/system/bin/failsafe/su",
        "/data/local/su",
        "/data/local/bin/su",
        "/data/local/xbin/su",
        "/su/bin/su",
        "/system/app/Superuser.apk",
        "/system/app/SuperSU.apk",
    )

    private val POLA_HOOK = Regex("frida|xposed|lsposed|substrate|gum-js-loop|linjector", RegexOption.IGNORE_CASE)
    private val POLA_TRACER = Regex("""^TracerPid:\s*(\d+)""", RegexOption.MULTILINE)
    private const val PORT_FRIDA = 27042
    /** Android 11+: debugging nirkabel punya sakelar sendiri, terpisah dari `adb_enabled`. */
    private const val ADB_WIFI = "adb_wifi_enabled"
    private const val LEBAR_UID_PENGGUNA = 100_000
    private const val BATAS_SOKET_MS = 150

    /** Dipanggil dari thread latar: ada pembacaan berkas dan soket. */
    fun periksa(context: Context): List<Temuan> {
        val debug = BuildConfig.DEBUG
        val hasil = mutableListOf<Temuan>()

        val asing = layananAsing(layananAksesibilitas(context))
        if (asing.isNotEmpty()) {
            hasil += Temuan(Temuan.Jenis.AKSESIBILITAS, asing.joinToString(", "))
        }
        if (!debug) {
            if (settingAktif(context, Settings.Global.DEVELOPMENT_SETTINGS_ENABLED)) {
                hasil += Temuan(Temuan.Jenis.OPSI_PENGEMBANG)
            }
            if (settingAktif(context, Settings.Global.ADB_ENABLED) || settingAktif(context, ADB_WIFI)) {
                hasil += Temuan(Temuan.Jenis.DEBUG_USB)
            }
            if (context.applicationInfo.flags and ApplicationInfo.FLAG_DEBUGGABLE != 0) {
                hasil += Temuan(Temuan.Jenis.DEBUGGABLE)
            }
            if (emulator(ciriBuild())) {
                hasil += Temuan(Temuan.Jenis.EMULATOR)
            }
            if (Debug.isDebuggerConnected() || ditelusuri(bacaStatusProses())) {
                hasil += Temuan(Temuan.Jenis.DEBUGGER)
            }
        }
        if (penggunaSekunder(Process.myUid()) || dataDirTiruan(context.applicationInfo.dataDir, context.packageName)) {
            hasil += Temuan(Temuan.Jenis.RUANG_TIRUAN)
        }
        if (root(context)) {
            hasil += Temuan(Temuan.Jenis.ROOT)
        }
        if (hook()) {
            hasil += Temuan(Temuan.Jenis.HOOK)
        }
        if (layarEksternal(context)) {
            hasil += Temuan(Temuan.Jenis.LAYAR_EKSTERNAL)
        }
        return hasil
    }

    // --- Fungsi murni (dites unit) ---

    /** Paket layanan aksesibilitas aktif yang bukan aplikasi sistem. Pembaca layar bawaan (TalkBack) lolos. */
    fun layananAsing(layanan: List<LayananAksesibilitas>): List<String> =
        layanan.filter { !it.sistem }.map { it.paket }.distinct()

    fun emulator(c: CiriBuild): Boolean {
        val f = c.fingerprint.lowercase()
        val m = c.model.lowercase()
        val p = c.product.lowercase()
        val h = c.hardware.lowercase()
        return f.startsWith("generic") || f.startsWith("unknown") ||
            f.contains("emulator") || f.contains("sdk_gphone") ||
            m.contains("emulator") || m.contains("android sdk built for") || m.contains("sdk_gphone") ||
            c.manufacturer.equals("Genymotion", ignoreCase = true) ||
            (c.brand.startsWith("generic", ignoreCase = true) && c.device.startsWith("generic", ignoreCase = true)) ||
            p.contains("sdk") || p.contains("emulator") || p.contains("simulator") ||
            h == "goldfish" || h == "ranchu" || h.contains("vbox")
    }

    fun adaSu(ada: (String) -> Boolean): Boolean = JALUR_SU.any(ada)

    fun petaMencurigakan(isiMaps: String): Boolean = POLA_HOOK.containsMatchIn(isiMaps)

    /** `/proc/self/status` memuat `TracerPid` bukan nol bila proses sedang di-ptrace (debugger, Frida, strace). */
    fun ditelusuri(isiStatus: String): Boolean =
        (POLA_TRACER.find(isiStatus)?.groupValues?.get(1)?.toLongOrNull() ?: 0L) > 0L

    /** UID di atas 100000 = bukan pengguna utama: Secure Folder, profil kerja, atau aplikasi kembar bawaan pabrikan. */
    fun penggunaSekunder(uid: Int): Boolean = uid / LEBAR_UID_PENGGUNA != 0

    /**
     * Aplikasi pengganda (VirtualApp, Parallel Space, dan sejenisnya) menjalankan APK ini di dalam
     * aplikasi lain sehingga direktori datanya bukan milik paket ini sendiri.
     */
    fun dataDirTiruan(dataDir: String, paket: String): Boolean {
        val p = Regex.escape(paket)
        val wajar = Regex("^(/data/data|/data/user/\\d+|/mnt/expand/[^/]+/user/\\d+)/$p/?$")
        return !wajar.matches(dataDir)
    }

    // --- Pembacaan Android ---

    private fun layananAksesibilitas(context: Context): List<LayananAksesibilitas> {
        val am = context.getSystemService(Context.ACCESSIBILITY_SERVICE) as AccessibilityManager
        return am.getEnabledAccessibilityServiceList(AccessibilityServiceInfo.FEEDBACK_ALL_MASK).mapNotNull {
            val info = it.resolveInfo?.serviceInfo ?: return@mapNotNull null
            val bendera = info.applicationInfo.flags
            val sistem = bendera and (ApplicationInfo.FLAG_SYSTEM or ApplicationInfo.FLAG_UPDATED_SYSTEM_APP) != 0
            LayananAksesibilitas(info.packageName, sistem)
        }
    }

    private fun settingAktif(context: Context, nama: String): Boolean =
        Settings.Global.getInt(context.contentResolver, nama, 0) != 0

    private fun ciriBuild() = CiriBuild(
        fingerprint = Build.FINGERPRINT.orEmpty(),
        model = Build.MODEL.orEmpty(),
        manufacturer = Build.MANUFACTURER.orEmpty(),
        brand = Build.BRAND.orEmpty(),
        device = Build.DEVICE.orEmpty(),
        product = Build.PRODUCT.orEmpty(),
        hardware = Build.HARDWARE.orEmpty(),
    )

    private fun root(context: Context): Boolean =
        Build.TAGS.orEmpty().contains("test-keys") ||
            adaSu { File(it).exists() } ||
            PAKET_TERLARANG.any { terpasang(context, it) }

    private fun terpasang(context: Context, paket: String): Boolean = try {
        context.packageManager.getPackageInfo(paket, 0)
        true
    } catch (_: PackageManager.NameNotFoundException) {
        false
    }

    private fun hook(): Boolean = petaProses() || kelasXposed() || portFridaTerbuka()

    private fun bacaStatusProses(): String = try {
        File("/proc/self/status").readText()
    } catch (_: Exception) {
        ""
    }

    private fun petaProses(): Boolean = try {
        petaMencurigakan(File("/proc/self/maps").readText())
    } catch (_: Exception) {
        false
    }

    private fun kelasXposed(): Boolean = try {
        Class.forName("de.robv.android.xposed.XposedBridge")
        true
    } catch (_: Throwable) {
        false
    }

    private fun portFridaTerbuka(): Boolean = try {
        Socket().use { it.connect(InetSocketAddress("127.0.0.1", PORT_FRIDA), BATAS_SOKET_MS) }
        true
    } catch (_: Exception) {
        false
    }

    /**
     * Layar presentasi (HDMI, Chromecast, mirroring). Layar sampul HP lipat bukan kategori
     * presentasi sehingga tidak ikut tertolak; perekaman layar sudah ditutup FLAG_SECURE.
     */
    private fun layarEksternal(context: Context): Boolean {
        val dm = context.getSystemService(Context.DISPLAY_SERVICE) as DisplayManager
        return dm.getDisplays(DisplayManager.DISPLAY_CATEGORY_PRESENTATION).isNotEmpty()
    }
}
