// Perilaku bersama panel staf: toast, dialog CRUD, dan state URL.
(function () {
  // Sprite ikon memakai URL ber-versi dari markup supaya ikut cache immutable (UI-11h).
  function sprite(id) { var u = document.querySelector('use[href*="ikon.svg"]'); return (u ? u.getAttribute("href").split("#")[0] : "/static/icons/ikon.svg") + "#" + id; }
  "use strict";
  var durasi = { sukses: 5000, info: 5000, peringatan: 8000, galat: 0 };
  var ikon = { sukses: "i-circle-check", info: "i-info", peringatan: "i-triangle-alert", galat: "i-circle-alert" };

  function tutup(toast) {
    if (!toast || toast.classList.contains("is-keluar")) return;
    toast.classList.add("is-keluar");
    var selesai = false;
    function hapus() { if (!selesai) { selesai = true; clearTimeout(toast._timer); toast.remove(); } }
    toast.addEventListener("transitionend", hapus, { once: true });
    setTimeout(hapus, 300);
  }

  function area() {
    var ada = document.querySelector(".wilayah-toast");
    if (ada) return ada;
    ada = document.createElement("div"); ada.className = "wilayah-toast"; ada.setAttribute("aria-live", "polite"); ada.setAttribute("aria-atomic", "false");
    return document.body.appendChild(ada);
  }

  function buat(pesan, jenis) {
    var t = document.createElement("div"), areaToast = area(), i = document.createElementNS("http://www.w3.org/2000/svg", "svg"), u = document.createElementNS("http://www.w3.org/2000/svg", "use");
    t.className = "toast st-" + (jenis === "sukses" ? "selesai" : jenis);
    t.setAttribute("role", jenis === "galat" || jenis === "peringatan" ? "alert" : "status");
    i.classList.add("ikon"); i.setAttribute("aria-hidden", "true"); u.setAttribute("href", sprite(ikon[jenis])); i.appendChild(u);
    var isi = document.createElement("div"), strong = document.createElement("strong"); strong.textContent = pesan; isi.appendChild(strong);
    var b = document.createElement("button"), ix = document.createElementNS("http://www.w3.org/2000/svg", "svg"), ux = document.createElementNS("http://www.w3.org/2000/svg", "use");
    b.className = "tombol tombol-ikon tombol-kecil tombol-hantu"; b.type = "button"; b.title = "Tutup notifikasi"; b.setAttribute("aria-label", b.title); b.dataset.tutupToast = "";
    ix.classList.add("ikon"); ix.setAttribute("aria-hidden", "true"); ux.setAttribute("href", sprite("i-x")); ix.appendChild(ux); b.appendChild(ix);
    t.append(i, isi, b); areaToast.appendChild(t);
    var ms = durasi[jenis];
    if (ms) {
      t._sisa = ms;
      function lanjut() { if (!t._sisa || t.classList.contains("is-keluar")) return; t._akhir = Date.now() + t._sisa; t._timer = setTimeout(function () { tutup(t); }, t._sisa); }
      function jeda() { if (!t._akhir) return; t._sisa = Math.max(0, t._akhir - Date.now()); clearTimeout(t._timer); t._timer = 0; }
      t.addEventListener("mouseenter", jeda); t.addEventListener("focusin", jeda); t.addEventListener("mouseleave", lanjut); t.addEventListener("focusout", function (e) { if (!t.contains(e.relatedTarget)) lanjut(); });
      lanjut();
    }
    while (areaToast.querySelectorAll(".toast").length > 3) tutup(areaToast.querySelector(".toast"));
    return t;
  }

  window.CBT_TOAST = function (pesan, jenis) { return pesan ? buat(String(pesan), durasi[jenis] === undefined ? "info" : jenis) : null; };
  window.CBT_TUTUP_TOAST = tutup;

  function bersihkanURL() {
    var p = new URLSearchParams(location.search);
    if (!p.has("pesan") && !p.has("pengumuman")) return;
    p.delete("pesan"); p.delete("pengumuman");
    var q = p.toString(); history.replaceState(null, "", location.pathname + (q ? "?" + q : "") + location.hash);
  }

  function tombolTutup(d) {
    if (d.dataset.tanpaSilang !== undefined || d.querySelector(".kepala [data-tutup-dialog]")) return;
    var judul = d.querySelector("h2[id]"); if (!judul) return;
    var kepala = document.createElement("div"), b = document.createElement("button"), svg = document.createElementNS("http://www.w3.org/2000/svg", "svg"), use = document.createElementNS("http://www.w3.org/2000/svg", "use");
    kepala.className = "kepala"; b.className = "tombol tombol-ikon tombol-hantu"; b.type = "button"; b.title = "Tutup"; b.setAttribute("aria-label", b.title); b.dataset.tutupDialog = "";
    svg.classList.add("ikon"); svg.setAttribute("aria-hidden", "true"); use.setAttribute("href", sprite("i-x")); svg.appendChild(use); b.appendChild(svg); kepala.append(judul, b); d.insertBefore(kepala, d.firstChild);
  }

  function kosongkanGalat(d) {
    d.querySelectorAll(".galat, [data-galat], .peringatan-galat").forEach(function (e) { e.hidden = true; e.textContent = ""; });
    d.querySelectorAll("[aria-invalid]").forEach(function (e) { e.removeAttribute("aria-invalid"); });
  }

  function isi(d, pemicu) {
    var form = d.querySelector("form"); if (!form) return;
    if (pemicu.dataset.aksi) form.action = pemicu.dataset.aksi;
    var judul = d.querySelector("[data-judul-dialog]"), kirim = d.querySelector("[data-tombol-kirim]");
    if (judul && pemicu.dataset.judul) judul.textContent = pemicu.dataset.judul;
    if (kirim && pemicu.dataset.tombol) kirim.textContent = pemicu.dataset.tombol;
    Array.prototype.forEach.call(form.elements, function (f) {
      if (!f.name || f.name === "kueri") return;
      if (f.type === "hidden" && f.dataset.tetap !== undefined) return;
      var key = "isi" + f.name.charAt(0).toUpperCase() + f.name.slice(1), value = pemicu.dataset[key];
      if (value === undefined) value = f.dataset.bawaan || "";
      if (f.type === "checkbox" || f.type === "radio") f.checked = value === "1" || value === f.value; else f.value = value;
    });
    if (pemicu.dataset.mode) d.querySelectorAll("[data-hanya]").forEach(function (e) { e.hidden = e.dataset.hanya !== pemicu.dataset.mode; });
    kosongkanGalat(d);
  }

  // Tombol silang di .kepala dilewati: fokus ke kolom pertama, atau tombol pertama bila tanpa kolom.
  function focusPertama(d) {
    function bisa(e) { return !e.disabled && !e.closest(".kepala") && e.getClientRects().length > 0; }
    var cari = function (s) { return Array.from(d.querySelectorAll(s)).find(bisa); };
    var f = cari("[autofocus]") || cari("input:not([type=hidden]),select,textarea") || cari("button,a.tombol"); if (f) f.focus();
  }

  function server(d) {
    var form = d.querySelector("form"), pemicu = null;
    if (form) document.querySelectorAll("[data-buka-dialog]").forEach(function (b) {
      if (!pemicu && b.dataset.aksi && new URL(b.dataset.aksi, location.href).pathname === new URL(form.action, location.href).pathname) pemicu = b;
    });
    d._cbtPemicu = pemicu; if (d.open) d.close(); d.showModal(); focusPertama(d);
  }

  document.addEventListener("DOMContentLoaded", function () {
    bersihkanURL();
    document.querySelectorAll("template[data-toast]").forEach(function (t) { window.CBT_TOAST(t.content.textContent.trim(), t.dataset.toast); t.remove(); });
    document.querySelectorAll("dialog.dialog").forEach(tombolTutup);
    document.querySelectorAll("dialog[data-buka-otomatis]").forEach(server);
    document.querySelectorAll("[data-tab-aktif]").forEach(function (t) { t.scrollIntoView({ inline: "center", block: "nearest" }); });
  });
  window.addEventListener("pageshow", function (e) { if (e.persisted) document.querySelectorAll(".wilayah-toast .toast").forEach(tutup); });

  document.addEventListener("click", function (e) {
    var el = e.target.closest("[data-buka-dialog],[data-muat-dialog],[data-tutup-dialog],[data-tutup-toast]"); if (!el) return;
    if (el.dataset.bukaDialog) { var d = document.getElementById(el.dataset.bukaDialog); if (d) { isi(d, el); d._cbtPemicu = el; if (d.open) d.close(); d.showModal(); focusPertama(d); } }
    else if (el.dataset.muatDialog) {
      el.disabled = true; el.setAttribute("aria-busy", "true");
      fetch(el.dataset.muatDialog, { credentials: "same-origin", headers: { Accept: "text/html" } }).then(function (r) { if (!r.ok) throw Error(r.status); return r.text(); }).then(function (html) {
        var baru = new DOMParser().parseFromString(html, "text/html").querySelector("dialog[data-buka-otomatis]"); if (!baru) throw Error("dialog");
        baru.removeAttribute("open");
        var lama = document.getElementById(baru.id); if (lama) lama.replaceWith(baru); else document.querySelector("main").appendChild(baru); baru._cbtPemicu = el; tombolTutup(baru); baru.showModal(); focusPertama(baru);
      }).catch(function () { location.href = el.dataset.muatDialog; }).finally(function () { el.disabled = false; el.removeAttribute("aria-busy"); });
    } else if (el.dataset.tutupDialog) { var dialog = el.closest("dialog"); if (dialog) dialog.close(); }
    else tutup(el.closest(".toast"));
  });
  document.addEventListener("change", function (e) {
    var input = e.target.closest('.pilih-berkas input[type="file"]');
    if (!input) return;
    var bungkus = input.closest(".pilih-berkas");
    var label = bungkus && bungkus.querySelector("[data-nama-berkas]");
    if (!label) return;
    var berkas = input.files && input.files[0];
    if (berkas) {
      label.textContent = berkas.name;
      bungkus.setAttribute("data-terisi", "");
    } else {
      label.textContent = "Belum ada berkas dipilih";
      bungkus.removeAttribute("data-terisi");
    }
  });
  document.addEventListener("close", function (e) { var d = e.target; if (d instanceof HTMLDialogElement && d._cbtPemicu && d._cbtPemicu.isConnected) d._cbtPemicu.focus(); }, true);
})();
