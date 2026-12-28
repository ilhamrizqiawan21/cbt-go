(function () {
  "use strict";

  var form = document.querySelector("[data-form-essay]");
  if (!form) return;

  form.querySelectorAll(".perlu-js").forEach(function (el) { el.hidden = false; });

  var cari = form.querySelector("[data-cari-essay]");
  var kelas = form.querySelector("[data-kelas-essay]");
  var hanyaBelum = form.querySelector("[data-hanya-belum]");
  var kosong = form.querySelector("[data-kosong-essay]");
  var statusSimpan = form.querySelector("[data-status-simpan]");
  var barisList = Array.prototype.slice.call(form.querySelectorAll("[data-baris-essay]"));
  var inputList = Array.prototype.slice.call(form.querySelectorAll(".input-skor-essay input[data-maks]"));
  var sedangSubmit = false;
  // HO-359 #11: nilai awal dibaca sekali; tiap ketukan hanya sel itu yang dihitung ulang.
  var keadaan = new Map();
  var jumlahGalat = 0;
  var jumlahBerubah = 0;

  function parseAngka(raw) {
    var s = String(raw || "").trim().replace(",", ".");
    if (s === "") return { kosong: true, sah: true, nilai: 0 };
    if (!/^\d{1,3}(\.\d{1,2})?$/.test(s)) return { kosong: false, sah: false, nilai: 0 };
    return { kosong: false, sah: true, nilai: parseFloat(s) };
  }

  function formatMaks(raw) {
    return String(raw || "").replace(".", ",");
  }

  function validasiInput(inp) {
    var maks = parseFloat(inp.dataset.maks || "0");
    var p = parseAngka(inp.value);
    var td = inp.closest("td");
    var galat = td ? td.querySelector("[data-galat-lokal]") : null;
    var salah = !p.sah || (!p.kosong && p.nilai > maks);
    if (salah) {
      inp.setAttribute("aria-invalid", "true");
      if (td) td.setAttribute("data-galat", "");
      if (galat) {
        galat.textContent = "Isi angka 0 sampai " + formatMaks(inp.dataset.maks) + ".";
        galat.hidden = false;
      }
      return false;
    }
    inp.removeAttribute("aria-invalid");
    if (td) td.removeAttribute("data-galat");
    if (galat) { galat.textContent = ""; galat.hidden = true; }
    return true;
  }

  function perbaruiSel(inp) {
    var k = keadaan.get(inp);
    var salah = !validasiInput(inp);
    var berubah = inp.value.trim() !== k.awal;
    jumlahGalat += salah - k.salah;
    jumlahBerubah += berubah - k.berubah;
    k.salah = salah;
    k.berubah = berubah;
  }

  function hitungPerubahan(inp) {
    if (inp) {
      perbaruiSel(inp);
    } else {
      inputList.forEach(perbaruiSel);
    }
    var galat = jumlahGalat;
    var berubah = jumlahBerubah;
    if (statusSimpan) {
      if (galat > 0) {
        statusSimpan.textContent = galat + " skor perlu diperbaiki sebelum disimpan.";
        statusSimpan.className = "meta status-essay-galat";
      } else if (berubah > 0) {
        statusSimpan.textContent = berubah + " skor diubah (belum disimpan).";
        statusSimpan.className = "meta status-essay-ubah";
      } else {
        statusSimpan.textContent = "Semua skor sudah tersimpan.";
        statusSimpan.className = "meta";
      }
    }
    return { berubah: berubah, galat: galat };
  }

  function saringBaris() {
    var kata = cari ? cari.value.trim().toLowerCase() : "";
    var kls = kelas ? kelas.value : "";
    var belum = hanyaBelum ? hanyaBelum.checked : false;
    var tampil = 0;
    barisList.forEach(function (tr) {
      var cocokKata = !kata ||
        (tr.dataset.nama || "").toLowerCase().indexOf(kata) !== -1 ||
        (tr.dataset.nis || "").toLowerCase().indexOf(kata) !== -1;
      var cocokKelas = !kls || tr.dataset.kelas === kls;
      var cocokStatus = !belum || tr.hasAttribute("data-belum");
      var lihat = cocokKata && cocokKelas && cocokStatus;
      tr.hidden = !lihat;
      if (lihat) tampil++;
    });
    if (kosong) kosong.hidden = tampil > 0;
  }

  function fokusBerikut(inp, arah) {
    var kol = inp.dataset.kolom;
    var kandidat = inputList.filter(function (el) {
      var tr = el.closest("tr");
      return el.dataset.kolom === kol && (!tr || !tr.hidden);
    });
    var idx = kandidat.indexOf(inp);
    var next = kandidat[idx + arah];
    if (next) {
      next.focus();
      next.select();
    }
  }

  inputList.forEach(function (inp) {
    var awal = form.querySelector('input[name="' + inp.name.replace("skor_", "awal_") + '"]');
    keadaan.set(inp, { awal: awal ? awal.value.trim() : "", salah: false, berubah: false });
  });

  form.addEventListener("input", function (ev) {
    if (keadaan.has(ev.target)) hitungPerubahan(ev.target);
    if (ev.target === cari) saringBaris();
  });
  form.addEventListener("change", function (ev) {
    if (ev.target === kelas || ev.target === hanyaBelum) saringBaris();
  });
  form.addEventListener("click", function (ev) {
    var tombol = ev.target.closest("[data-isi-maks]");
    if (!tombol) return;
    var wadah = tombol.closest(".input-skor-essay");
    var inp = wadah ? wadah.querySelector("input[data-maks]") : null;
    if (!inp) return;
    inp.value = formatMaks(tombol.dataset.isiMaks);
    hitungPerubahan(inp);
    fokusBerikut(inp, 1);
  });
  form.addEventListener("keydown", function (ev) {
    if (!ev.target.matches(".input-skor-essay input[data-maks]")) return;
    if (ev.key === "Enter") {
      ev.preventDefault();
      if (validasiInput(ev.target)) fokusBerikut(ev.target, ev.shiftKey ? -1 : 1);
    } else if (ev.key === "ArrowDown") {
      ev.preventDefault();
      fokusBerikut(ev.target, 1);
    } else if (ev.key === "ArrowUp") {
      ev.preventDefault();
      fokusBerikut(ev.target, -1);
    }
  });
  form.addEventListener("submit", function (ev) {
    if (hitungPerubahan().galat > 0) {
      ev.preventDefault();
      var salah = form.querySelector('.input-skor-essay input[aria-invalid="true"]');
      if (salah) salah.focus();
      return;
    }
    sedangSubmit = true;
  });
  window.addEventListener("beforeunload", function (ev) {
    if (!sedangSubmit && hitungPerubahan().berubah > 0) {
      ev.preventDefault();
      ev.returnValue = "";
    }
  });

  saringBaris();
})();
