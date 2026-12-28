package id.cbtgo.ujian

import java.io.File
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PemeriksaanPerangkatTest {
    private fun build(
        fingerprint: String = "samsung/crownltexx/crownlte:10/QP1A.190711.020/N960FXXSJFVC1:user/release-keys",
        model: String = "SM-N960F",
        manufacturer: String = "samsung",
        brand: String = "samsung",
        device: String = "crownlte",
        product: String = "crownltexx",
        hardware: String = "samsungexynos9810",
    ) = CiriBuild(fingerprint, model, manufacturer, brand, device, product, hardware)

    @Test
    fun hpAsliBukanEmulator() {
        assertFalse(PemeriksaanPerangkat.emulator(build()))
        assertFalse(
            PemeriksaanPerangkat.emulator(
                build(
                    fingerprint = "google/husky/husky:14/UQ1A.240205.002/11224170:user/release-keys",
                    model = "Pixel 8 Pro", manufacturer = "Google", brand = "google",
                    device = "husky", product = "husky", hardware = "husky",
                ),
            ),
        )
    }

    @Test
    fun emulatorDikenali() {
        val kasus = listOf(
            build(fingerprint = "generic/sdk_gphone64_x86_64/emu64xa:14/UE1A/1:userdebug/dev-keys", model = "sdk_gphone64_x86_64", product = "sdk_gphone64_x86_64", hardware = "ranchu"),
            build(fingerprint = "generic_x86/sdk_google_phone_x86/generic_x86:8.0.0/OSR1/1:user/release-keys", model = "Android SDK built for x86", hardware = "goldfish"),
            build(manufacturer = "Genymotion", model = "Pixel 3", hardware = "vbox86"),
            build(brand = "generic", device = "generic_x86"),
            build(hardware = "ranchu"),
        )
        for ((i, c) in kasus.withIndex()) {
            assertTrue("kasus $i", PemeriksaanPerangkat.emulator(c))
        }
    }

    @Test
    fun aksesibilitasSistemLolosPihakKetigaDitolak() {
        val layanan = listOf(
            LayananAksesibilitas("com.google.android.marvin.talkback", sistem = true),
            LayananAksesibilitas("com.samsung.android.accessibility.talkback", sistem = true),
            LayananAksesibilitas("com.example.autoclicker", sistem = false),
            LayananAksesibilitas("com.example.autoclicker", sistem = false),
            LayananAksesibilitas("org.contoh.pembaca", sistem = false),
        )
        assertEquals(listOf("com.example.autoclicker", "org.contoh.pembaca"), PemeriksaanPerangkat.layananAsing(layanan))
        assertTrue(PemeriksaanPerangkat.layananAsing(emptyList()).isEmpty())
    }

    @Test
    fun suDikenaliLewatJalur() {
        assertFalse(PemeriksaanPerangkat.adaSu { false })
        assertTrue(PemeriksaanPerangkat.adaSu { it == "/system/xbin/su" })
    }

    @Test
    fun petaProsesHook() {
        val bersih = """
            7a1c000000-7a1c200000 r-xp 00000000 07:00 123 /system/lib64/libart.so
            7a2d000000-7a2d100000 r--p 00000000 07:00 456 /system/lib64/libc.so
            7b00000000-7b00400000 r-xp 00000000 fd:03 789 /data/app/id.cbtgo.ujian-1/lib/arm64/libwebviewchromium_plat_support.so
        """.trimIndent()
        assertFalse(PemeriksaanPerangkat.petaMencurigakan(bersih))
        assertTrue(PemeriksaanPerangkat.petaMencurigakan("$bersih\n7c00000000-7c00100000 r-xp 0 00:00 0 /data/local/tmp/frida-agent-64.so"))
        assertTrue(PemeriksaanPerangkat.petaMencurigakan("7c00000000-7c00100000 r-xp 0 00:00 0 /system/framework/XposedBridge.jar"))
        assertTrue(PemeriksaanPerangkat.petaMencurigakan("/data/adb/modules/zygisk_lsposed/lib64/liblspd.so"))
    }

    @Test
    fun tracerPidTerbaca() {
        assertFalse(PemeriksaanPerangkat.ditelusuri("Name:\tid.cbtgo.ujian\nTracerPid:\t0\nUid:\t10234\n"))
        assertTrue(PemeriksaanPerangkat.ditelusuri("Name:\tid.cbtgo.ujian\nTracerPid:\t4821\nUid:\t10234\n"))
        assertFalse(PemeriksaanPerangkat.ditelusuri(""))
        assertFalse(PemeriksaanPerangkat.ditelusuri("NotTracerPid:\t9\n"))
    }

    @Test
    fun penggunaSekunderDariUid() {
        assertFalse(PemeriksaanPerangkat.penggunaSekunder(10234))
        assertFalse(PemeriksaanPerangkat.penggunaSekunder(1000))
        assertTrue(PemeriksaanPerangkat.penggunaSekunder(15_010_234)) // Secure Folder (pengguna 150)
        assertTrue(PemeriksaanPerangkat.penggunaSekunder(1_010_234)) // profil kerja (pengguna 10)
    }

    @Test
    fun direktoriDataTiruan() {
        val paket = "id.cbtgo.ujian"
        assertFalse(PemeriksaanPerangkat.dataDirTiruan("/data/user/0/$paket", paket))
        assertFalse(PemeriksaanPerangkat.dataDirTiruan("/data/data/$paket", paket))
        assertFalse(PemeriksaanPerangkat.dataDirTiruan("/mnt/expand/1a2b-3c4d/user/0/$paket", paket))
        assertTrue(PemeriksaanPerangkat.dataDirTiruan("/data/user/0/com.lbe.parallel.intl/virtual/data/user/0/$paket", paket))
        assertTrue(PemeriksaanPerangkat.dataDirTiruan("/data/user/0/id.cbtgo.ujian.palsu", paket))
        assertTrue(PemeriksaanPerangkat.dataDirTiruan("/sdcard/$paket", paket))
    }

    /** `<queries>` di manifest wajib memuat semua paket yang diperiksa; tanpa itu Android 11+ menyembunyikannya. */
    @Test
    fun daftarPaketSamaDenganManifest() {
        val manifest = File("src/main/AndroidManifest.xml").readText()
        val bagian = manifest.substringAfter("<queries>").substringBefore("</queries>")
        val diManifest = Regex("""<package android:name="([^"]+)"""").findAll(bagian).map { it.groupValues[1] }.toSet()
        assertEquals(PemeriksaanPerangkat.PAKET_TERLARANG.toSet(), diManifest)
    }
}
