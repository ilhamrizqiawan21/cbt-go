package id.cbtgo.ujian

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class AlamatServerTest {
    @Test
    fun normalisasiAlamatSah() {
        val kasus = mapOf(
            "192.168.1.10:8080" to "http://192.168.1.10:8080/",
            "192.168.1.10" to "http://192.168.1.10/",
            "http://cbt.sekolah.lan" to "http://cbt.sekolah.lan/",
            "https://cbt.mtsn1.sch.id/" to "https://cbt.mtsn1.sch.id/",
            "  HTTP://CBT.Sekolah.LAN:8080  " to "http://cbt.sekolah.lan:8080/",
            "http://10.0.0.5:65535/" to "http://10.0.0.5:65535/",
        )
        for ((masukan, harap) in kasus) {
            assertEquals("masukan '$masukan'", harap, AlamatServer.normalisasi(masukan))
        }
    }

    @Test
    fun tolakAlamatTidakSah() {
        val kasus = listOf(
            "",
            "   ",
            "http://",
            "ftp://192.168.1.10",
            "javascript:alert(1)",
            "file:///sdcard/ujian.html",
            "http://guru:rahasia@192.168.1.10",
            "http://192.168.1.10/admin",
            "http://192.168.1.10/?x=1",
            "http://192.168.1.10/#ujian",
            "http://192.168.1.10:0",
            "http://192.168.1.10:70000",
            "http://ser ver.lan",
        )
        for (masukan in kasus) {
            assertNull("masukan '$masukan' harus ditolak", AlamatServer.normalisasi(masukan))
        }
    }

    // EB-02: navigasi hanya ke server yang sama (skema, host, port persis).
    @Test
    fun samaAsal() {
        val server = "http://192.168.1.10:8080/"
        val boleh = listOf(
            "http://192.168.1.10:8080/",
            "http://192.168.1.10:8080/siswa/sesi/12",
            "HTTP://192.168.1.10:8080/login?x=1#a",
        )
        val tolak = listOf(
            "http://192.168.1.10/",
            "http://192.168.1.10:8081/",
            "https://192.168.1.10:8080/",
            "http://192.168.1.100:8080/",
            "http://192.168.1.10.evil.com:8080/",
            "http://evil.com/?u=http://192.168.1.10:8080/",
            "http://x@192.168.1.10:8080/",
            "intent://scan/#Intent;scheme=zxing;end",
            "tel:08123",
            "file:///sdcard/a.html",
            "javascript:alert(1)",
            "",
        )
        for (url in boleh) assertTrue("'$url' harus boleh", AlamatServer.samaAsal(server, url))
        for (url in tolak) assertFalse("'$url' harus ditolak", AlamatServer.samaAsal(server, url))
        assertTrue(AlamatServer.samaAsal("https://cbt.sch.id/", "https://cbt.sch.id:443/a"))
        assertTrue(AlamatServer.samaAsal("http://cbt.lan/", "http://cbt.lan:80/a"))
    }

    // EB-02: kunci ujian hanya berlaku di halaman sesi ujian siswa.
    @Test
    fun halamanUjian() {
        assertTrue(AlamatServer.halamanUjian("http://192.168.1.10:8080/siswa/sesi/12"))
        assertTrue(AlamatServer.halamanUjian("http://192.168.1.10:8080/siswa/sesi/12?x=1"))
        assertFalse(AlamatServer.halamanUjian("http://192.168.1.10:8080/siswa/ujian/3"))
        assertFalse(AlamatServer.halamanUjian("http://192.168.1.10:8080/siswa/sesi/"))
        assertFalse(AlamatServer.halamanUjian("http://192.168.1.10:8080/siswa"))
        assertFalse(AlamatServer.halamanUjian("bukan url"))
    }

    @Test
    fun urlMasukLangsungKeLoginSiswa() {
        assertEquals("http://192.168.1.10:8080/siswa/login", AlamatServer.urlMasuk("http://192.168.1.10:8080/"))
        assertEquals("http://192.168.1.10:8080/siswa/login", AlamatServer.urlMasuk("192.168.1.10:8080"))
        assertEquals("https://cbt.mtsn1.sch.id/siswa/login", AlamatServer.urlMasuk("https://cbt.mtsn1.sch.id/"))
    }
}
