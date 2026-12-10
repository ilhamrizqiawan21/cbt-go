// Perilaku dasar UI tanpa framework: tema, dialog, sandi, tab.
(function () {
  "use strict";
  var akar = document.documentElement;
  // Tema awal dipasang oleh tema-awal.js di <head>.

  window.CBT_TUTUP_TOAST = function (toast) { if (!toast) return; toast.classList.add("is-keluar"); window.setTimeout(function () { toast.remove(); }, 220); };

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
    var kunciDialog = ["tambah", "ubah", "reset", "hapus"];
    // Dialog dibuka server lewat navigasi, jadi tidak ada elemen terfokus sebelum showModal();
    // cari tautan pemicu (path dan parameter dialog sama) agar fokus bisa dikembalikan.
    function cariPemicu() {
      var q = new URLSearchParams(location.search);
      var k = kunciDialog.filter(function (x) { return q.has(x); })[0];
      if (!k) return null;
      var hasil = null;
      document.querySelectorAll("a[href]").forEach(function (a) {
        if (hasil) return;
        var u;
        try { u = new URL(a.getAttribute("href"), location.href); } catch (e) { return; }
        if (u.pathname === location.pathname && u.searchParams.get(k) === q.get(k)) hasil = a;
      });
      return hasil;
    }
    document.querySelectorAll("dialog[data-buka-otomatis]").forEach(function (d) {
      var pemicu = cariPemicu();
      if (d.open) d.close();
      d.showModal();
      d.addEventListener("close", function () {
        if (pemicu && pemicu.isConnected) pemicu.focus();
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
    var el = ev.target.closest("[data-ganti-tema],[data-buka-dialog],[data-tutup-dialog],[data-lihat-sandi],[data-tutup-toast],[role=tab]");
    if (!el) return;
    if (el.hasAttribute("data-ganti-tema")) {
      setTema(akar.dataset.tema === "gelap" ? "terang" : "gelap");
    } else if (el.hasAttribute("data-buka-dialog")) {
      var d = document.getElementById(el.getAttribute("data-buka-dialog"));
      if (d) d.showModal();
    } else if (el.hasAttribute("data-tutup-dialog")) {
      el.closest("dialog").close();
    } else if (el.hasAttribute("data-lihat-sandi")) {
      var inp = document.getElementById(el.getAttribute("data-lihat-sandi"));
      var lihat = inp.type === "password";
      inp.type = lihat ? "text" : "password";
      el.setAttribute("aria-pressed", String(lihat));
      el.setAttribute("aria-label", lihat ? "Sembunyikan kata sandi" : "Tampilkan kata sandi");
    } else if (el.hasAttribute("data-tutup-toast")) {
      window.CBT_TUTUP_TOAST(el.closest(".toast"));
    } else if (el.getAttribute("role") === "tab") {
      el.parentElement.querySelectorAll("[role=tab]").forEach(function (t) {
        t.setAttribute("aria-selected", String(t === el));
        t.tabIndex = t === el ? 0 : -1;
      });
    }
  });

})();
