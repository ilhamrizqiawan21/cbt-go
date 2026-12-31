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
    if (cari && cari.value && ev.target.closest(".sidebar")) {
      ev.preventDefault();
      resetCari();
      cari.focus();
      return;
    }
    var s = document.querySelector(".sidebar[data-buka]");
    if (s && !layarLebar.matches) alihMenu(s.id);
  });

  // Sidebar: layar lebar = lebar <-> rel ikon (diingat); layar sempit = laci geser + tirai.
  var layarLebar = matchMedia("(min-width: 1024px)");

  var cari = document.querySelector(".cari-menu input");
  var area = document.querySelector(".area-utama");
  var nav = document.querySelector(".sidebar-nav");
  var sidebar = nav && nav.closest(".sidebar");
  var beranda = nav && nav.querySelector("a[href]");

  function kunciGulir() {
    return "gulir-sidebar:" + beranda.getAttribute("href") + (layarLebar.matches ? ":desktop" : ":ponsel");
  }

  function simpanGulir() {
    if (!beranda || nav.hasAttribute("data-filter")) return;
    try {
      sessionStorage.setItem(kunciGulir(), JSON.stringify([sidebar.scrollTop, nav.scrollTop]));
    } catch (e) { /* Penyimpanan browser bisa dinonaktifkan. */ }
  }

  function pulihkanGulir() {
    if (!beranda) return;
    try {
      var posisi = JSON.parse(sessionStorage.getItem(kunciGulir()));
      if (posisi) {
        sidebar.scrollTop = posisi[0];
        nav.scrollTop = posisi[1];
      }
    } catch (e) { /* Abaikan posisi yang tidak dapat dibaca. */ }
  }

  function filterMenu() {
    var kata = cari.value.trim().toLowerCase();
    var jumlah = 0;
    nav.toggleAttribute("data-filter", !!kata);
    nav.querySelectorAll("a, .menu-segera").forEach(function (item) {
      item.hidden = !item.title.toLowerCase().includes(kata);
      if (!item.hidden) jumlah++;
    });
    document.querySelector(".hasil-menu").textContent = jumlah ? "" : "Menu tidak ditemukan.";
  }

  function resetCari() {
    if (!cari || !cari.value) return;
    cari.value = "";
    filterMenu();
    pulihkanGulir();
  }

  if (cari) {
    cari.closest("label").hidden = false;
    cari.addEventListener("input", function () {
      var sedangDifilter = nav.hasAttribute("data-filter");
      if (cari.value.trim() && !sedangDifilter) simpanGulir();
      filterMenu();
      if (sedangDifilter && !nav.hasAttribute("data-filter")) pulihkanGulir();
    });
  }

  // Layar lebar memakai tombol ringkas di sidebar; layar sempit memakai tombol menu di bilah atas.
  function pembukaMenu(id) {
    return document.querySelector((layarLebar.matches ? ".tombol-ringkas" : ".tombol-menu") + '[aria-controls="' + id + '"]');
  }

  function sinkronPembuka(id) {
    var s = document.getElementById(id);
    var pembuka = pembukaMenu(id);
    if (!s || !pembuka) return;
    var terbuka = layarLebar.matches ? akar.dataset.sidebar !== "ringkas" : s.hasAttribute("data-buka");
    if (area) area.inert = !layarLebar.matches && terbuka;
    if (!terbuka) resetCari();
    pembuka.setAttribute("aria-expanded", String(terbuka));
    pembuka.title = layarLebar.matches
      ? (terbuka ? "Ciutkan menu" : "Lebarkan menu")
      : (terbuka ? "Tutup menu" : "Buka menu");
    pembuka.setAttribute("aria-label", pembuka.title);
  }

  var timerTransisi = 0;
  function alihMenu(id) {
    var s = document.getElementById(id);
    if (!s) return;
    var pembuka = pembukaMenu(id);
    if (layarLebar.matches) {
      var ringkas = akar.dataset.sidebar !== "ringkas";
      if (ringkas) akar.dataset.sidebar = "ringkas"; else delete akar.dataset.sidebar;
      try { localStorage.setItem("sidebar", ringkas ? "ringkas" : "lebar"); } catch (e) { /* abaikan */ }
      sinkronPembuka(id);
    } else {
      akar.setAttribute("data-sidebar-transisi", "");
      clearTimeout(timerTransisi);
      timerTransisi = setTimeout(function () { akar.removeAttribute("data-sidebar-transisi"); }, 380);
      var buka = !s.hasAttribute("data-buka");
      s.toggleAttribute("data-buka", buka);
      sinkronPembuka(id);
      if (buka) {
        var a = s.querySelector('[aria-current="page"]') || s.querySelector("a,button");
        if (a) a.focus();
      } else if (pembuka) {
        pembuka.focus();
      }
    }
  }

  document.addEventListener("DOMContentLoaded", function () {
    document.querySelectorAll(".sidebar[id]").forEach(function (s) { sinkronPembuka(s.id); });
    pulihkanGulir();
  });
  window.addEventListener("pagehide", simpanGulir);
  window.addEventListener("pageshow", function (ev) {
    if (ev.persisted) pulihkanGulir();
  });
  layarLebar.addEventListener("change", function () {
    document.querySelectorAll(".sidebar[id]").forEach(function (s) {
      s.removeAttribute("data-buka");
      sinkronPembuka(s.id);
    });
  });
})();
