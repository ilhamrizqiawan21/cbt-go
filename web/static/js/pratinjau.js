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
})();
