(function () {
  "use strict";

  function buatAntrean(sesiId, onPenuh) {
    var kunci = "cbt:sesi:" + sesiId;
    var sudahPeringatanPenuh = false;
    var state = muatAwal();

    function muatAwal() {
      try {
        var raw = window.localStorage.getItem(kunci);
        if (raw) {
          var parsed = JSON.parse(raw);
          if (parsed && typeof parsed === "object") {
            return {
              versi: parsed.versi && typeof parsed.versi === "object" ? parsed.versi : {},
              antre: parsed.antre && typeof parsed.antre === "object" ? parsed.antre : {},
              ragu: Array.isArray(parsed.ragu) ? parsed.ragu.map(Number) : []
            };
          }
        }
      } catch (_err) {
        peringatkanPenuh();
      }
      return { versi: {}, antre: {}, ragu: [] };
    }

    function peringatkanPenuh() {
      if (!sudahPeringatanPenuh) {
        sudahPeringatanPenuh = true;
        if (typeof onPenuh === "function") {
          onPenuh();
        }
      }
    }

    function simpan() {
      try {
        window.localStorage.setItem(kunci, JSON.stringify(state));
      } catch (_err) {
        peringatkanPenuh();
      }
    }

    function muatDariServer(soalList) {
      for (var i = 0; i < soalList.length; i++) {
        var s = soalList[i];
        var sid = String(s.id);
        var vServer = Number(s.versi) || 0;
        var vLokal = Number(state.versi[sid]) || 0;
        state.versi[sid] = Math.max(vLokal, vServer);

        var item = state.antre[sid];
        if (item) {
          if (Number(item.versi) < vServer) {
            delete state.antre[sid];
          }
        }
      }
      simpan();
    }

    function jawabanAktif(soal) {
      var sid = String(soal.id);
      var item = state.antre[sid];
      if (item && Number(item.versi) >= (Number(soal.versi) || 0)) {
        return item.isi;
      }
      return soal.jawaban;
    }

    function ubahJawaban(soalId, isi) {
      var sid = String(soalId);
      var v = (Number(state.versi[sid]) || 0) + 1;
      state.versi[sid] = v;
      state.antre[sid] = { isi: isi, versi: v };
      simpan();
    }

    function apakahRagu(soalId) {
      return state.ragu.indexOf(Number(soalId)) !== -1;
    }

    function toggleRagu(soalId) {
      var idNum = Number(soalId);
      var idx = state.ragu.indexOf(idNum);
      if (idx === -1) {
        state.ragu.push(idNum);
      } else {
        state.ragu.splice(idx, 1);
      }
      simpan();
      return idx === -1;
    }

    function jumlahRagu() {
      return state.ragu.length;
    }

    function ambilBatch(maks) {
      var batas = maks || 100;
      var keys = Object.keys(state.antre).sort(function (a, b) {
        return Number(a) - Number(b);
      });
      var hasil = [];
      for (var i = 0; i < keys.length && hasil.length < batas; i++) {
        var sid = keys[i];
        var item = state.antre[sid];
        if (item) {
          hasil.push({
            soal_id: Number(sid),
            versi: Number(item.versi),
            isi: item.isi
          });
        }
      }
      return hasil;
    }

    function terimaAck(ackList) {
      var tidakSah = [];
      if (!Array.isArray(ackList)) {
        return tidakSah;
      }
      for (var i = 0; i < ackList.length; i++) {
        var ack = ackList[i];
        var sid = String(ack.soal_id);
        var item = state.antre[sid];
        if (item && Number(item.versi) === Number(ack.versi)) {
          if (ack.status === "konflik" && Number(ack.versi) < 4294967295) {
            var versiBaru = (Number(state.versi[sid]) || Number(ack.versi)) + 1;
            state.versi[sid] = versiBaru;
            item.versi = versiBaru;
            continue;
          }
          delete state.antre[sid];
        }
        if (ack.status === "tidak_sah" || (ack.status === "konflik" && Number(ack.versi) === 4294967295)) {
          tidakSah.push(Number(ack.soal_id));
        }
      }
      simpan();
      return tidakSah;
    }

    function jumlahAntre() {
      return Object.keys(state.antre).length;
    }

    function hapusSesi() {
      state = { versi: {}, antre: {}, ragu: [] };
      try {
        window.localStorage.removeItem(kunci);
      } catch (_err) {
        // Abaikan jika penyimpanan tidak tersedia.
      }
    }

    return {
      muatDariServer: muatDariServer,
      jawabanAktif: jawabanAktif,
      ubahJawaban: ubahJawaban,
      apakahRagu: apakahRagu,
      toggleRagu: toggleRagu,
      jumlahRagu: jumlahRagu,
      ambilBatch: ambilBatch,
      terimaAck: terimaAck,
      jumlahAntre: jumlahAntre,
      hapusSesi: hapusSesi
    };
  }

  window.CBT_ANTREAN = buatAntrean;
})();
