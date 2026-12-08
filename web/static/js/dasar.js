// Perilaku dasar UI tanpa framework: tema, dialog, menu ponsel, sandi, tab.
(function () {
  "use strict";
  var akar = document.documentElement;
  // Tema awal dipasang oleh tema-awal.js di <head>.

  function setTema(t) {
    akar.dataset.tema = t;
    try { localStorage.setItem("tema", t); } catch (e) { /* abaikan */ }
    document.querySelectorAll("[data-ganti-tema]").forEach(function (b) {
      b.setAttribute("aria-label", t === "gelap" ? "Pakai tema terang" : "Pakai tema gelap");
      b.setAttribute("aria-pressed", String(t === "gelap"));
    });
  }

  document.addEventListener("DOMContentLoaded", function () {
    setTema(akar.dataset.tema);
    document.querySelectorAll("dialog[data-buka-otomatis]").forEach(function (d) {
      if (d.open) d.close();
      d.showModal();
      d.addEventListener("close", function () {
        if (!location.search) return;
        var p = new URLSearchParams(location.search);
        ["tambah", "ubah", "reset", "hapus", "pesan"].forEach(function (k) { p.delete(k); });
        var qs = p.toString();
        history.replaceState(null, "", location.pathname + (qs ? "?" + qs : ""));
      });
    });
  });

  document.addEventListener("submit", function (ev) {
    var form = ev.target;
    if (!form || form.tagName !== "FORM") return;
    var btn = ev.submitter || form.querySelector("[data-kirim]");
    if (!btn || !btn.hasAttribute("data-kirim")) return;
    btn.disabled = true;
    btn.setAttribute("aria-busy", "true");
  });

  document.addEventListener("click", function (ev) {
    var el = ev.target.closest("[data-ganti-tema],[data-buka-dialog],[data-tutup-dialog],[data-menu],[data-lihat-sandi],[data-tutup-toast],[role=tab]");
    if (!el) return;
    if (el.hasAttribute("data-ganti-tema")) {
      setTema(akar.dataset.tema === "gelap" ? "terang" : "gelap");
    } else if (el.hasAttribute("data-buka-dialog")) {
      var d = document.getElementById(el.getAttribute("data-buka-dialog"));
      if (d) d.showModal();
    } else if (el.hasAttribute("data-tutup-dialog")) {
      el.closest("dialog").close();
    } else if (el.hasAttribute("data-menu")) {
      var id = el.getAttribute("data-menu");
      var s = document.getElementById(id);
      if (!s) return;
      var pembuka = document.querySelector('[aria-controls="' + id + '"]');
      var buka = !s.hasAttribute("data-buka");
      s.toggleAttribute("data-buka", buka);
      if (pembuka) pembuka.setAttribute("aria-expanded", String(buka));
      if (buka) {
        var a = s.querySelector("a,button");
        if (a) a.focus();
      } else if (pembuka) {
        pembuka.focus();
      }
    } else if (el.hasAttribute("data-lihat-sandi")) {
      var inp = document.getElementById(el.getAttribute("data-lihat-sandi"));
      var lihat = inp.type === "password";
      inp.type = lihat ? "text" : "password";
      el.setAttribute("aria-pressed", String(lihat));
      el.setAttribute("aria-label", lihat ? "Sembunyikan kata sandi" : "Tampilkan kata sandi");
    } else if (el.hasAttribute("data-tutup-toast")) {
      el.closest(".toast").remove();
    } else if (el.getAttribute("role") === "tab") {
      el.parentElement.querySelectorAll("[role=tab]").forEach(function (t) {
        t.setAttribute("aria-selected", String(t === el));
        t.tabIndex = t === el ? 0 : -1;
      });
    }
  });

  document.addEventListener("keydown", function (ev) {
    if (ev.key !== "Escape") return;
    var s = document.querySelector(".sidebar[data-buka]");
    if (!s) return;
    s.removeAttribute("data-buka");
    var pembuka = document.querySelector('[aria-controls="' + s.id + '"]');
    if (pembuka) { pembuka.setAttribute("aria-expanded", "false"); pembuka.focus(); }
  });
})();
