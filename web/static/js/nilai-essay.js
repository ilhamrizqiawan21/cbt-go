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
  var navFokus = form.querySelector("[data-nav-fokus]");
  var posisiFokus = form.querySelector("[data-posisi-fokus]");
  var petunjukDaftar = form.querySelector("[data-petunjuk-daftar]");
  var tombolMode = Array.prototype.slice.call(form.querySelectorAll("[data-mode-essay]"));
  var barisList = Array.prototype.slice.call(form.querySelectorAll("[data-baris-essay]"));
  var inputList = Array.prototype.slice.call(form.querySelectorAll(".input-skor-essay input[data-maks]"));
  var sedangSubmit = false;
  var modeFokus = false;
  var indeksFokus = 0;

  // Hitung total bobot essay dari input di baris pertama.
  var totalMaksEssay = 0;
  if (barisList.length > 0) {
    barisList[0].querySelectorAll("input[data-maks]").forEach(function (el) {
      totalMaksEssay += parseFloat(el.dataset.maks || "0");
    });
  }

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

  function formatTotal(angka) {
    return angka.toFixed(2).replace(".", ",");
  }

  function perbaruiTotalBaris(tr) {
    if (!tr) return;
    var selTotal = tr.querySelector("[data-total-essay]");
    if (!selTotal) return;
    var total = 0;
    var adaIsi = false;
    var adaSalah = false;
    tr.querySelectorAll("input[data-maks]").forEach(function (inp) {
      var p = parseAngka(inp.value);
      var maks = parseFloat(inp.dataset.maks || "0");
      if (!p.sah || (!p.kosong && p.nilai > maks)) {
        adaSalah = true;
        return;
      }
      if (!p.kosong) {
        adaIsi = true;
        total += p.nilai;
      }
    });
    if (adaSalah) {
      selTotal.textContent = "—";
    } else if (!adaIsi) {
      selTotal.textContent = "0,00 / " + formatTotal(totalMaksEssay);
    } else {
      selTotal.textContent = formatTotal(total) + " / " + formatTotal(totalMaksEssay);
    }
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
    perbaruiTotalBaris(inp.closest("tr"));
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

  function barisLolosFilter() {
    var kata = cari ? cari.value.trim().toLowerCase() : "";
    var kls = kelas ? kelas.value : "";
    var belum = hanyaBelum ? hanyaBelum.checked : false;
    return barisList.filter(function (tr) {
      var cocokKata = !kata ||
        (tr.dataset.nama || "").toLowerCase().indexOf(kata) !== -1 ||
        (tr.dataset.nis || "").toLowerCase().indexOf(kata) !== -1;
      var cocokKelas = !kls || tr.dataset.kelas === kls;
      var cocokStatus = !belum || tr.hasAttribute("data-belum");
      return cocokKata && cocokKelas && cocokStatus;
    });
  }

  function terapkanTampilan() {
    var cocok = barisLolosFilter();
    var setCocok = new Set(cocok);
    if (indeksFokus >= cocok.length) indeksFokus = Math.max(0, cocok.length - 1);
    if (indeksFokus < 0) indeksFokus = 0;

    barisList.forEach(function (tr) {
      if (!setCocok.has(tr)) {
        tr.hidden = true;
        return;
      }
      if (modeFokus) {
        tr.hidden = tr !== cocok[indeksFokus];
      } else {
        tr.hidden = false;
      }
    });

    if (kosong) kosong.hidden = cocok.length > 0;
    form.classList.toggle("mode-fokus-essay", modeFokus);
    if (navFokus) navFokus.hidden = !modeFokus;
    if (petunjukDaftar) petunjukDaftar.hidden = modeFokus;
    if (posisiFokus) {
      posisiFokus.textContent = cocok.length > 0
        ? "Siswa " + (indeksFokus + 1) + " dari " + cocok.length
        : "Tidak ada siswa";
    }
    var prevBtn = form.querySelector('[data-fokus-geser="-1"]');
    var nextBtn = form.querySelector('[data-fokus-geser="1"]');
    if (prevBtn) prevBtn.disabled = indeksFokus <= 0 || cocok.length === 0;
    if (nextBtn) nextBtn.disabled = indeksFokus >= cocok.length - 1 || cocok.length === 0;
    tombolMode.forEach(function (b) {
      var aktif = (b.dataset.modeEssay === "fokus") === modeFokus;
      b.setAttribute("aria-pressed", aktif ? "true" : "false");
    });
  }

  function fokusInputPertamaBaris(tr) {
    if (!tr) return;
    var inp = tr.querySelector("input[data-maks]");
    if (inp) {
      inp.focus();
      inp.select();
    }
  }

  function geserSiswaFokus(arah) {
    var cocok = barisLolosFilter();
    if (cocok.length === 0) return;
    indeksFokus = Math.max(0, Math.min(cocok.length - 1, indeksFokus + arah));
    terapkanTampilan();
    fokusInputPertamaBaris(cocok[indeksFokus]);
  }

  // Navigasi PER SISWA: kiri -> kanan antar soal pada siswa yang sama,
  // lalu otomatis ke soal pertama siswa berikutnya.
  function fokusPerSiswa(inp, arah) {
    var cocok = barisLolosFilter();
    var tr = inp.closest("tr");
    var idxBaris = cocok.indexOf(tr);
    if (idxBaris === -1) return;

    var inputsBaris = Array.prototype.slice.call(tr.querySelectorAll("input[data-maks]"));
    var idxKol = inputsBaris.indexOf(inp);
    var nextKol = idxKol + arah;
    if (nextKol >= 0 && nextKol < inputsBaris.length) {
      inputsBaris[nextKol].focus();
      inputsBaris[nextKol].select();
      return;
    }

    var nextBaris = cocok[idxBaris + (arah > 0 ? 1 : -1)];
    if (!nextBaris) return;
    if (modeFokus) {
      indeksFokus = idxBaris + (arah > 0 ? 1 : -1);
      terapkanTampilan();
    }
    var inputsNext = Array.prototype.slice.call(nextBaris.querySelectorAll("input[data-maks]"));
    var target = arah > 0 ? inputsNext[0] : inputsNext[inputsNext.length - 1];
    if (target) {
      target.focus();
      target.select();
    }
  }

  // Navigasi vertikal (ArrowUp/ArrowDown): tetap di kolom soal yang sama.
  function fokusKolom(inp, arah) {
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
  barisList.forEach(perbaruiTotalBaris);

  form.addEventListener("input", function (ev) {
    if (keadaan.has(ev.target)) hitungPerubahan(ev.target);
    if (ev.target === cari) {
      indeksFokus = 0;
      terapkanTampilan();
    }
  });
  form.addEventListener("change", function (ev) {
    if (ev.target === kelas || ev.target === hanyaBelum) {
      indeksFokus = 0;
      terapkanTampilan();
    }
  });
  form.addEventListener("click", function (ev) {
    var tombolModeKlik = ev.target.closest("[data-mode-essay]");
    if (tombolModeKlik) {
      var inginFokus = tombolModeKlik.dataset.modeEssay === "fokus";
      if (inginFokus !== modeFokus) {
        modeFokus = inginFokus;
        terapkanTampilan();
        if (modeFokus) {
          var cocok = barisLolosFilter();
          fokusInputPertamaBaris(cocok[indeksFokus]);
        }
      }
      return;
    }

    var geser = ev.target.closest("[data-fokus-geser]");
    if (geser) {
      geserSiswaFokus(parseInt(geser.dataset.fokusGeser, 10) || 1);
      return;
    }

    var tombol = ev.target.closest("[data-isi-maks]");
    if (!tombol) return;
    var wadah = tombol.closest(".input-skor-essay");
    var inp = wadah ? wadah.querySelector("input[data-maks]") : null;
    if (!inp) return;
    inp.value = formatMaks(tombol.dataset.isiMaks);
    hitungPerubahan(inp);
    fokusPerSiswa(inp, 1);
  });
  form.addEventListener("keydown", function (ev) {
    if (!ev.target.matches(".input-skor-essay input[data-maks]")) return;
    if (ev.key === "Enter") {
      ev.preventDefault();
      if (validasiInput(ev.target)) fokusPerSiswa(ev.target, ev.shiftKey ? -1 : 1);
    } else if (ev.key === "ArrowDown") {
      ev.preventDefault();
      if (modeFokus) geserSiswaFokus(1);
      else fokusKolom(ev.target, 1);
    } else if (ev.key === "ArrowUp") {
      ev.preventDefault();
      if (modeFokus) geserSiswaFokus(-1);
      else fokusKolom(ev.target, -1);
    }
  });
  form.addEventListener("submit", function (ev) {
    if (hitungPerubahan().galat > 0) {
      ev.preventDefault();
      var salah = form.querySelector('.input-skor-essay input[aria-invalid="true"]');
      if (salah) {
        var tr = salah.closest("tr");
        if (modeFokus && tr) {
          var cocok = barisLolosFilter();
          var idx = cocok.indexOf(tr);
          if (idx >= 0) {
            indeksFokus = idx;
            terapkanTampilan();
          }
        }
        salah.focus();
      }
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

  terapkanTampilan();
})();
