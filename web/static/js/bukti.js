// Bukti APK asli (EB-07, G-127). Halaman gerbang di APK sekolah: minta tantangan ke server,
// minta APK membuat kunci Android Keystore dengan attestation atas tantangan itu
// (CBTGoUjian.buktikan -> window.CBTGoUjianBukti), kirim rantai sertifikat, lalu muat ulang.
(function () {
  "use strict";
  var akar = document.querySelector("[data-bukti]");
  if (!akar) return;
  var judul = akar.querySelector("[data-bukti-judul]");
  var pesan = akar.querySelector("[data-bukti-pesan]");
  var ikon = akar.querySelector("[data-bukti-ikon]");
  var ulang = akar.querySelector("[data-bukti-ulang]");
  var unduh = akar.querySelector("[data-bukti-unduh]");
  var BATAS_APK_MS = 30000;
  var jalan = false;

  function ganti(href) {
    var use = ikon && ikon.querySelector("use");
    if (!use) return;
    var a = use.getAttribute("href") || "";
    use.setAttribute("href", a.replace(/#.*$/, "#" + href));
  }

  function gagal(teksJudul, teksPesan, bolehUlang, perluUnduh) {
    jalan = false;
    judul.textContent = teksJudul;
    pesan.textContent = teksPesan;
    ikon.classList.remove("ikon-putar-terus");
    ganti("i-triangle-alert");
    akar.dataset.keadaan = "galat";
    ulang.hidden = !bolehUlang;
    unduh.hidden = !perluUnduh;
    if (bolehUlang) ulang.focus();
  }

  function memeriksa() {
    judul.textContent = "Memeriksa aplikasi ujian";
    pesan.textContent = "Sekolah memastikan aplikasi ini asli dan sistem HP tidak diubah. Biasanya selesai dalam beberapa detik.";
    ikon.classList.add("ikon-putar-terus");
    ganti("i-loader-circle");
    delete akar.dataset.keadaan;
    ulang.hidden = true;
    unduh.hidden = true;
  }

  function bacaGalat(res) {
    return res.json().then(function (v) {
      return (v && v.error && v.error.pesan) || "";
    }, function () { return ""; });
  }

  function mintaAPK(nonce) {
    return new Promise(function (selesai, tolak) {
      var batas = setTimeout(function () {
        window.CBTGoUjianBukti = null;
        tolak(new Error("waktu"));
      }, BATAS_APK_MS);
      window.CBTGoUjianBukti = function (hasil) {
        clearTimeout(batas);
        window.CBTGoUjianBukti = null;
        if (hasil && hasil.rantai && hasil.rantai.length) selesai(hasil.rantai);
        else tolak(new Error("apk"));
      };
      window.CBTGoUjian.buktikan(nonce);
    });
  }

  function periksa() {
    if (jalan) return;
    var jembatan = window.CBTGoUjian;
    if (!jembatan || typeof jembatan.buktikan !== "function") {
      gagal("Perbarui aplikasi ujian", "Versi aplikasi ini belum mendukung pemeriksaan keamanan. Unduh dan pasang versi terbaru dari sekolah.", false, true);
      return;
    }
    jalan = true;
    memeriksa();
    fetch("/api/aplikasi/tantangan", { method: "POST", credentials: "same-origin" })
      .then(function (res) {
        if (!res.ok) return bacaGalat(res).then(function (p) { throw { pesan: p }; });
        return res.json();
      })
      .then(function (v) { return mintaAPK(v.nonce); })
      .then(function (rantai) {
        return fetch("/api/aplikasi/bukti", {
          method: "POST",
          credentials: "same-origin",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ rantai: rantai })
        });
      })
      .then(function (res) {
        if (res.ok) {
          judul.textContent = "Aplikasi terverifikasi";
          pesan.textContent = "Membuka halaman ujian.";
          ikon.classList.remove("ikon-putar-terus");
          ganti("i-circle-check");
          window.location.reload();
          return;
        }
        return bacaGalat(res).then(function (p) {
          gagal("HP belum bisa dipakai ujian", p || "Pemeriksaan gagal. Coba lagi atau hubungi pengawas.", true, false);
        });
      })
      .catch(function (e) {
        if (e && e.pesan) {
          gagal("Pemeriksaan gagal", e.pesan, true, false);
        } else if (e && e.message === "apk") {
          gagal("HP belum bisa dipakai ujian", "HP ini tidak dapat membuat bukti keamanan. Kerjakan ujian dengan HP lain atau hubungi pengawas.", true, false);
        } else {
          gagal("Pemeriksaan terputus", "Sambungan ke server ujian terputus atau terlalu lama. Pastikan HP terhubung ke Wi-Fi sekolah, lalu periksa lagi.", true, false);
        }
      });
  }

  ulang.addEventListener("click", periksa);
  periksa();
})();
