// G-151: pemilih kursi bergambar untuk dialog "Beri kursi"/"Pindahkan" dan penyaring siswa
// untuk dialog "Isi kursi" di denah. Kursi terisi dan kursi sisi jenjang lain tidak bisa dipilih.
(function () {
  "use strict";
  var sumber = document.getElementById("peta-kursi");
  var peta = [];
  try { peta = JSON.parse(sumber ? sumber.dataset.peta : "[]") || []; } catch (e) { peta = []; }

  function wajib(r, k) { return r.kiri && r.kanan ? (k % 2 === 1 ? r.kiri : r.kanan) : 0; }
  function cariRuang(id) { for (var i = 0; i < peta.length; i++) if (String(peta[i].id) === String(id)) return peta[i]; return null; }
  function terisiDi(r) { var m = {}; (r.terisi || []).forEach(function (t) { m[t.k] = t; }); return m; }
  function kosongUntuk(r, tingkat) {
    var isi = terisiDi(r), n = 0;
    for (var k = 1; k <= r.kursi; k++) if (!isi[k] && (!wajib(r, k) || !tingkat || wajib(r, k) === tingkat)) n++;
    return n;
  }
  function el(tag, kelas, teks) { var e = document.createElement(tag); if (kelas) e.className = kelas; if (teks != null) e.textContent = teks; return e; }

  // keadaan dialog pindah: jenjang siswa dan kursi asalnya (bila sudah duduk)
  var aktif = { tingkat: 0, asalRuang: "", asalKursi: 0 };

  function siapkanPindah(d, pemicu) {
    var pilihRuang = d.querySelector("select[name=ruang_id]"), wadah = d.querySelector("[data-pemilih-kursi]");
    if (!pilihRuang || !wadah || !peta.length) return;
    aktif = { tingkat: +(pemicu.dataset.tingkat || 0), asalRuang: pemicu.dataset.asalRuang || "", asalKursi: +(pemicu.dataset.asalKursi || 0) };
    var manual = d.querySelector("[data-kursi-manual]");
    if (manual) { manual.hidden = true; manual.querySelectorAll("input").forEach(function (i) { i.disabled = true; }); }
    wadah.hidden = false;
    var pertamaAda = "";
    Array.prototype.forEach.call(pilihRuang.options, function (o) {
      var r = cariRuang(o.value); if (!r) return;
      var n = kosongUntuk(r, aktif.tingkat);
      var sisi = r.kiri && r.kanan ? "kiri kelas " + r.kiri + ", kanan kelas " + r.kanan : "bebas";
      o.textContent = r.nama + " · " + sisi + " · " + n + " kursi kosong" + (aktif.tingkat ? " untuk kelas " + aktif.tingkat : "");
      o.disabled = n === 0 && !aktif.asalRuang;
      if (!pertamaAda && n > 0) pertamaAda = o.value;
    });
    if (!aktif.asalRuang && pertamaAda) pilihRuang.value = pertamaAda;
    gambar(d);
  }

  function gambar(d) {
    var pilihRuang = d.querySelector("select[name=ruang_id]"), grid = d.querySelector("[data-pemilih-grid]"),
      lajur = d.querySelector("[data-pemilih-lajur]"), info = d.querySelector("[data-pemilih-info]"), simpan = d.querySelector("[data-pemilih-simpan]");
    var r = cariRuang(pilihRuang.value); grid.textContent = ""; lajur.textContent = "";
    if (!r) return;
    var isi = terisiDi(r), sarankan = null, samaRuang = String(r.id) === String(aktif.asalRuang);
    lajur.appendChild(el("span", "", r.kiri ? "Lajur kiri: kelas " + r.kiri : "Lajur kiri"));
    lajur.appendChild(el("span", "", r.kanan ? "Lajur kanan: kelas " + r.kanan : "Lajur kanan"));
    for (var k = 1; k <= r.kursi; k++) {
      var t = isi[k], w = wajib(r, k), alasan = "", label = el("label", "pemilih-kursi-item"), input = el("input");
      input.type = "radio"; input.name = "kursi"; input.value = k; input.required = true;
      if (samaRuang && k === aktif.asalKursi) alasan = "kursi saat ini";
      else if (w && aktif.tingkat && w !== aktif.tingkat) alasan = "untuk kelas " + w;
      else if (t && !aktif.asalRuang) alasan = "terisi";
      else if (t && aktif.asalRuang) {
        var asal = cariRuang(aktif.asalRuang), wAsal = asal ? wajib(asal, aktif.asalKursi) : 0;
        if (wAsal && wAsal !== t.t) alasan = "tidak bisa ditukar";
      }
      input.disabled = !!alasan;
      if (t) label.dataset.tingkat = t.t;
      label.appendChild(input);
      label.appendChild(el("span", "angka pemilih-nomor", k));
      label.appendChild(el("span", "pemilih-ket", alasan ? (t && alasan !== "kursi saat ini" ? t.n + " · " : "") + alasan : (t ? "tukar dengan " + t.n : "kosong")));
      if (!alasan && !t && !sarankan) sarankan = input;
      grid.appendChild(label);
    }
    function perbarui() {
      var dipilih = grid.querySelector("input:checked");
      if (simpan) simpan.textContent = dipilih ? "Simpan di kursi " + dipilih.value : "Simpan kursi";
    }
    grid.onchange = function () { perbarui(); info.textContent = ""; };
    if (sarankan) { sarankan.checked = true; info.textContent = "Kursi " + sarankan.value + " dipilih otomatis karena kosong dan cocok. Klik kursi lain untuk mengganti."; }
    else info.textContent = aktif.asalRuang ? "Tidak ada kursi kosong yang cocok di ruang ini. Kursi terisi yang bisa dipilih berarti bertukar tempat." : "Tidak ada kursi kosong yang cocok di ruang ini. Pilih ruang lain.";
    perbarui();
  }

  // Dialog "Isi kursi" di denah: hanya kelas yang jenjangnya cocok dengan sisi kursi.
  var kelompokAsli = null;
  function siapkanIsi(d, pemicu) {
    var pilih = d.querySelector("[data-pilih-siswa]"), info = d.querySelector("[data-pilih-info]");
    if (!pilih) return;
    if (!kelompokAsli) kelompokAsli = Array.prototype.slice.call(pilih.querySelectorAll("optgroup"));
    var t = +(pemicu.dataset.tingkat || 0), ada = 0;
    kelompokAsli.forEach(function (g) { if (g.parentNode) g.parentNode.removeChild(g); });
    kelompokAsli.forEach(function (g) { if (!t || +g.dataset.tingkat === t) { pilih.appendChild(g); ada += g.children.length; } });
    pilih.value = "";
    if (info) info.textContent = ada ? (t ? "Hanya siswa kelas " + t + " yang ditampilkan, sesuai lajur kursi ini." : "Ruang bebas: semua siswa tanpa kursi ditampilkan.") : (t ? "Semua siswa kelas " + t + " sudah punya kursi." : "Semua siswa aktif sudah punya kursi.");
  }

  document.addEventListener("click", function (e) {
    var p = e.target.closest("[data-buka-dialog]"); if (!p) return;
    var d = document.getElementById(p.dataset.bukaDialog); if (!d) return;
    if (p.dataset.bukaDialog === "dlg-pindah") siapkanPindah(d, p);
    else if (p.dataset.bukaDialog === "dlg-isi-kursi") siapkanIsi(d, p);
  });
  document.addEventListener("change", function (e) {
    if (e.target.matches("#dlg-pindah select[name=ruang_id]")) gambar(e.target.closest("dialog"));
  });
})();
