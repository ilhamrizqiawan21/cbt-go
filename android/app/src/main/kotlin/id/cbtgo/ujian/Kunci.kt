package id.cbtgo.ujian

/** Aturan kunci ujian yang tidak bergantung pada Android (dites unit). */
object Kunci {
    /**
     * Jenis pelanggaran untuk meninggalkan aplikasi saat kunci ujian aktif. Tanpa sematan layar
     * HP tidak dikunci ke aplikasi, jadi siswa yang menolak sematan lalu keluar-masuk aplikasi
     * diperlakukan sama dengan siswa yang melepas sematan (EB-06): ujian langsung dikunci,
     * bukan dihitung peringatan biasa.
     */
    fun jenisKeluar(tersemat: Boolean, biasa: String): String =
        if (tersemat) biasa else JENIS_LEPAS_SEMATAN

    /**
     * Jembatan JS tidak boleh melepas kunci saat WebView masih membuka halaman sesi ujian
     * (/siswa/sesi/{id}); pelepasan sah terjadi saat navigasi keluar halaman sesi
     * (mis. ke /siswa sesudah PIN keluar, /siswa/ujian/{id} sesudah kumpulkan, atau /siswa/login).
     */
    fun bolehLepasDariJembatan(halamanUjian: Boolean): Boolean = !halamanUjian

    const val JENIS_LEPAS_SEMATAN = "lepas_sematan"
}
