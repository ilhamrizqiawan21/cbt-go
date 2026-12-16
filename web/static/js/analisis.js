(function () {
  "use strict";
  var tabel = document.getElementById("tabel-analisis");
  if (!tabel) return;

  // Tanpa JS, semua rincian sebaran terlihat dan tombol tersembunyi; dengan JS, rincian dilipat.
  var rincian = tabel.querySelectorAll(".rincian-analisis");
  rincian.forEach(function (tr) { tr.hidden = true; });
  document.querySelectorAll(".perlu-js").forEach(function (el) { el.hidden = false; });

  tabel.addEventListener("click", function (ev) {
    var tombol = ev.target.closest("[data-sebaran]");
    if (!tombol) return;
    var tr = document.getElementById(tombol.dataset.sebaran);
    if (!tr) return;
    var buka = tr.hidden;
    tr.hidden = !buka;
    tombol.setAttribute("aria-expanded", buka ? "true" : "false");
    tombol.firstChild.textContent = buka ? "Tutup sebaran" : "Lihat sebaran";
  });

  var saring = document.getElementById("hanya-perhatian");
  if (saring) {
    saring.addEventListener("change", function () {
      tabel.querySelectorAll(".baris-butir").forEach(function (tr) {
        var sembunyi = saring.checked && tr.dataset.perhatian !== "1";
        tr.hidden = sembunyi;
        var tombol = tr.querySelector("[data-sebaran]");
        var detail = tombol && document.getElementById(tombol.dataset.sebaran);
        if (detail && sembunyi) {
          detail.hidden = true;
          tombol.setAttribute("aria-expanded", "false");
          tombol.firstChild.textContent = "Lihat sebaran";
        }
      });
    });
  }
})();
