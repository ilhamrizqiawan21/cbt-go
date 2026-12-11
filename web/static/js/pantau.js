// PW-05: perbarui layar pemantauan tiap 10 detik (jeda saat tab tersembunyi). Data tetap dirender server.
(function () {
  'use strict';
  var JEDA = 10000;
  var wadah = document.querySelector('[data-pantau]');
  if (!wadah) return;
  function segarkan() {
    if (document.hidden) return;
    var aktif = document.activeElement;
    if (aktif && aktif !== document.body && wadah.contains(aktif)) return; // jangan rebut fokus keyboard
    fetch(location.href, { credentials: 'same-origin', headers: { Accept: 'text/html' }, cache: 'no-store' })
      .then(function (r) { return r.ok ? r.text() : null; })
      .then(function (html) {
        if (!html) return;
        var baru = new DOMParser().parseFromString(html, 'text/html').querySelector('[data-pantau]');
        if (baru) wadah.innerHTML = baru.innerHTML;
      })
      .catch(function () {});
  }
  setInterval(segarkan, JEDA);
  document.addEventListener('visibilitychange', function () { if (!document.hidden) segarkan(); });
})();
