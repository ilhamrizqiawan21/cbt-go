// BS-13: pilih banyak soal (bank soal dan daftar soal ujian) dan tampilkan isian sesuai aksi massal.
(function () {
  "use strict";

  var kotak = Array.prototype.slice.call(document.querySelectorAll('input[type="checkbox"][name="id"], input[type="checkbox"][name="soal_id"]'));
  var semua = document.querySelector("[data-pilih-semua]");
  var hitung = Array.prototype.slice.call(document.querySelectorAll("[data-jumlah-terpilih]"));

  function perbarui() {
    var n = kotak.filter(function (k) { return k.checked; }).length;
    hitung.forEach(function (el) { el.textContent = String(n); });
    if (semua) {
      semua.checked = kotak.length > 0 && n === kotak.length;
      semua.indeterminate = n > 0 && n < kotak.length;
    }
  }

  kotak.forEach(function (k) { k.addEventListener("change", perbarui); });
  if (semua) {
    semua.addEventListener("change", function () {
      kotak.forEach(function (k) { k.checked = semua.checked; });
      perbarui();
    });
  }
  perbarui();

  var aksi = document.querySelector("[data-aksi-massal]");
  var isian = Array.prototype.slice.call(document.querySelectorAll("[data-untuk-aksi]"));
  function tampilkanIsian() {
    var nilai = aksi ? aksi.value : "";
    isian.forEach(function (el) {
      var cocok = el.getAttribute("data-untuk-aksi").split(" ").indexOf(nilai) !== -1;
      el.hidden = !cocok;
      el.querySelectorAll("select, input").forEach(function (f) { f.disabled = !cocok; });
    });
  }
  if (aksi) {
    aksi.addEventListener("change", tampilkanIsian);
    tampilkanIsian();
  }
})();
