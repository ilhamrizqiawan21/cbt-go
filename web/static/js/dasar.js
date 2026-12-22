// UI dasar.
(function () {
  "use strict";
  var akar = document.documentElement;

  window.CBT_TUTUP_TOAST = function (toast) {
    if (!toast || toast.classList.contains("is-keluar")) return;
    toast.classList.add("is-keluar");
    var hapus = function () { toast.remove(); };
    toast.addEventListener("transitionend", hapus, { once: true });
    window.setTimeout(hapus, 300);
  };

  function setTema(t) {
    akar.dataset.tema = t;
    try { localStorage.setItem("tema", t); } catch (e) { /* penyimpanan tema tidak wajib */ }
    document.querySelectorAll("[data-ganti-tema]").forEach(function (b) {
      b.title = t === "gelap" ? "Pakai tema terang" : "Pakai tema gelap";
      b.setAttribute("aria-label", b.title);
      b.setAttribute("aria-pressed", String(t === "gelap"));
    });
  }

  document.addEventListener("DOMContentLoaded", function () {
    setTema(akar.dataset.tema);
    document.querySelectorAll("[data-tab-aktif]").forEach(function (tab) { tab.scrollIntoView({ inline: "center", block: "nearest" }); });
  });

  function cariPemicu() { return null; }

  window.addEventListener("pageshow", function (ev) {
    if (!ev.persisted) return;
    document.querySelectorAll(".wilayah-toast .toast, .wadah-toast .toast").forEach(window.CBT_TUTUP_TOAST);
  });

  document.addEventListener("submit", function (ev) {
    var form = ev.target, btn = ev.submitter || form.querySelector("[data-kirim]");
    if (!form || form.tagName !== "FORM" || !btn || !btn.hasAttribute("data-kirim")) return;
    btn.disabled = true;
    btn.setAttribute("aria-busy", "true");
  });

  document.addEventListener("click", function (ev) {
    var el = ev.target.closest("[data-ganti-tema],[data-buka-dialog],[data-tutup-dialog],[data-lihat-sandi],[data-tutup-toast],[data-muat-ulang],[role=tab]");
    if (!el) return;
    if (el.hasAttribute("data-ganti-tema")) setTema(akar.dataset.tema === "gelap" ? "terang" : "gelap");
    else if (el.hasAttribute("data-buka-dialog")) {
      var d = document.getElementById(el.getAttribute("data-buka-dialog"));
      if (d) { d._cbtPemicu = el; d.showModal(); }
    } else if (el.hasAttribute("data-tutup-dialog")) {
      var dialog = el.closest("dialog");
      if (dialog) dialog.close();
    } else if (el.hasAttribute("data-lihat-sandi")) {
      var inp = document.getElementById(el.getAttribute("data-lihat-sandi"));
      if (!inp) return;
      var lihat = inp.type === "password";
      inp.type = lihat ? "text" : "password";
      el.setAttribute("aria-pressed", String(lihat));
      var namaSandi = inp.name === "pin" ? "PIN" : "kata sandi";
      el.title = (lihat ? "Sembunyikan " : "Tampilkan ") + namaSandi;
      el.setAttribute("aria-label", el.title);
    } else if (el.hasAttribute("data-tutup-toast")) window.CBT_TUTUP_TOAST(el.closest(".toast"));
    else if (el.hasAttribute("data-muat-ulang")) location.reload();
    else if (el.getAttribute("role") === "tab") el.parentElement.querySelectorAll("[role=tab]").forEach(function (t) {
      t.setAttribute("aria-selected", String(t === el)); t.tabIndex = t === el ? 0 : -1;
    });
  });

  // Kepala kolom tabel mengikuti rata isi kolomnya (kiri/kanan), bukan selalu di tengah.
  document.querySelectorAll("table.tabel").forEach(function (tb) {
    var baris = tb.querySelector("tbody tr");
    if (!baris) return;
    tb.querySelectorAll("thead tr:last-child th").forEach(function (th, i) {
      var sel = baris.children[i];
      if (!sel) return;
      var rata = getComputedStyle(sel).textAlign;
      if (rata === "left" || rata === "start") th.classList.add("rata-kiri");
      else if (rata === "right" || rata === "end") th.classList.add("rata-kanan");
    });
  });

  document.addEventListener("close", function (ev) {
    var d = ev.target, pemicu = d._cbtPemicu;
    if (d instanceof HTMLDialogElement && pemicu && pemicu.isConnected) pemicu.focus();
  }, true);
})();
