(function () {
  "use strict";
  var dlg = document.getElementById("dlg-pin-ganti");
  if (!dlg) return;
  document.addEventListener("click", function (ev) {
    var tombol = ev.target.closest("[data-ganti-pin]");
    if (!tombol) return;
    dlg.querySelector("[data-pin-mapel]").value = tombol.dataset.mapel;
    dlg.querySelector("[data-pin-tingkat]").value = tombol.dataset.tingkat;
    dlg.querySelector("#dlg-pin-judul").textContent = "Ganti PIN " + tombol.dataset.nama + " kelas " + tombol.dataset.tingkat + "?";
    dlg._cbtPemicu = tombol;
    dlg.showModal();
  });
})();
