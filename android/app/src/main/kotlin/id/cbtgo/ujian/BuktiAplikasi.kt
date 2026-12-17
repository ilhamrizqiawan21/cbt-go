package id.cbtgo.ujian

import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import java.net.URI
import java.net.URISyntaxException
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.MessageDigest
import java.security.spec.ECGenParameterSpec
import java.util.Locale

/**
 * Bukti APK asli lewat key attestation Android (EB-07, G-127). Server memberi nonce; APK
 * membuat kunci di Android Keystore dengan tantangan = SHA-256("CBTGoUjian-bukti-1|" + asal
 * + "|" + nonce), asal = host:port server yang dibuka APK. Chip keamanan HP menandatangani
 * rantai sertifikat berisi tantangan, paket + sidik tanda tangan APK, dan status boot; server
 * memeriksanya sampai akar Google (internal/perangkat/bukti.go). Rumus tantangan wajib sama
 * dengan perangkat.TantanganBukti; vektor uji bersama di BuktiAplikasiTest.
 */
object BuktiAplikasi {
    private const val ALIAS = "cbt_bukti_aplikasi"
    private const val AWALAN = "CBTGoUjian-bukti-1|"
    private const val MAKS_NONCE = 128

    /** "host:port" huruf kecil tanpa kurung IPv6, port bawaan 80/443 diisi; null bila tidak sah. */
    fun asal(alamatServer: String): String? {
        val uri = try {
            URI(alamatServer.trim())
        } catch (_: URISyntaxException) {
            return null
        }
        val skema = uri.scheme?.lowercase(Locale.ROOT) ?: return null
        if (skema != "http" && skema != "https") return null
        val host = uri.host?.lowercase(Locale.ROOT)?.removePrefix("[")?.removeSuffix("]") ?: return null
        val port = when {
            uri.port != -1 -> uri.port
            skema == "https" -> 443
            else -> 80
        }
        return "$host:$port"
    }

    /** Nonce dari server: base64url tanpa padding, panjang wajar. */
    fun nonceSah(nonce: String): Boolean =
        nonce.isNotEmpty() && nonce.length <= MAKS_NONCE &&
            nonce.all { it.isLetterOrDigit() && it.code < 128 || it == '-' || it == '_' }

    fun tantangan(asal: String, nonce: String): ByteArray =
        MessageDigest.getInstance("SHA-256").digest("$AWALAN$asal|$nonce".toByteArray(Charsets.UTF_8))

    /**
     * Membuat kunci EC baru dengan attestation atas tantangan, mengembalikan rantai sertifikat
     * (base64 DER, leaf lebih dulu), lalu menghapus kuncinya. Jalankan di thread latar: di
     * sebagian HP pembuatan kunci butuh beberapa detik.
     */
    fun buatRantai(tantangan: ByteArray): List<String> {
        val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        try {
            val gen = KeyPairGenerator.getInstance(KeyProperties.KEY_ALGORITHM_EC, "AndroidKeyStore")
            gen.initialize(
                KeyGenParameterSpec.Builder(ALIAS, KeyProperties.PURPOSE_SIGN)
                    .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1"))
                    .setDigests(KeyProperties.DIGEST_SHA256)
                    .setAttestationChallenge(tantangan)
                    .build(),
            )
            gen.generateKeyPair()
            val rantai = ks.getCertificateChain(ALIAS) ?: return emptyList()
            return rantai.map { Base64.encodeToString(it.encoded, Base64.NO_WRAP) }
        } finally {
            try {
                ks.deleteEntry(ALIAS)
            } catch (_: Exception) {
                // Kunci sekali pakai; gagal menghapus tidak memengaruhi bukti berikutnya (alias ditimpa).
            }
        }
    }
}
