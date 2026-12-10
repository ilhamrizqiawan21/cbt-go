// Dimuat sinkron di <head> agar tema dan lebar sidebar terpasang sebelum render pertama (tanpa kedip).
(function () {
  var t = null, s = null;
  try { t = localStorage.getItem("tema"); s = localStorage.getItem("sidebar"); } catch (e) { /* mode privat */ }
  var akar = document.documentElement;
  akar.dataset.tema = t || (matchMedia("(prefers-color-scheme: dark)").matches ? "gelap" : "terang");
  if (s === "ringkas") akar.dataset.sidebar = "ringkas";
})();
