// Dimuat sinkron di <head> agar tema terpasang sebelum render pertama (tanpa kedip).
(function () {
  var t = null;
  try { t = localStorage.getItem("tema"); } catch (e) { /* mode privat */ }
  document.documentElement.dataset.tema = t || (matchMedia("(prefers-color-scheme: dark)").matches ? "gelap" : "terang");
})();
