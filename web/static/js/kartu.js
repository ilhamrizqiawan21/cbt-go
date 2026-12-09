// Cetak kartu login: menandai body agar @media print hanya memuat lembar kartu.
(function () {
  "use strict";
  document.addEventListener("click", function (ev) {
    var tombol = ev.target.closest("[data-cetak-kartu]");
    if (!tombol) return;
    document.body.classList.add("cetak-kartu");
    window.print();
  });
  window.addEventListener("afterprint", function () {
    document.body.classList.remove("cetak-kartu");
  });
})();
