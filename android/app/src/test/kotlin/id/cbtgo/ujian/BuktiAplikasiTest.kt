package id.cbtgo.ujian

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class BuktiAplikasiTest {
    /** Vektor bersama dengan TestTantanganBuktiVektorBersama di internal/perangkat/bukti_test.go. */
    @Test
    fun tantanganSamaDenganServer() {
        val hex = BuktiAplikasi.tantangan("192.168.1.10:8080", "abc_-123").joinToString("") { "%02x".format(it) }
        assertEquals("c9316bf58bdb18f2efb2cabb164a460dc8709fcf16e62f9f1f678d0e0647675d", hex)
    }

    /** Sama dengan TestAsalServer: Host request di server harus menghasilkan asal yang sama. */
    @Test
    fun asalServer() {
        assertEquals("192.168.1.10:8080", BuktiAplikasi.asal("http://192.168.1.10:8080/"))
        assertEquals("192.168.1.10:80", BuktiAplikasi.asal("http://192.168.1.10/"))
        assertEquals("cbt.sekolah:443", BuktiAplikasi.asal("https://CBT.Sekolah/"))
        assertEquals("::1:8080", BuktiAplikasi.asal("http://[::1]:8080/"))
        assertEquals("127.0.0.1:8080", BuktiAplikasi.asal("http://127.0.0.1:8080/"))
        assertNull(BuktiAplikasi.asal("ftp://192.168.1.10/"))
        assertNull(BuktiAplikasi.asal("bukan alamat"))
    }

    @Test
    fun nonceHanyaBase64Url() {
        assertTrue(BuktiAplikasi.nonceSah("AbC09_-xyz"))
        assertFalse(BuktiAplikasi.nonceSah(""))
        assertFalse(BuktiAplikasi.nonceSah("a'); alert(1); ('"))
        assertFalse(BuktiAplikasi.nonceSah("a".repeat(129)))
        assertFalse(BuktiAplikasi.nonceSah("é"))
    }
}
