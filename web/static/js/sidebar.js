// Sidebar staf: layar lebar = lebar <-> rel ikon (diingat di localStorage); layar sempit = laci geser + tirai.
(function () {
  "use strict";
  var akar = document.documentElement;
  document.addEventListener("click", function (ev) {
    var el = ev.target.closest("[data-menu]");
    if (el) alihMenu(el.getAttribute("data-menu"));
  });

  document.addEventListener("keydown", function (ev) {
    if (ev.key !== "Escape") return;
    var s = document.querySelector(".sidebar[data-buka]");
    if (s && !layarLebar.matches) alihMenu(s.id);
  });

  // Sidebar: layar lebar = lebar <-> rel ikon (diingat); layar sempit = laci geser + tirai.
  var layarLebar = matchMedia("(min-width: 1024px)");

  function sinkronPembuka(id) {
    var s = document.getElementById(id);
    var pembuka = document.querySelector('[aria-controls="' + id + '"]');
    if (!s || !pembuka) return;
    var terbuka = layarLebar.matches ? akar.dataset.sidebar !== "ringkas" : s.hasAttribute("data-buka");
    pembuka.setAttribute("aria-expanded", String(terbuka));
    pembuka.setAttribute("aria-label", layarLebar.matches
      ? (terbuka ? "Ciutkan menu" : "Lebarkan menu")
      : (terbuka ? "Tutup menu" : "Buka menu"));
  }

  function alihMenu(id) {
    var s = document.getElementById(id);
    if (!s) return;
    var pembuka = document.querySelector('[aria-controls="' + id + '"]');
    if (layarLebar.matches) {
      var ringkas = akar.dataset.sidebar !== "ringkas";
      if (ringkas) akar.dataset.sidebar = "ringkas"; else delete akar.dataset.sidebar;
      try { localStorage.setItem("sidebar", ringkas ? "ringkas" : "lebar"); } catch (e) { /* abaikan */ }
    } else {
      var buka = !s.hasAttribute("data-buka");
      s.toggleAttribute("data-buka", buka);
      if (buka) {
        var a = s.querySelector('[aria-current="page"]') || s.querySelector("a,button");
        if (a) a.focus({ preventScroll: true });
      } else if (pembuka) {
        pembuka.focus();
      }
    }
    sinkronPembuka(id);
  }

  document.addEventListener("DOMContentLoaded", function () {
    document.querySelectorAll(".sidebar[id]").forEach(function (s) { sinkronPembuka(s.id); });
  });
  layarLebar.addEventListener("change", function () {
    document.querySelectorAll(".sidebar[id]").forEach(function (s) {
      s.removeAttribute("data-buka");
      sinkronPembuka(s.id);
    });
  });
})();
