(function () {
  "use strict";

  // AC-03 (G-086): jalur lapor pelanggaran ke POST /api/sesi/{id}/pelanggaran.
  // Pemicu (pindah tab, salin, layar penuh) dipasang AC-04..06 lewat lapor(jenis).
  var JENIS_SAH = ["pindah_tab", "blur", "keluar_fullscreen", "copy_paste", "lepas_sematan"];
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

  // AC-04 + AC-05 (G-087): pemicu fokus dan input. contextmenu, drag, drop dan pintasan
  // pengembang hanya dicegah; yang dihitung: pindah_tab, blur, copy_paste.
  var COOLDOWN_FOKUS_MS = 2000;
  var DEBOUNCE_BLUR_MS = 400;
  var PESAN_PINTASAN = "Pintasan ini dinonaktifkan selama ujian.";
  var MAKS_JEDA_APLIKASI_MS = 30000;
  var TENGGANG_LAYAR_PENUH = 10; // detik (AC-06, G-088)

  function pasangPemicu(lapor, opsi) {
    var terakhirFokus = 0;
    var timerBlur = null;
    var terakhirBeriTahu = 0;
    var pasangan = [];

    function aktif() {
      return !opsi.aktif || opsi.aktif();
    }

    function pasang(target, jenis, fn) {
      target.addEventListener(jenis, fn);
      pasangan.push([target, jenis, fn]);
    }

    function batalBlur() {
      if (timerBlur) {
        clearTimeout(timerBlur);
        timerBlur = null;
      }
    }

    // EB-02: APK menjeda deteksi selama dialog sematan layar dari sistem tampil (berbatas waktu).
    var jedaSampai = 0;

    function laporFokus(jenis) {
      if (!aktif()) {
        return;
      }
      var kini = Date.now();
      if (kini < jedaSampai) {
        return;
      }
      if (kini - terakhirFokus < COOLDOWN_FOKUS_MS) {
        return;
      }
      terakhirFokus = kini;
      lapor(jenis);
    }

    function kembali() {
      batalBlur();
      if (opsi.kembali) {
        opsi.kembali();
      }
    }

    pasang(document, "visibilitychange", function () {
      if (document.hidden) {
        batalBlur();
        laporFokus("pindah_tab");
      } else {
        kembali();
      }
    });
    pasang(window, "blur", function () {
      batalBlur();
      if (!aktif()) {
        return;
      }
      timerBlur = setTimeout(function () {
        timerBlur = null;
        laporFokus("blur");
      }, DEBOUNCE_BLUR_MS);
    });
    pasang(window, "focus", kembali);

    function cegah(e) {
      e.preventDefault();
    }
    pasang(document, "contextmenu", cegah);
    pasang(document, "dragstart", cegah);
    pasang(document, "drop", cegah);

    function salin(e) {
      e.preventDefault();
      if (aktif()) {
        lapor("copy_paste");
      }
    }
    pasang(document, "copy", salin);
    pasang(document, "cut", salin);
    pasang(document, "paste", salin);

    pasang(document, "keydown", function (e) {
      var tombol = (e.key || "").toLowerCase();
      var ctrl = e.ctrlKey || e.metaKey;
      var dilarang = tombol === "f12" ||
        (ctrl && e.shiftKey && (tombol === "i" || tombol === "j" || tombol === "c")) ||
        (ctrl && !e.shiftKey && (tombol === "u" || tombol === "s" || tombol === "a"));
      if (dilarang) {
        e.preventDefault();
        var kini = Date.now();
        if (opsi.beriTahu && kini - terakhirBeriTahu >= JEDA_DEDUP_MS) {
          terakhirBeriTahu = kini;
          opsi.beriTahu(PESAN_PINTASAN);
        }
        return;
      }
      if (ctrl && !e.shiftKey && !e.altKey &&
        (tombol === "c" || tombol === "v" || tombol === "x" || tombol === "p")) {
        salin(e);
      }
    });

    // AC-06 (G-088, diperketat G-116): layar penuh untuk semua perangkat dengan Fullscreen API. Keadaan ke
    // opsi.layarPenuh: minta, keluar (sisa detik), tercatat, ok.
    var de = document.documentElement;
    var mintaPenuh = de.requestFullscreen || de.webkitRequestFullscreen;
    var fsBisa = !!(opsi.layarPenuh && mintaPenuh &&
      (document.fullscreenEnabled || document.webkitFullscreenEnabled));
    var pernahPenuh = false;
    var keadaanFs = "";
    var sisaFs = 0;
    var timerFs = null;

    function setFs(k) {
      keadaanFs = k;
      opsi.layarPenuh(k, sisaFs);
    }

    function hentiFs() {
      if (timerFs) {
        clearInterval(timerFs);
        timerFs = null;
      }
    }

    function resetFs() {
      hentiFs();
      pernahPenuh = false;
      keadaanFs = "";
    }

    function periksaFs() {
      if (!fsBisa) {
        return;
      }
      if (document.fullscreenElement || document.webkitFullscreenElement) {
        hentiFs();
        pernahPenuh = true;
        setFs("ok");
      } else if (!pernahPenuh || !aktif()) {
        resetFs();
        setFs("minta");
      } else if (keadaanFs === "keluar" || keadaanFs === "tercatat") {
        setFs(keadaanFs);
      } else {
        var mulai = Date.now();
        sisaFs = TENGGANG_LAYAR_PENUH;
        setFs("keluar");
        timerFs = setInterval(function () {
          sisaFs--;
          if (sisaFs > 0) {
            setFs("keluar");
            return;
          }
          hentiFs();
          // Satu insiden satu hitungan: alt-tab yang sudah melapor tidak ditambah.
          if (aktif() && terakhirFokus < mulai) {
            terakhirFokus = Date.now();
            lapor("keluar_fullscreen");
          }
          setFs("tercatat");
        }, 1000);
      }
    }

    if (fsBisa) {
      pasang(document, "fullscreenchange", periksaFs);
      pasang(document, "webkitfullscreenchange", periksaFs);
    }

    return {
      // EB-02 (G-123): APK sekolah melapor pindah aplikasi/kehilangan fokus dari native;
      // memakai cooldown yang sama dengan visibilitychange/blur agar satu insiden satu hitungan.
      laporAplikasi: function (jenis) {
        // EB-06: lepas sematan selalu dilaporkan (tanpa cooldown/jeda); server langsung mengunci.
        if (jenis === "lepas_sematan") {
          jedaSampai = 0;
          if (aktif()) {
            terakhirFokus = Date.now();
            lapor(jenis);
          }
          return;
        }
        if (jenis === "pindah_tab" || jenis === "blur") {
          jedaSampai = 0;
          laporFokus(jenis);
        }
      },
      jedaAplikasi: function (aktifkan) {
        batalBlur();
        jedaSampai = aktifkan ? Date.now() + MAKS_JEDA_APLIKASI_MS : 0;
      },
      periksa: periksaFs,
      reset: resetFs,
      masukLayarPenuh: function () {
        try {
          return Promise.resolve(mintaPenuh.call(de));
        } catch (err) {
          return Promise.reject(err);
        }
      },
      lepas: function () {
        hentiFs();
        batalBlur();
        for (var i = 0; i < pasangan.length; i++) {
          pasangan[i][0].removeEventListener(pasangan[i][1], pasangan[i][2]);
        }
        pasangan = [];
      }
    };
  }

  window.CBT_PELANGGARAN = buatPelapor;
  window.CBT_PEMICU_PELANGGARAN = pasangPemicu;
})();
