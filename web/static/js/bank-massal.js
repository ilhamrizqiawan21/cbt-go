// BS-13: pilih banyak soal, bilah aksi massal kontekstual, filter cepat, dropdown tambah, dan pratinjau gambar.
(function () {
  "use strict";

  var kotak = Array.prototype.slice.call(document.querySelectorAll('input[type="checkbox"][name="id"], input[type="checkbox"][name="soal_id"]'));
  var semua = document.querySelector("[data-pilih-semua]");
  var hitung = Array.prototype.slice.call(document.querySelectorAll("[data-jumlah-terpilih]"));
  var bilah = document.querySelector("[data-bilah-massal]");
  var batalPilih = document.querySelector("[data-batal-pilih]");
  var aksi = document.querySelector("[data-aksi-massal]");
  var tombolJalan = document.querySelector("[data-jalankan-massal]");
  var isian = Array.prototype.slice.call(document.querySelectorAll("[data-untuk-aksi]"));

  function perbaruiTombolJalan(n) {
    if (!tombolJalan) return;
    if (aksi) {
      tombolJalan.disabled = n === 0 || aksi.value === "";
    } else {
      tombolJalan.disabled = n === 0;
    }
  }

  function perbarui() {
    var n = 0;
    kotak.forEach(function (k) {
      if (k.checked) n++;
      var baris = k.closest("tr");
      if (baris) baris.classList.toggle("terpilih", k.checked);
    });
    hitung.forEach(function (el) { el.textContent = String(n); });
    if (semua) {
      semua.checked = kotak.length > 0 && n === kotak.length;
      semua.indeterminate = n > 0 && n < kotak.length;
    }
    if (bilah) {
      var selalu = bilah.getAttribute("data-selalu-tampil") === "1";
      bilah.hidden = !selalu && n === 0;
    }
    perbaruiTombolJalan(n);
  }

  kotak.forEach(function (k) { k.addEventListener("change", perbarui); });
  if (semua) {
    semua.addEventListener("change", function () {
      kotak.forEach(function (k) { k.checked = semua.checked; });
      perbarui();
    });
  }
  if (batalPilih) {
    batalPilih.addEventListener("click", function () {
      kotak.forEach(function (k) { k.checked = false; });
      if (aksi) {
        aksi.value = "";
        tampilkanIsian();
      }
      perbarui();
    });
  }

  function tampilkanIsian() {
    var nilai = aksi ? aksi.value : "";
    isian.forEach(function (el) {
      var cocok = el.getAttribute("data-untuk-aksi").split(" ").indexOf(nilai) !== -1;
      el.hidden = !cocok;
      el.querySelectorAll("select, input").forEach(function (f) { f.disabled = !cocok; });
    });
    var n = kotak.filter(function (k) { return k.checked; }).length;
    perbaruiTombolJalan(n);
  }
  if (aksi) {
    aksi.addEventListener("change", tampilkanIsian);
    tampilkanIsian();
  }
  perbarui();

  // Filter lanjutan & auto-submit dropdown filter.
  var toggleLanjut = document.querySelector("[data-toggle-lanjut]");
  var panelLanjut = document.querySelector("[data-panel-lanjut]");
  if (toggleLanjut && panelLanjut) {
    toggleLanjut.addEventListener("click", function () {
      var buka = panelLanjut.hidden;
      panelLanjut.hidden = !buka;
      toggleLanjut.setAttribute("aria-expanded", buka ? "true" : "false");
    });
  }

  var formFilter = document.querySelector("[data-bank-filter]");
  if (formFilter) {
    Array.prototype.slice.call(formFilter.querySelectorAll("[data-auto-saring]")).forEach(function (sel) {
      sel.addEventListener("change", function () {
        if (typeof formFilter.requestSubmit === "function") {
          formFilter.requestSubmit();
        } else {
          formFilter.submit();
        }
      });
    });
  }

  // Tutup dropdown "+ Tambah soal" saat klik luar atau Escape.
  var menuTambah = document.querySelector("[data-menu-tambah]");
  if (menuTambah) {
    document.addEventListener("click", function (e) {
      if (menuTambah.open && !menuTambah.contains(e.target)) {
        menuTambah.open = false;
      }
    });
    document.addEventListener("keydown", function (e) {
      if (e.key === "Escape" && menuTambah.open) {
        menuTambah.open = false;
      }
    });
  }

  // Lightbox pratinjau gambar soal dan gambar opsi.
  var dlgGambar = document.getElementById("dlg-pratinjau-gambar");
  var dlgImg = document.getElementById("dlg-gambar-img");
  var dlgJudul = document.getElementById("dlg-gambar-judul");
  if (dlgGambar && dlgImg) {
    document.addEventListener("click", function (e) {
      var btn = e.target.closest("[data-zoom-gambar]");
      if (!btn) return;
      dlgImg.src = btn.getAttribute("data-zoom-gambar") || "";
      dlgImg.alt = btn.getAttribute("data-zoom-judul") || "Gambar soal";
      if (dlgJudul) dlgJudul.textContent = btn.getAttribute("data-zoom-judul") || "Pratinjau gambar";
      // Penangan close global (admin-dasar.js, dasar.js) mengembalikan fokus ke pemicu ini.
      dlgGambar._cbtPemicu = btn;
      if (typeof dlgGambar.showModal === "function") {
        dlgGambar.showModal();
      } else {
        dlgGambar.setAttribute("open", "");
      }
    });
  }
})();
