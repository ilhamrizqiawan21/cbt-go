(function () {
  "use strict";

  var form = document.querySelector("[data-form-soal]");
  if (!form) return;

  var pertanyaan = form.querySelector("[name=pertanyaan]");
  var arah = form.querySelector("[data-arah-soal]");
  var kunci = form.querySelectorAll("[name=kunci]");

  function perbarui() {
    var pratinjauPertanyaan = form.querySelector("[data-pratinjau-pertanyaan]");
    if (pratinjauPertanyaan && pertanyaan) {
      pratinjauPertanyaan.textContent = pertanyaan.value || "Tulis pertanyaan untuk melihat pratinjau.";
      pratinjauPertanyaan.dir = arah ? arah.value : "ltr";
    }
    form.querySelectorAll("[data-opsi-soal]").forEach(function (input) {
      var tujuan = form.querySelector('[data-pratinjau-teks="' + input.dataset.opsiSoal + '"]');
      if (tujuan) tujuan.textContent = input.value || "Opsi belum diisi";
    });
    form.querySelectorAll("[data-pratinjau-opsi]").forEach(function (item) {
      item.classList.toggle("terpilih", Array.from(kunci).some(function (radio) {
        return radio.checked && radio.value === item.dataset.pratinjauOpsi;
      }));
    });
  }

  form.addEventListener("input", perbarui);
  form.addEventListener("change", perbarui);
  perbarui();
})();
