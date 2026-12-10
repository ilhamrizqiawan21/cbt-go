(function () {
  "use strict";

  // AC-03 (G-086): jalur lapor pelanggaran ke POST /api/sesi/{id}/pelanggaran.
  // Pemicu (pindah tab, salin, layar penuh) dipasang AC-04..06 lewat lapor(jenis).
  var JENIS_SAH = ["pindah_tab", "blur", "keluar_fullscreen", "copy_paste"];
  var JEDA_DEDUP_MS = 3000; // cermin sesi.JedaDedup
  var JEDA_KIRIM_MS = 3100; // > JedaDedup agar antrean offline tidak digabung server
  var MAKS_ANTRE = 20; // ujian.MaksBatasPelanggaran

  function jenisSah(jenis) {
    return JENIS_SAH.indexOf(jenis) !== -1;
  }

  function samaItem(a, b) {
    return !!a && !!b && a.jenis === b.jenis && a.t === b.t;
  }

  function buatPelapor(sesiId, opsi) {
    var kunci = "cbt:pelanggaran:" + sesiId;
    var memori = [];
    var pakaiMemori = false;
    var terakhirLapor = {};
    var sedangKirim = false;
    var timerKirim = null;
    var backoffDetik = 0;
    var terakhirKirim = null; // {jenis, t, ms}

    function baca() {
      if (pakaiMemori) {
        return memori.slice();
      }
      try {
        var raw = window.localStorage.getItem(kunci);
        var data = raw ? JSON.parse(raw) : [];
        if (!Array.isArray(data)) {
          return [];
        }
        var hasil = [];
        for (var i = 0; i < data.length && hasil.length < MAKS_ANTRE; i++) {
          var item = data[i];
          if (item && jenisSah(item.jenis) && typeof item.t === "number") {
            hasil.push({ jenis: item.jenis, t: item.t });
          }
        }
        return hasil;
      } catch (_err) {
        pakaiMemori = true;
        return memori.slice();
      }
    }

    function tulis(list) {
      memori = list.slice();
      if (pakaiMemori) {
        return;
      }
      try {
        if (list.length > 0) {
          window.localStorage.setItem(kunci, JSON.stringify(list));
        } else {
          window.localStorage.removeItem(kunci);
        }
      } catch (_err) {
        pakaiMemori = true;
      }
    }

    function buang(item) {
      var list = baca();
      if (list.length > 0 && samaItem(list[0], item)) {
        list.shift();
        tulis(list);
      }
    }

    function hentikanTimer() {
      if (timerKirim) {
        clearTimeout(timerKirim);
        timerKirim = null;
      }
    }

    function jadwalkan(jedaMs) {
      hentikanTimer();
      timerKirim = setTimeout(function () {
        timerKirim = null;
        kirimAntrean();
      }, jedaMs);
    }

    function coba(fn, a, b) {
      if (typeof fn === "function") {
        return fn(a, b);
      }
      return false;
    }

    function gagal() {
      coba(opsi.onGagalJaringan);
      if (navigator.onLine === false) {
        return; // event online yang memicu kirim berikutnya
      }
      backoffDetik = backoffDetik === 0 ? 2 : Math.min(30, backoffDetik * 2);
      jadwalkan((backoffDetik + Math.random()) * 1000);
    }

    function kirimAntrean() {
      // navigator.onLine tidak dipakai untuk menahan kiriman: sebagian WebView melaporkan
      // offline padahal jaringan jalan. Hanya backoff sesudah gagal yang menunggunya.
      if (sedangKirim || timerKirim || !opsi.bolehLapor()) {
        return;
      }
      var list = baca();
      if (list.length === 0) {
        return;
      }
      var item = list[0];
      // Jeda hanya antar item berbeda. Kirim ulang item yang sama mengikuti backoff
      // (2..3 detik), sehingga bila respons sebelumnya hilang, dedup server menahannya.
      if (terakhirKirim && !samaItem(terakhirKirim, item)) {
        var tunggu = JEDA_KIRIM_MS - (Date.now() - terakhirKirim.ms);
        if (tunggu > 0) {
          jadwalkan(tunggu);
          return;
        }
      }
      sedangKirim = true;
      terakhirKirim = { jenis: item.jenis, t: item.t, ms: Date.now() };
      opsi.kirim(item.jenis).then(function (res) {
        sedangKirim = false;
        if (res.ok || (res.status >= 400 && res.status < 500)) {
          backoffDetik = 0;
          buang(item);
          if (res.ok) {
            coba(opsi.onHasil, res.body);
          } else {
            coba(opsi.onGalat, res.status, res.body);
          }
          kirimAntrean();
          return;
        }
        gagal();
      }, function () {
        sedangKirim = false;
        gagal();
      });
    }

    function lapor(jenis) {
      if (!jenisSah(jenis) || !opsi.bolehLapor()) {
        return false;
      }
      var kini = Date.now();
      if (terakhirLapor[jenis] && kini - terakhirLapor[jenis] < JEDA_DEDUP_MS) {
        return false;
      }
      terakhirLapor[jenis] = kini;
      var list = baca();
      if (list.length >= MAKS_ANTRE) {
        return false;
      }
      list.push({ jenis: jenis, t: kini });
      tulis(list);
      kirimAntrean();
      return true;
    }

    function kosongkan() {
      hentikanTimer();
      backoffDetik = 0;
      tulis([]);
    }

    window.addEventListener("online", function () {
      hentikanTimer();
      backoffDetik = 0;
      kirimAntrean();
    });

    return {
      lapor: lapor,
      kirimAntrean: kirimAntrean,
      kosongkan: kosongkan,
      jumlah: function () {
        return baca().length;
      }
    };
  }

  window.CBT_PELANGGARAN = buatPelapor;
})();
