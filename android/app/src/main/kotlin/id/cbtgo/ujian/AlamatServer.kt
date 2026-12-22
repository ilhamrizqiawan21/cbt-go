package id.cbtgo.ujian

import java.net.URI
import java.net.URISyntaxException
import java.util.Locale

object AlamatServer {
    /**
     * Bentuk baku alamat server cbt-go ("http(s)://host[:port]/"), atau null bila tidak sah.
     * Tanpa skema dianggap http (server LAN, G-032). Path selain "/", query, fragmen, dan
     * userinfo ditolak supaya APK selalu membuka akar server, bukan halaman sembarang.
     */
    fun normalisasi(masukan: String): String? {
        var teks = masukan.trim()
        if (teks.isEmpty() || teks.any { it.isWhitespace() }) return null
        if (!teks.contains("://")) teks = "http://$teks"

        val uri = try {
            URI(teks)
        } catch (_: URISyntaxException) {
            return null
        }
        val skema = uri.scheme?.lowercase(Locale.ROOT) ?: return null
        if (skema != "http" && skema != "https") return null
        val host = uri.host?.lowercase(Locale.ROOT) ?: return null
        if (uri.rawUserInfo != null || uri.rawQuery != null || uri.rawFragment != null) return null
        val path = uri.rawPath ?: ""
        if (path != "" && path != "/") return null
        val port = uri.port
        if (port != -1 && port !in 1..65535) return null

        return if (port == -1) "$skema://$host/" else "$skema://$host:$port/"
    }

    /**
     * True bila url berada di server yang sama dengan alamat server (skema, host, dan port
     * persis; port bawaan 80/443 disamakan). Userinfo selalu ditolak. Dipakai untuk menolak
     * tautan, redirect, dan popup ke luar server ujian (EB-02).
     */
    fun samaAsal(server: String, url: String): Boolean {
        val a = asal(server) ?: return false
        val b = asal(url) ?: return false
        return a == b
    }

    /** URL awal aplikasi siswa agar langsung menuju form login siswa, bukan landing portal. */
    fun urlMasuk(server: String): String {
        val dasar = normalisasi(server) ?: server.trimEnd('/') + "/"
        return "${dasar}siswa/login"
    }

    /** True bila url adalah halaman sesi ujian siswa (/siswa/sesi/{id}); kunci hanya berlaku di sana. */
    fun halamanUjian(url: String): Boolean {
        val uri = try {
            URI(url)
        } catch (_: URISyntaxException) {
            return false
        }
        val bagian = (uri.rawPath ?: return false).trim('/').split('/')
        return bagian.size == 3 && bagian[0] == "siswa" && bagian[1] == "sesi" &&
            bagian[2].isNotEmpty() && bagian[2].all { it.isDigit() }
    }

    private fun asal(url: String): Triple<String, String, Int>? {
        val uri = try {
            URI(url.trim())
        } catch (_: URISyntaxException) {
            return null
        }
        val skema = uri.scheme?.lowercase(Locale.ROOT) ?: return null
        if (skema != "http" && skema != "https") return null
        if (uri.rawUserInfo != null) return null
        val host = uri.host?.lowercase(Locale.ROOT) ?: return null
        val port = when {
            uri.port != -1 -> uri.port
            skema == "https" -> 443
            else -> 80
        }
        return Triple(skema, host, port)
    }
}
