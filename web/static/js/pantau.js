// PW-05: perbarui layar pemantauan tiap 10 detik (jeda saat tab tersembunyi). Data tetap dirender server.
(function () {
  'use strict';
  var JEDA = 10000;
  var wadah = document.querySelector('[data-pantau]');
  if (!wadah) return;
  var isi = wadah.querySelector('[data-isi-pantau]');
  var status = wadah.querySelector('[data-status-pantau]');
  var galat = status.querySelector('[data-galat-pantau]');
  var sedangMemuat = false;

  function segarkan() {
    if (sedangMemuat || document.hidden) return;
    sedangMemuat = true;
    var pengendali = new AbortController();
    var batasWaktu = setTimeout(function () { pengendali.abort(); }, JEDA);
    fetch(location.href, {
      credentials: 'same-origin', headers: { Accept: 'text/html' }, cache: 'no-store', signal: pengendali.signal
    })
      .then(function (r) {
        if (!r.ok) throw new Error('HTTP ' + r.status);
        return r.text();
      })
      .then(function (html) {
        var dokumen = new DOMParser().parseFromString(html, 'text/html');
        var isiBaru = dokumen.querySelector('[data-isi-pantau]');
        var waktuBaru = dokumen.querySelector('[data-status-pantau] time');
        if (!isiBaru || !waktuBaru) throw new Error('Respons pemantauan tidak lengkap');
        var aktif = document.activeElement;
        var pulihkan = isi.contains(aktif);
        isi.replaceChildren(...isiBaru.childNodes);
        if (pulihkan) {
          var tujuan = Array.from(isi.querySelectorAll('a')).find(function (a) { return a.href === aktif.href; });
          (tujuan || wadah.querySelector('.aksi-kepala a')).focus({ preventScroll: true });
        }
        status.querySelector('time').replaceWith(waktuBaru);
        status.removeAttribute('data-gagal');
        galat.textContent = '';
      })
      .catch(function () {
        if (status.hasAttribute('data-gagal')) return;
        status.setAttribute('data-gagal', '');
        galat.textContent = '. Gagal memperbarui data.';
      })
      .finally(function () {
        clearTimeout(batasWaktu);
        sedangMemuat = false;
      });
  }
  setInterval(segarkan, JEDA);
  document.addEventListener('visibilitychange', function () { if (!document.hidden) segarkan(); });
})();
