(function () {
  "use strict";

  var form = document.querySelector("[data-form-soal]");
  if (!form) return;

  var pertanyaan = form.querySelector("[name=pertanyaan]");
  var arah = form.querySelector("[data-arah-soal]");

  function perbaruiPratinjauDasar() {
    var kunci = form.querySelectorAll("[name=kunci]");
    var pratinjauPertanyaan = form.querySelector("[data-pratinjau-pertanyaan]");
    if (pratinjauPertanyaan && pertanyaan) {
      pratinjauPertanyaan.textContent = pertanyaan.value || "Tulis pertanyaan untuk melihat pratinjau.";
      pratinjauPertanyaan.dir = arah ? arah.value : "ltr";
    }
    form.querySelectorAll("[data-opsi-soal]").forEach(function (input) {
      var tujuan = form.querySelector('[data-pratinjau-teks="' + input.dataset.opsiSoal + '"]');
      if (!tujuan) return;
      tujuan.textContent = input.value || "Opsi belum diisi";
      if (!input.required) tujuan.closest("li").hidden = !input.value;
    });
    form.querySelectorAll("[data-pratinjau-opsi]").forEach(function (item) {
      item.classList.toggle("terpilih", Array.from(kunci).some(function (radio) {
        return radio.checked && radio.value === item.dataset.pratinjauOpsi;
      }));
    });
  }

  function initGambar() {
    var input = form.querySelector("#soal-gambar");
    if (!input) return;
    var hapus = form.querySelector("[name=hapus_gambar]");
    var pratinjau = form.querySelector("[data-pratinjau-gambar]");
    var galat = form.querySelector("[data-galat-pratinjau-gambar]");
    var pembaca;

    function tampilkan(sumber) {
      pratinjau.hidden = !sumber;
      if (sumber) pratinjau.src = sumber;
      else pratinjau.removeAttribute("src");
    }

    function perbarui() {
      if (pembaca && pembaca.readyState === FileReader.LOADING) pembaca.abort();
      galat.hidden = true;
      var berkas = input.files[0];
      if (!berkas) {
        tampilkan(hapus && hapus.checked ? "" : pratinjau.dataset.gambarTersimpan);
        return;
      }
      tampilkan("");
      if (!["image/jpeg", "image/png"].includes(berkas.type) || berkas.size > 2 * 1024 * 1024) {
        galat.hidden = false;
        return;
      }
      pembaca = new FileReader();
      pembaca.onload = function () { tampilkan(pembaca.result); };
      pembaca.onerror = function () { galat.hidden = false; };
      pembaca.readAsDataURL(berkas);
    }

    input.addEventListener("change", function () {
      if (hapus && input.files.length) hapus.checked = false;
      perbarui();
    });
    if (hapus) hapus.addEventListener("change", function () {
      if (hapus.checked) input.value = "";
      perbarui();
    });
    pratinjau.addEventListener("error", function () {
      tampilkan("");
      galat.hidden = false;
    });
  }

  function buatField(label, name, value, placeholder, atribut) {
    var field = document.createElement("div");
    field.className = "field";
    var labelEl = document.createElement("label");
    labelEl.className = "sr-only";
    labelEl.textContent = label;
    var input = document.createElement("input");
    input.className = "input";
    input.name = name;
    input.value = value || "";
    input.placeholder = placeholder;
    input.required = true;
    input.maxLength = atribut === "id" ? 8 : 500;
    if (atribut === "id") input.dataset.jodohId = "";
    else input.dataset.jodohTeks = "";
    field.append(labelEl, input);
    return field;
  }

  function buatIdOtomatis(sisi) {
    var awalan = sisi === "kiri" ? "k" : "n";
    var dipakai = {};
    form.querySelectorAll("[data-jodoh-id]").forEach(function (el) {
      if (el.value) dipakai[el.value] = true;
    });
    var n = 1;
    while (dipakai[awalan + n]) n++;
    return awalan + n;
  }

  function buatBaris(sisi, nomor) {
    var baris = document.createElement("div");
    baris.className = "jodoh-item-editor";
    baris.dataset.jodohBaris = "";
    var penanda = document.createElement("span");
    penanda.className = "penanda";
    penanda.dataset.jodohNomor = "";
    penanda.textContent = String(nomor + 1);
    var idInput = document.createElement("input");
    idInput.type = "hidden";
    idInput.name = sisi + "_id";
    idInput.value = buatIdOtomatis(sisi);
    idInput.dataset.jodohId = "";
    var placeholder = sisi === "kiri" ? "Tulis istilah atau pertanyaan" : "Tulis jawaban pasangan";
    baris.appendChild(penanda);
    baris.appendChild(idInput);
    baris.appendChild(buatField("Teks " + sisi + " " + (nomor + 1), sisi + "_teks", "", placeholder, "teks"));
    var hapus = document.createElement("button");
    hapus.className = "tombol tombol-kecil tombol-hantu";
    hapus.type = "button";
    hapus.dataset.hapusJodoh = "";
    hapus.setAttribute("aria-label", "Hapus baris " + sisi + " " + (nomor + 1));
    hapus.textContent = "Hapus";
    baris.appendChild(hapus);
    return baris;
  }

  function initJodoh() {
    var editor = form.querySelector("[data-editor-jodoh]");
    if (!editor) return;
    var kunciWrap = editor.querySelector("[data-kunci-jodoh]");
    var pratinjau = form.querySelector("[data-pratinjau-jodoh]");
    var daftar = {
      kiri: editor.querySelector('[data-jodoh-daftar="kiri"]'),
      kanan: editor.querySelector('[data-jodoh-daftar="kanan"]')
    };

    function nilaiKunci() {
      return Array.from(kunciWrap.querySelectorAll("select")).map(function (select) {
        return select.value;
      });
    }

    function itemRows(sisi) {
      return Array.from(daftar[sisi].querySelectorAll("[data-jodoh-baris]"));
    }

    function isiKunci(keys) {
      var kiri = itemRows("kiri");
      var kanan = itemRows("kanan");
      kunciWrap.textContent = "";
      kiri.forEach(function (baris, index) {
        var pembungkus = document.createElement("div");
        pembungkus.className = "baris-kunci-jodoh";
        pembungkus.dataset.kunciJodohBaris = "";
        var nomor = document.createElement("span");
        nomor.className = "penanda";
        nomor.dataset.jodohNomor = "";
        nomor.textContent = String(index + 1);
        var kiriLabel = document.createElement("span");
        kiriLabel.dataset.kunciJodohKiri = "";
        kiriLabel.textContent = baris.querySelector("[data-jodoh-teks]").value.trim() || ("Baris kiri " + (index + 1));
        var select = document.createElement("select");
        select.className = "select";
        select.name = "kunci";
        select.required = true;
        select.dataset.kunciJodohSelect = "";
        select.setAttribute("aria-label", "Pasangan untuk " + kiriLabel.textContent);
        var kosong = document.createElement("option");
        kosong.value = "";
        kosong.textContent = "Pilih pasangan";
        select.appendChild(kosong);
        kanan.forEach(function (kananBaris, kananIdx) {
          var idInput = kananBaris.querySelector("[data-jodoh-id]");
          if (!idInput.value) idInput.value = buatIdOtomatis("kanan");
          var id = idInput.value;
          var teks = kananBaris.querySelector("[data-jodoh-teks]").value.trim();
          var option = document.createElement("option");
          option.value = id;
          option.textContent = teks || ("Baris kanan " + (kananIdx + 1));
          if (keys[index] === id) option.selected = true;
          select.appendChild(option);
        });
        pembungkus.append(nomor, kiriLabel, select);
        kunciWrap.appendChild(pembungkus);
      });
    }

    function isiPratinjau() {
      if (!pratinjau) return;
      pratinjau.textContent = "";
      var kanan = {};
      itemRows("kanan").forEach(function (baris) {
        var id = baris.querySelector("[data-jodoh-id]").value;
        kanan[id] = baris.querySelector("[data-jodoh-teks]").value;
      });
      var keys = nilaiKunci();
      itemRows("kiri").forEach(function (baris, index) {
        var row = document.createElement("div");
        row.className = "pratinjau-jodoh-baris";
        var left = document.createElement("span");
        left.textContent = baris.querySelector("[data-jodoh-teks]").value || "Teks kiri";
        var separator = document.createElement("span");
        separator.className = "meta";
        separator.textContent = "dengan";
        var right = document.createElement("span");
        right.textContent = keys[index] && kanan[keys[index]] ? kanan[keys[index]] : "Belum dipilih";
        row.append(left, separator, right);
        pratinjau.appendChild(row);
      });
    }

    function refresh(keys) {
      isiKunci(keys || nilaiKunci());
      editor.querySelectorAll("[data-jodoh-daftar]").forEach(function (list) {
        list.querySelectorAll("[data-jodoh-nomor]").forEach(function (number, index) {
          number.textContent = String(index + 1);
        });
      });
      ["kiri", "kanan"].forEach(function (sisi) {
        itemRows(sisi).forEach(function (baris, index) {
          var n = index + 1;
          var idInput = baris.querySelector("[data-jodoh-id]");
          if (!idInput.value) idInput.value = buatIdOtomatis(sisi);
          var teksInput = baris.querySelector("[data-jodoh-teks]");
          var label = baris.querySelector("label");
          var hapus = baris.querySelector("[data-hapus-jodoh]");
          teksInput.id = "jodoh-" + sisi + "-teks-" + index;
          if (label) { label.htmlFor = teksInput.id; label.textContent = "Teks " + sisi + " " + n; }
          if (hapus) hapus.setAttribute("aria-label", "Hapus baris " + sisi + " " + n);
        });
      });
      isiPratinjau();
    }

    editor.addEventListener("click", function (event) {
      var add = event.target.closest("[data-tambah-jodoh]");
      if (add) {
        var sisi = add.dataset.tambahJodoh;
        if (itemRows(sisi).length < 50) daftar[sisi].appendChild(buatBaris(sisi, itemRows(sisi).length));
        refresh();
        return;
      }
      var remove = event.target.closest("[data-hapus-jodoh]");
      if (!remove) return;
      var row = remove.closest("[data-jodoh-baris]");
      var list = row.parentElement;
      if (itemRows(list.dataset.jodohDaftar).length <= 1) return;
      var keys = nilaiKunci();
      if (list.dataset.jodohDaftar === "kiri") keys.splice(itemRows("kiri").indexOf(row), 1);
      row.remove();
      refresh(keys);
    });
    form.addEventListener("input", function (event) {
      if (event.target.closest("[data-editor-jodoh]")) refresh();
    });
    form.addEventListener("change", function (event) {
      if (event.target.closest("[data-editor-jodoh]")) refresh();
    });
    refresh();
  }

  initGambar();
  form.addEventListener("input", perbaruiPratinjauDasar);
  form.addEventListener("change", perbaruiPratinjauDasar);
  if (form.querySelector("[data-editor-jodoh]")) initJodoh();
  else perbaruiPratinjauDasar();
})();
