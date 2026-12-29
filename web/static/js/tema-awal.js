// Dimuat sinkron di <head> agar tema dan lebar sidebar terpasang sebelum render pertama (tanpa kedip).
(function () {
  var s = null;
  try { s = localStorage.getItem("sidebar"); } catch (e) { /* mode privat */ }
  var akar = document.documentElement;
  // Dikunci terang (G-140). Untuk menyalakan lagi pilihan tema, kembalikan baris ini dan hapus aturan button[data-ganti-tema] di app.css.
  akar.dataset.tema = "terang";
  if (s === "ringkas") akar.dataset.sidebar = "ringkas";
})();
