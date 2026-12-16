// Pemetaan rombel: saran naik kelas, ringkasan langsung, dan konfirmasi sebelum kirim.
(function () {
  "use strict";
  document.addEventListener("DOMContentLoaded", function () {
    var form = document.querySelector("[data-rombel-form]");
    if (!form) return;
    var alat = document.querySelector("[data-rombel-alat]");
    var baris = Array.prototype.slice.call(form.querySelectorAll("[data-rombel-baris]"));
    var ringkasan = form.querySelector("[data-rombel-ringkasan]");
    var catatan = form.querySelector("[data-rombel-catatan]");
    var kirim = form.querySelector("[data-rombel-kirim]");
    var dialog = document.querySelector("[data-rombel-dialog]");
    var dPesan = dialog && dialog.querySelector("[data-rombel-dialog-pesan]");
    var dDaftar = dialog && dialog.querySelector("[data-rombel-dialog-daftar]");
    var dLulus = dialog && dialog.querySelector("[data-rombel-dialog-lulus]");
    var lanjut = dialog && dialog.querySelector("[data-rombel-lanjut]");
    var perId = {};
    baris.forEach(function (b) { perId[b.getAttribute("data-id")] = b; });

    function sel(b) { return b.querySelector("[data-rombel-tujuan]"); }
    function jumlah(b) { return parseInt(b.getAttribute("data-jumlah"), 10) || 0; }
    function nama(b) { return b.getAttribute("data-nama"); }
    function siswa(n) { return n + " siswa"; }
    function gabung(daftar) {
      if (daftar.length < 2) return daftar.join("");
      return daftar.slice(0, -1).join(", ") + " dan " + daftar[daftar.length - 1];
    }
    function li(teks) { var el = document.createElement("li"); el.textContent = teks; return el; }

    function hitung() {
      var h = { pindah: [], lulus: [], nPindah: 0, nLulus: 0, masuk: {} };
      baris.forEach(function (b) {
        var v = sel(b).value;
        if (v === "") b.removeAttribute("data-berubah");
        else b.setAttribute("data-berubah", v === "lulus" ? "lulus" : "pindah");
        if (v === "lulus") { h.lulus.push(b); h.nLulus += jumlah(b); }
        else if (v !== "") {
          h.pindah.push(b); h.nPindah += jumlah(b);
          (h.masuk[v] = h.masuk[v] || []).push(nama(b));
        }
      });
      return h;
    }

    function perbarui() {
      var h = hitung();
      var bagian = [];
      if (h.pindah.length) bagian.push(["pindah", h.pindah.length + " kelas pindah (" + siswa(h.nPindah) + ")"]);
      if (h.lulus.length) bagian.push(["lulus", h.lulus.length + " kelas lulus (" + siswa(h.nLulus) + ")"]);
      ringkasan.textContent = "";
      bagian.forEach(function (x) {
        var el = document.createElement("span");
        el.className = "rombel-status";
        el.setAttribute("data-status", x[0]);
        el.textContent = x[1];
        ringkasan.appendChild(el);
      });
      if (!bagian.length) {
        var kuat = document.createElement("strong");
        kuat.textContent = "Belum ada perubahan.";
        ringkasan.appendChild(kuat);
        ringkasan.appendChild(document.createTextNode(" Pilih tujuan kelas atau gunakan saran naik kelas."));
      }

      catatan.textContent = "";
      Object.keys(h.masuk).forEach(function (id) {
        var t = perId[id];
        if (!t) return;
        var asal = h.masuk[id];
        if (sel(t).value === "" && jumlah(t) > 0) {
          catatan.appendChild(li(nama(t) + " masih berisi " + siswa(jumlah(t)) + " yang tetap; siswa dari " + gabung(asal) + " akan digabung ke kelas itu."));
        } else if (asal.length > 1) {
          catatan.appendChild(li(nama(t) + " menerima siswa dari " + gabung(asal) + "."));
        }
      });
      catatan.hidden = !catatan.children.length;
      if (kirim && !form.hasAttribute("data-sudah-konfirmasi")) kirim.disabled = !bagian.length;
      return h;
    }

    form.addEventListener("change", function (ev) {
      if (ev.target.matches("[data-rombel-tujuan]")) perbarui();
    });
    if (alat) {
      alat.hidden = false;
      alat.addEventListener("click", function (ev) {
        var btn = ev.target.closest("button");
        if (!btn) return;
        var saran = btn.hasAttribute("data-rombel-saran");
        baris.forEach(function (b) {
          var s = sel(b), v = saran ? b.getAttribute("data-saran") : "";
          if (saran && !v) return;
          if (!v || s.querySelector('option[value="' + v + '"]')) s.value = v;
        });
        perbarui();
      });
    }

    form.addEventListener("submit", function (ev) {
      if (!dialog || !dialog.showModal || form.getAttribute("data-sudah-konfirmasi") === "1") return;
      ev.preventDefault();
      var h = perbarui();
      if (!h.pindah.length && !h.lulus.length) return;
      dDaftar.textContent = "";
      h.pindah.concat(h.lulus).forEach(function (b) {
        var s = sel(b);
        var teks = s.value === "lulus" ? nama(b) + " lulus" : nama(b) + " pindah ke " + s.options[s.selectedIndex].textContent;
        var el = li(teks + ": " + siswa(jumlah(b)));
        el.setAttribute("data-status", s.value === "lulus" ? "lulus" : "pindah");
        dDaftar.appendChild(el);
      });
      dPesan.textContent = "Perubahan berikut diterapkan sekaligus dan tercatat di log aktivitas.";
      if (dLulus) dLulus.hidden = !h.lulus.length;
      dialog.showModal();
    });
    if (lanjut) lanjut.addEventListener("click", function () {
      form.setAttribute("data-sudah-konfirmasi", "1");
      dialog.close();
      form.submit();
    });
    function pulihkan() {
      if (kirim) kirim.removeAttribute("aria-busy");
      perbarui();
    }
    if (dialog) dialog.addEventListener("close", function () {
      if (form.getAttribute("data-sudah-konfirmasi") !== "1") pulihkan();
    });
    window.addEventListener("pageshow", function () {
      form.removeAttribute("data-sudah-konfirmasi");
      pulihkan();
    });
    perbarui();
  });
})();
