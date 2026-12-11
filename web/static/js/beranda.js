// Beranda pemantauan: perbarui isi tiap 30 detik (jeda saat tab tersembunyi atau
// fokus keyboard sedang berada di dalam beranda agar posisi fokus tidak hilang).
(function () {
  'use strict';
  var JEDA = 30000;
  var wadah = document.querySelector('[data-beranda]');
  if (!wadah) return;
  var terakhir = Date.now();
  function segarkan() {
    if (document.hidden) return;
    var aktif = document.activeElement;
    if (aktif && aktif !== document.body && wadah.contains(aktif)) return;
    fetch(location.href, { credentials: 'same-origin', headers: { Accept: 'text/html' }, cache: 'no-store' })
      .then(function (r) { return r.ok && !r.redirected ? r.text() : null; })
      .then(function (html) {
        if (!html) return;
        var baru = new DOMParser().parseFromString(html, 'text/html').querySelector('[data-beranda]');
        if (baru) { wadah.innerHTML = baru.innerHTML; terakhir = Date.now(); }
      })
      .catch(function () {});
  }
  setInterval(segarkan, JEDA);
  document.addEventListener('visibilitychange', function () { if (!document.hidden && Date.now() - terakhir > JEDA) segarkan(); });
})();
