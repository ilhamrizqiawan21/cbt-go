// Interaksi aksi massal siswa: pilihan halaman, kelas tujuan, dan konfirmasi.
(function () {
  "use strict";
  document.addEventListener("DOMContentLoaded", function () {
    var form = document.querySelector("[data-aksi-massal-form]");
    if (!form) return;
    var bar = document.querySelector("[data-aksi-massal]");
    var semua = document.querySelector("[data-aksi-massal-semua]");
    var pilih = Array.prototype.slice.call(document.querySelectorAll("[data-aksi-massal-pilih]"));
    var aksi = form.querySelector("[data-aksi-massal-select]");
    var kelas = form.querySelector("[data-aksi-massal-kelas]");
    var jumlah = form.querySelector("[data-aksi-massal-jumlah]");
    var dialog = document.querySelector("[data-aksi-massal-dialog]");
    var pesan = dialog && dialog.querySelector("[data-aksi-massal-pesan]");
    var lanjut = dialog && dialog.querySelector("[data-aksi-massal-lanjut]");

    function terpilih() { return pilih.filter(function (c) { return c.checked; }); }
    function perbarui() {
      var n = terpilih().length;
      if (jumlah) jumlah.textContent = String(n);
      if (bar) bar.hidden = n === 0;
      if (semua) {
        semua.checked = n > 0 && n === pilih.length;
        semua.indeterminate = n > 0 && n < pilih.length;
      }
    }
    function perbaruiKelas() {
      if (!kelas || !aksi) return;
      var pindah = aksi.value === "pindah_kelas";
      kelas.hidden = !pindah;
      kelas.required = pindah;
      if (!pindah) kelas.value = "";
    }
    pilih.forEach(function (c) { c.addEventListener("change", perbarui); });
    if (semua) semua.addEventListener("change", function () {
      pilih.forEach(function (c) { c.checked = semua.checked; });
      perbarui();
    });
    if (aksi) aksi.addEventListener("change", perbaruiKelas);
    perbarui();
    perbaruiKelas();

    form.addEventListener("submit", function (ev) {
      if (!dialog || !dialog.showModal || form.getAttribute("data-sudah-konfirmasi") === "1") return;
      ev.preventDefault();
      var n = terpilih().length;
      if (!n || !aksi || !aksi.value) return;
      var nama = aksi.options[aksi.selectedIndex].textContent.toLowerCase();
      if (pesan) {
        pesan.textContent = aksi.value === "luluskan"
          ? n + " siswa kelas 9 akan diluluskan. Akses ujian mereka dinonaktifkan dan riwayat ujian disimpan."
          : aksi.value === "batal_lulus"
          ? "Kelulusan " + n + " siswa akan dibatalkan. Mereka kembali aktif di kelas terakhirnya."
          : nama + " akan diterapkan pada " + n + " siswa yang dipilih.";
      }
      dialog.showModal();
    });
    if (lanjut) lanjut.addEventListener("click", function () {
      form.setAttribute("data-sudah-konfirmasi", "1");
      dialog.close();
      form.submit();
    });
    if (dialog) dialog.addEventListener("close", function () {
      if (form.getAttribute("data-sudah-konfirmasi") === "1") return;
      var btn = form.querySelector("[data-kirim]");
      if (btn) { btn.disabled = false; btn.removeAttribute("aria-busy"); }
    });
    window.addEventListener("pageshow", function () {
      if (form.getAttribute("data-sudah-konfirmasi") !== "1") return;
      form.removeAttribute("data-sudah-konfirmasi");
      var btn = form.querySelector("[data-kirim]");
      if (btn) { btn.disabled = false; btn.removeAttribute("aria-busy"); }
    });
  });
})();
