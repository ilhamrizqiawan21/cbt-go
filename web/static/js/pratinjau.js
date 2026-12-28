// UJ-03: pengganti antrean, pelapor, dan pemicu pelanggaran untuk pratinjau guru/admin (tanpa sesi).
(function () {
  "use strict";
  function antrean() {
    var jawaban = {};
    var ragu = {};
    return {
      muatDariServer: function () {},
      jawabanAktif: function (soal) { return Object.prototype.hasOwnProperty.call(jawaban, soal.id) ? jawaban[soal.id] : null; },
      ubahJawaban: function (id, isi) { jawaban[id] = isi; },
      apakahRagu: function (id) { return !!ragu[id]; },
      toggleRagu: function (id) { ragu[id] = !ragu[id]; return ragu[id]; },
      jumlahRagu: function () { return Object.keys(ragu).filter(function (k) { return ragu[k]; }).length; },
      ambilBatch: function () { return []; },
      terimaAck: function () { return []; },
      jumlahAntre: function () { return 0; },
      hapusSesi: function () {}
    };
  }
  function kosong() {}
  window.CBT_PRATINJAU = {
    antrean: antrean,
    pelapor: { lapor: kosong, kirimAntrean: kosong, kosongkan: kosong },
    pemicu: { periksa: kosong, reset: kosong, masukLayarPenuh: function () { return Promise.resolve(); } }
  };

  // Switcher mode simulasi guru (Laptop <-> HP 412 px). Hanya dimuat saat pratinjau.
  var akar = document.getElementById("akar-ujian");
  var tombolMode = document.querySelectorAll("[data-mode-pratinjau]");
  var kunciMode = "cbt:pratinjau-mode";

  function terapkanMode(mode, simpan) {
    if (!akar || (mode !== "hp" && mode !== "laptop")) {
      return;
    }
    akar.dataset.perangkat = mode;
    for (var i = 0; i < tombolMode.length; i++) {
      tombolMode[i].setAttribute("aria-pressed", tombolMode[i].dataset.modePratinjau === mode ? "true" : "false");
    }
    if (simpan) {
      try {
        window.sessionStorage.setItem(kunciMode, mode);
      } catch (_err) {
        // Abaikan bila penyimpanan dibatasi.
      }
    }
  }

  if (akar && tombolMode.length > 0) {
    var dariQuery = new URLSearchParams(window.location.search).get("mode");
    var awal = dariQuery === "hp" || dariQuery === "laptop" ? dariQuery : akar.dataset.perangkat;
    if (dariQuery !== "hp" && dariQuery !== "laptop") {
      try {
        var tersimpan = window.sessionStorage.getItem(kunciMode);
        if (tersimpan === "hp" || tersimpan === "laptop") {
          awal = tersimpan;
        }
      } catch (_err) {
        // Abaikan bila penyimpanan dibatasi.
      }
    }
    terapkanMode(awal, false);
    for (var j = 0; j < tombolMode.length; j++) {
      tombolMode[j].addEventListener("click", function () {
        terapkanMode(this.dataset.modePratinjau, true);
      });
    }
  }
})();
