// Cetak kartu login: menandai body agar @media print hanya memuat lembar kartu.
(function () {
  "use strict";
  document.addEventListener("click", function (ev) {
    var tombol = ev.target.closest("[data-cetak-kartu]");
    if (!tombol) return;
    // Mode kartu hanya untuk halaman yang punya lembar kartu; laporan berkop
    // memakai aturan cetak .laporan-cetak sendiri (tanpa ini laporan tercetak kosong).
    if (document.querySelector(".area-kartu")) document.body.classList.add("cetak-kartu");
    window.print();
  });
  // Laporan yang dibuka dari tombol PDF langsung memunculkan dialog cetak sekali.
  var otomatis = document.querySelector("[data-cetak-otomatis]");
  if (otomatis) {
    var cetak = function () {
      var t = document.querySelector("[data-cetak-kartu]");
      if (t) t.click();
    };
    if (document.fonts && document.fonts.ready) document.fonts.ready.then(cetak); else cetak();
  }
  window.addEventListener("afterprint", function () {
    document.body.classList.remove("cetak-kartu");
  });
})();
