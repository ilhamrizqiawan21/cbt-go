package id.cbtgo.ujian

import org.junit.Assert.assertEquals
import org.junit.Test

class KunciTest {
    @Test
    fun keluarSaatTersematTetapJenisBiasa() {
        assertEquals("pindah_tab", Kunci.jenisKeluar(tersemat = true, biasa = "pindah_tab"))
        assertEquals("blur", Kunci.jenisKeluar(tersemat = true, biasa = "blur"))
    }

    @Test
    fun keluarTanpaSematanLangsungDikunci() {
        assertEquals("lepas_sematan", Kunci.jenisKeluar(tersemat = false, biasa = "pindah_tab"))
        assertEquals("lepas_sematan", Kunci.jenisKeluar(tersemat = false, biasa = "blur"))
    }
}
