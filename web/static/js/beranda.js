// Beranda pemantauan: pembaruan data langsung tanpa refresh.
// - Beranda admin ([data-beranda-admin]): membaca JSON ringan dari /admin/beranda/data
//   dan memperbarui angka sekolah, progres per kelas, pelanggaran, jadwal hari ini, serta
//   matriks pengawas ruang secara dinamis tanpa me-reload halaman.
// - Beranda guru ([data-beranda] tanpa admin): menyegarkan fragmen HTML seperti biasa.
(function () {
  'use strict';
  var wadah = document.querySelector('[data-beranda]');
  if (!wadah) return;

  if (wadah.hasAttribute('data-beranda-admin')) {
    inisialisasiBerandaAdmin(wadah);
    return;
  }
  inisialisasiBerandaGuru(wadah);

  function inisialisasiBerandaAdmin(root) {
    var urlLive = root.getAttribute('data-url-live') || '/admin/beranda/data';
    var urlPengawas = root.getAttribute('data-url-pengawas') || '/admin/beranda/pengawas';
    var ikonHref = cariHrefIkon();
    var JEDA_GAGAL = 10000;
    var pewaktu = 0;
    var sedang = false;
    var snapshotTerakhir = null;
    var nilaiLama = {};

    function cariHrefIkon() {
      var use = root.querySelector('svg use');
      if (!use) return '/static/icons/ikon.svg';
      var href = use.getAttribute('href') || '';
      return href.split('#')[0] || '/static/icons/ikon.svg';
    }

    function jedaMs() {
      var d = parseInt(root.getAttribute('data-detik-segar'), 10);
      return (d > 0 ? d : 10) * 1000;
    }

    function jadwalkan(ms) {
      clearTimeout(pewaktu);
      pewaktu = setTimeout(function () { segarkan(false); }, ms);
    }

    var fmtAngka = (typeof Intl !== 'undefined' && Intl.NumberFormat) ? new Intl.NumberFormat('id-ID') : null;
    function ribuan(n) {
      var num = Number(n);
      if (isNaN(num)) return String(n);
      return fmtAngka ? fmtAngka.format(num) : String(num);
    }

    function el(tag, kelas, teks) {
      var node = document.createElement(tag);
      if (kelas) node.className = kelas;
      if (teks !== undefined && teks !== null) node.textContent = String(teks);
      return node;
    }

    function buatIkon(id) {
      var ns = 'http://www.w3.org/2000/svg';
      var svg = document.createElementNS(ns, 'svg');
      svg.setAttribute('class', 'ikon');
      svg.setAttribute('aria-hidden', 'true');
      var use = document.createElementNS(ns, 'use');
      use.setAttribute('href', ikonHref + '#' + id);
      svg.appendChild(use);
      return svg;
    }

    function buatBatangSVG(bagian, kelasTambahan, labelAria) {
      var ns = 'http://www.w3.org/2000/svg';
      var svg = document.createElementNS(ns, 'svg');
      svg.setAttribute('class', kelasTambahan ? 'batang-kemajuan ' + kelasTambahan : 'batang-kemajuan');
      svg.setAttribute('role', 'img');
      svg.setAttribute('aria-label', labelAria || '');
      svg.setAttribute('focusable', 'false');
      (bagian || []).forEach(function (b) {
        var sub = document.createElementNS(ns, 'svg');
        sub.setAttribute('class', b.kelas);
        sub.setAttribute('x', b.x + '%');
        sub.setAttribute('width', b.lebar + '%');
        sub.setAttribute('height', '100%');
        var rect = document.createElementNS(ns, 'rect');
        rect.setAttribute('width', '100%');
        rect.setAttribute('height', '100%');
        sub.appendChild(rect);
        svg.appendChild(sub);
      });
      return svg;
    }

    function setTeksDenganAnimasi(node, kunci, teksBaru, nilaiNumerik) {
      if (!node) return;
      var lama = nilaiLama[kunci];
      node.textContent = teksBaru;
      if (typeof nilaiNumerik === 'number' && !isNaN(nilaiNumerik)) {
        if (typeof lama === 'number' && lama !== nilaiNumerik) {
          node.setAttribute('data-berubah', nilaiNumerik > lama ? 'naik' : 'turun');
          clearTimeout(node._timerUbah);
          node._timerUbah = setTimeout(function () { node.removeAttribute('data-berubah'); }, 1200);
        }
        nilaiLama[kunci] = nilaiNumerik;
      }
    }

    function bacaNilaiAwal() {
      root.querySelectorAll('[data-angka], [data-pantau]').forEach(function (node) {
        var k = node.getAttribute('data-angka') || node.getAttribute('data-pantau');
        var n = parseInt(node.textContent, 10);
        if (k && !isNaN(n)) nilaiLama[k] = n;
      });
    }

    function tandaiStatus(keadaan, teks, jamTeks, iso, adaAktif) {
      var s = root.querySelector('[data-status-segar]');
      if (!s) return;
      s.setAttribute('data-keadaan', keadaan);
      var titik = s.querySelector('.titik-segar');
      if (titik && typeof adaAktif === 'boolean') {
        titik.classList.toggle('aktif', adaAktif);
      }
      var t = s.querySelector('[data-teks-segar]');
      if (!t || !teks) return;
      var jam = s.querySelector('[data-jam-segar]');
      if (!jam) {
        jam = document.createElement('time');
        jam.setAttribute('data-jam-segar', '');
      }
      if (jamTeks) jam.textContent = jamTeks;
      if (iso) jam.setAttribute('datetime', iso);
      t.replaceChildren(teks, jam, ' WIB');
    }

    function perbaruiSekolah(s) {
      if (!s) return;
      var namaEl = root.querySelector('[data-sekolah="nama"]');
      if (namaEl && s.nama) namaEl.textContent = s.nama;

      var siswaEl = root.querySelector('[data-angka="siswa"]');
      setTeksDenganAnimasi(siswaEl, 'siswa', s.total_siswa.ada ? ribuan(s.total_siswa.nilai) : '—', s.total_siswa.ada ? s.total_siswa.nilai : null);
      var subSiswa = root.querySelector('[data-sub="siswa"]');
      if (subSiswa) {
        if (s.ada_gender) subSiswa.textContent = ribuan(s.siswa_laki) + ' L · ' + ribuan(s.siswa_perempuan) + ' P';
        else if (s.siswa_aktif.ada) subSiswa.textContent = ribuan(s.siswa_aktif.nilai) + ' aktif';
        else subSiswa.textContent = 'Terdaftar';
      }

      var kelasEl = root.querySelector('[data-angka="kelas"]');
      setTeksDenganAnimasi(kelasEl, 'kelas', s.total_kelas.ada ? ribuan(s.total_kelas.nilai) : '—', s.total_kelas.ada ? s.total_kelas.nilai : null);
      var subKelas = root.querySelector('[data-sub="kelas"]');
      if (subKelas) {
        if (s.jenjang && s.jenjang.length) {
          subKelas.textContent = s.jenjang.map(function (j) { return j.label + ': ' + ribuan(j.kelas); }).join(' · ');
        } else {
          subKelas.textContent = 'Rombel aktif';
        }
      }

      var guruEl = root.querySelector('[data-angka="guru"]');
      setTeksDenganAnimasi(guruEl, 'guru', s.total_guru.ada ? ribuan(s.total_guru.nilai) : '—', s.total_guru.ada ? s.total_guru.nilai : null);

      var mapelEl = root.querySelector('[data-angka="mapel"]');
      setTeksDenganAnimasi(mapelEl, 'mapel', s.total_mapel.ada ? ribuan(s.total_mapel.nilai) : '—', s.total_mapel.ada ? s.total_mapel.nilai : null);

      var ruangEl = root.querySelector('[data-angka="ruang"]');
      setTeksDenganAnimasi(ruangEl, 'ruang', s.total_ruang.ada ? ribuan(s.total_ruang.nilai) : '—', s.total_ruang.ada ? s.total_ruang.nilai : null);
      var subRuang = root.querySelector('[data-sub="ruang"]');
      if (subRuang) {
        subRuang.textContent = s.ada_kapasitas ? (ribuan(s.kursi_terisi) + '/' + ribuan(s.kapasitas_kursi) + ' kursi terisi') : 'Ruang ujian';
      }
    }

    function buatTabelKelas(daftarKelas) {
      var tabel = el('table', 'tabel-kelas');
      var thead = el('thead');
      var trH = el('tr');
      var cols = [
        ['Kelas', ''],
        ['Selesai', 'kanan'],
        ['Belum', 'kanan'],
        ['Progres', '']
      ];
      cols.forEach(function (c) {
        var th = el('th', c[1], c[0]);
        th.setAttribute('scope', 'col');
        trH.appendChild(th);
      });
      thead.appendChild(trH);
      tabel.appendChild(thead);

      var tbody = el('tbody');
      daftarKelas.forEach(function (k) {
        var tr = el('tr', k.beres ? 'beres' : '');
        var th = el('th', '', k.nama);
        th.setAttribute('scope', 'row');
        tr.appendChild(th);

        var tdSelesai = el('td', 'kanan angka');
        tdSelesai.appendChild(document.createTextNode(String(k.selesai)));
        tdSelesai.appendChild(el('span', 'meta', '/' + k.peserta));
        tr.appendChild(tdSelesai);

        var tdBelum = el('td', 'kanan angka');
        if (k.beres) {
          tdBelum.appendChild(el('span', 'badge st-selesai', 'Selesai semua'));
        } else {
          tdBelum.appendChild(el('b', k.terkunci > 0 ? 'teks-perlu' : '', String(k.belum)));
        }
        tr.appendChild(tdBelum);

        var tdProgres = el('td');
        var selRinci = el('span', 'sel-rinci');
        selRinci.appendChild(el('strong', 'angka', k.persen + '%'));
        selRinci.appendChild(buatBatangSVG(k.bagian, '', k.nama + ': ' + k.selesai + ' dari ' + k.peserta + ' selesai'));
        if (k.rinci) selRinci.appendChild(el('span', 'meta', k.rinci));
        tdProgres.appendChild(selRinci);
        tr.appendChild(tdProgres);

        tbody.appendChild(tr);
      });
      tabel.appendChild(tbody);
      return tabel;
    }

    function perbaruiJadwal(data) {
      var wadahJadwal = root.querySelector('[data-wadah-jadwal]');
      if (!wadahJadwal) return;

      var detailsTerbuka = {};
      wadahJadwal.querySelectorAll('details[open][id]').forEach(function (d) { detailsTerbuka[d.id] = true; });

      var ringkas = data.ringkasan;
      var berlangsung = data.berlangsung || [];
      var hariIni = data.hari_ini || [];

      var labelJadwal = root.querySelector('[data-ringkas-jadwal]');
      if (labelJadwal) {
        if (berlangsung.length && hariIni.length) labelJadwal.textContent = berlangsung.length + ' berlangsung · ' + hariIni.length + ' akan datang';
        else if (berlangsung.length) labelJadwal.textContent = berlangsung.length + ' sedang berlangsung';
        else if (hariIni.length) labelJadwal.textContent = hariIni.length + ' akan datang hari ini';
        else labelJadwal.textContent = 'Tidak ada jadwal hari ini';
      }

      var frag = document.createDocumentFragment();
      if (ringkas.gagal_dasbor) {
        var galat = el('p', 'meta pesan-galat');
        galat.setAttribute('role', 'status');
        galat.appendChild(buatIkon('i-circle-alert'));
        galat.appendChild(el('span', '', 'Status peserta gagal dimuat. Tekan Segarkan untuk mencoba lagi.'));
        frag.appendChild(galat);
      }

      // Pita operasional + kotak pelanggaran
      var op = el('div', 'ringkas-operasional');
      if (berlangsung.length) {
        var blok = el('div', 'operasional-progres');
        var atas = el('div', 'operasional-atas');
        var kiri = el('div');
        var pLabel = el('p', 'operasional-label');
        pLabel.appendChild(document.createTextNode('Progres ujian berlangsung'));
        if (ringkas.online && ringkas.online.ada) {
          pLabel.appendChild(document.createTextNode(' · '));
          var onEl = el('span', 'angka');
          onEl.setAttribute('data-pantau', 'online');
          setTeksDenganAnimasi(onEl, 'online', String(ringkas.online.nilai), ringkas.online.nilai);
          pLabel.appendChild(onEl);
          pLabel.appendChild(document.createTextNode(' online'));
        }
        kiri.appendChild(pLabel);
        if (ringkas.mapel_live && ringkas.mapel_live.length) {
          var pMapel = el('p', 'operasional-mapel');
          pMapel.appendChild(el('strong', '', ringkas.mapel_live.join(', ')));
          kiri.appendChild(pMapel);
        }
        atas.appendChild(kiri);

        if (ringkas.peserta > 0) {
          var pSelesai = el('p', 'operasional-selesai angka');
          var sStrong = el('strong');
          sStrong.setAttribute('data-pantau', 'selesai');
          setTeksDenganAnimasi(sStrong, 'selesai', String(ringkas.selesai), ringkas.selesai);
          pSelesai.appendChild(sStrong);
          pSelesai.appendChild(document.createTextNode('/' + ringkas.peserta + ' selesai'));
          atas.appendChild(pSelesai);
        }
        blok.appendChild(atas);

        if (ringkas.peserta > 0) {
          blok.appendChild(buatBatangSVG(ringkas.bagian, 'batang-besar', ringkas.selesai + ' dari ' + ringkas.peserta + ' peserta selesai di semua ujian berlangsung'));
          var dl = el('dl', 'baris-status-live');
          [
            ['selesai-rinci', 'Selesai', 'bagian-selesai', ringkas.selesai, false],
            ['mengerjakan', 'Mengerjakan', 'bagian-mengerjakan', ringkas.mengerjakan, false],
            ['terkunci', 'Terkunci', 'bagian-terkunci', ringkas.terkunci, ringkas.terkunci > 0],
            ['belum', 'Belum mulai', 'bagian-belum', ringkas.belum_mulai, false]
          ].forEach(function (st) {
            var wrap = el('div', st[4] ? 'perlu' : '');
            var dt = el('dt');
            var kotak = el('span', 'kotak ' + st[2]);
            kotak.setAttribute('aria-hidden', 'true');
            dt.appendChild(kotak);
            dt.appendChild(document.createTextNode(st[1]));
            var dd = el('dd', 'angka');
            dd.setAttribute('data-pantau', st[0]);
            setTeksDenganAnimasi(dd, st[0], String(st[3]), st[3]);
            wrap.appendChild(dt);
            wrap.appendChild(dd);
            dl.appendChild(wrap);
          });
          blok.appendChild(dl);
        }
        op.appendChild(blok);
      } else {
        var tenang = el('div', 'operasional-tenang');
        tenang.appendChild(el('p', 'operasional-label', 'Status pelaksanaan'));
        if (hariIni.length) {
          var pUtama = el('p', 'operasional-utama');
          pUtama.appendChild(el('strong', '', hariIni.length + ' ujian siap dimulai hari ini'));
          pUtama.appendChild(document.createTextNode(' '));
          pUtama.appendChild(el('span', 'meta', 'mulai pukul ' + hariIni[0].jam_mulai + ' WIB'));
          tenang.appendChild(pUtama);
        } else {
          var pKosong = el('p', 'operasional-utama');
          pKosong.appendChild(el('strong', '', 'Tidak ada ujian hari ini'));
          tenang.appendChild(pKosong);
          if (data.berikutnya) {
            var pB = el('p', 'meta');
            pB.appendChild(document.createTextNode('Berikutnya '));
            pB.appendChild(el('b', '', data.berikutnya.judul));
            pB.appendChild(document.createTextNode(', ' + data.berikutnya.mulai_teks));
            if (data.berikutnya.ada_status && !data.berikutnya.siap) {
              pB.appendChild(document.createTextNode(' · '));
              pB.appendChild(el('span', 'teks-perlu', data.berikutnya.jumlah_soal === 0 ? 'belum ada soal' : 'belum ada kelas'));
            }
            tenang.appendChild(pB);
          } else {
            tenang.appendChild(el('p', 'meta', 'Belum ada ujian yang dijadwalkan.'));
          }
        }
        op.appendChild(tenang);
      }

      var jumlahPel = ringkas.pelanggaran_live;
      var labelPel = 'Pelanggaran ujian berlangsung';
      if (!berlangsung.length && ringkas.ada_pelanggaran_hari_ini) {
        jumlahPel = ringkas.pelanggaran_hari_ini;
        labelPel = 'Pelanggaran tercatat hari ini';
      }
      var kotakPel = el('div', 'kotak-pelanggaran' + (jumlahPel > 0 ? ' ada-pelanggaran' : ''));
      var pelInfo = el('div', 'pelanggaran-info');
      var pelLab = el('span', 'pelanggaran-label');
      pelLab.appendChild(buatIkon('i-shield-alert'));
      pelLab.appendChild(el('span', '', labelPel));
      var pelAngka = el('strong', 'pelanggaran-angka angka');
      pelAngka.setAttribute('data-pantau', 'pelanggaran');
      setTeksDenganAnimasi(pelAngka, 'pelanggaran', String(jumlahPel), jumlahPel);
      pelInfo.appendChild(pelLab);
      pelInfo.appendChild(pelAngka);
      kotakPel.appendChild(pelInfo);
      var aPel = el('a', 'tombol tombol-kecil ' + (jumlahPel > 0 ? 'tombol-peringatan-lembut' : 'tombol-hantu'), 'Lihat pelanggaran');
      aPel.href = '/admin/pelanggaran';
      kotakPel.appendChild(aPel);
      op.appendChild(kotakPel);
      frag.appendChild(op);

      // Sedang berlangsung
      if (berlangsung.length) {
        var grupLive = el('div', 'kelompok-jadwal');
        grupLive.appendChild(el('h3', 'subjudul-jadwal', 'Sedang berlangsung'));
        var olLive = el('ol', 'daftar-berlangsung-baru');
        berlangsung.forEach(function (u) {
          var li = el('li', 'item-ujian-aktif');
          var kepala = el('div', 'kepala-item-ujian');

          var waktu = el('div', 'waktu-item');
          waktu.appendChild(el('span', 'stempel-waktu angka', u.jam_mulai));
          waktu.appendChild(el('span', 'badge ' + (u.segera ? 'st-menunggu' : 'st-berlangsung'), u.sisa_teks));
          kepala.appendChild(waktu);

          var isi = el('div', 'isi-item-ujian');
          var barisJudul = el('div', 'judul-item-baris');
          var judulEl = el('span', 'judul-ujian', u.judul);
          judulEl.setAttribute('dir', 'auto');
          barisJudul.appendChild(judulEl);
          if (u.token) {
            var tokEl = el('span', 'stempel-token');
            tokEl.title = 'Token ujian';
            tokEl.appendChild(el('span', 'stempel-token-label', 'Token'));
            tokEl.appendChild(document.createTextNode(u.token));
            barisJudul.appendChild(tokEl);
          }
          isi.appendChild(barisJudul);
          var bagianMeta = [];
          if (u.tampil_mapel && u.nama_mapel) bagianMeta.push(u.nama_mapel);
          bagianMeta.push(u.rentang);
          if (u.nama_kelas) bagianMeta.push('Kelas ' + u.nama_kelas);
          if (u.ada_status) bagianMeta.push(ribuan(u.pelanggaran) + ' pelanggaran');
          isi.appendChild(el('span', 'meta', bagianMeta.join(' · ')));
          kepala.appendChild(isi);

          var aksi = el('div', 'aksi-item-ujian');
          var btnMon = el('a', 'tombol tombol-kecil tombol-lembut');
          btnMon.href = u.url_monitor;
          btnMon.setAttribute('aria-label', 'Monitor ' + u.judul);
          btnMon.appendChild(buatIkon('i-eye'));
          btnMon.appendChild(el('span', '', 'Monitor'));
          aksi.appendChild(btnMon);
          kepala.appendChild(aksi);
          li.appendChild(kepala);

          if (u.ada_status && (!u.kelas_atas || !u.kelas_atas.length)) {
            var tanpaKelas = el('div', 'ringkas-ujian-tanpa-kelas');
            if (u.peserta > 0) {
              tanpaKelas.appendChild(buatBatangSVG(u.bagian, '', u.selesai + ' dari ' + u.peserta + ' peserta selesai'));
            }
            tanpaKelas.appendChild(el('p', 'meta angka', u.selesai + ' selesai · ' + u.mengerjakan + ' mengerjakan · ' + u.terkunci + ' terkunci · ' + u.belum_mulai + ' belum mulai'));
            li.appendChild(tanpaKelas);
          }

          if (u.gagal_kelas) {
            var errK = el('p', 'meta pesan-galat rincian-kelas', 'Rincian kelas gagal dimuat. Angka di atas tetap benar.');
            errK.setAttribute('role', 'status');
            li.appendChild(errK);
          } else if (u.kelas_atas && u.kelas_atas.length) {
            var rincian = el('div', 'rincian-kelas');
            rincian.appendChild(buatTabelKelas(u.kelas_atas));
            if (u.kelas_lain && u.kelas_lain.length) {
              var detId = 'kelas-ujian-' + u.id;
              var det = el('details', 'kelas-lain');
              det.id = detId;
              if (detailsTerbuka[detId]) det.open = true;
              det.appendChild(el('summary', 'tombol tombol-kecil tombol-hantu', 'Lihat semua kelas (' + u.kelas_lain.length + ' lagi)'));
              det.appendChild(buatTabelKelas(u.kelas_lain));
              rincian.appendChild(det);
            }
            li.appendChild(rincian);
          }
          olLive.appendChild(li);
        });
        grupLive.appendChild(olLive);
        frag.appendChild(grupLive);
      }

      // Akan datang hari ini
      if (hariIni.length) {
        var grupDatang = el('div', 'kelompok-jadwal');
        grupDatang.appendChild(el('h3', 'subjudul-jadwal', 'Akan datang hari ini'));
        var olDatang = el('ol', 'daftar-akan-datang');
        hariIni.forEach(function (h) {
          var li = el('li', 'item-akan-datang');
          var w = el('div', 'waktu-datang');
          w.appendChild(el('span', 'stempel-waktu angka', h.jam_mulai));
          w.appendChild(el('span', 'meta', h.rentang));
          li.appendChild(w);

          var isi = el('div', 'isi-item-ujian');
          var judulDatang = el('span', 'judul-ujian', h.judul);
          judulDatang.setAttribute('dir', 'auto');
          isi.appendChild(judulDatang);
          var metaBag = [];
          if (h.tampil_mapel && h.nama_mapel) metaBag.push(h.nama_mapel);
          if (h.ada_status) {
            metaBag.push(ribuan(h.peserta) + ' peserta');
            metaBag.push(ribuan(h.jumlah_soal) + ' soal');
          } else {
            metaBag.push('Terjadwal hari ini');
          }
          isi.appendChild(el('span', 'meta', metaBag.join(' · ')));
          li.appendChild(isi);

          var st = el('div', 'status-datang');
          if (h.ada_status) {
            var kesiapan = el('span', 'kesiapan');
            if (h.siap) kesiapan.appendChild(el('span', 'badge st-selesai', 'Siap'));
            else if (h.jumlah_soal === 0) kesiapan.appendChild(el('span', 'badge st-menunggu', 'Belum ada soal'));
            else kesiapan.appendChild(el('span', 'badge st-menunggu', 'Belum ada kelas'));
            st.appendChild(kesiapan);
          }
          var aKelola = el('a', 'tombol tombol-kecil', 'Kelola');
          aKelola.href = h.url_soal;
          aKelola.setAttribute('aria-label', 'Buka ' + h.judul);
          st.appendChild(aKelola);
          li.appendChild(st);
          olDatang.appendChild(li);
        });
        grupDatang.appendChild(olDatang);
        frag.appendChild(grupDatang);
      }

      if (!berlangsung.length && !hariIni.length) {
        var kos = el('div', 'kosong-jadwal-hari');
        var aTambah = el('a', 'tombol tombol-lembut', 'Jadwalkan ujian');
        aTambah.href = '/admin/ujian?tambah=1';
        var aDaftar = el('a', 'tombol tombol-hantu', 'Lihat daftar ujian');
        aDaftar.href = '/admin/ujian';
        kos.appendChild(aTambah);
        kos.appendChild(aDaftar);
        frag.appendChild(kos);
      }

      wadahJadwal.replaceChildren(frag);
    }

    function perbaruiPengawas(p) {
      if (!p) return;
      var ringkasEl = root.querySelector('[data-ringkas-pengawas]');
      var ruang = p.ruang || [];
      var slot = p.slot || [];
      var baris = p.baris || [];
      if (ringkasEl) {
        if (ruang.length && slot.length) ringkasEl.textContent = p.total_terisi + ' dari ' + p.total_sel + ' penugasan terisi';
        else if (ruang.length) ringkasEl.textContent = ruang.length + ' ruang tersedia';
        else ringkasEl.textContent = 'Belum ada ruang ujian';
      }

      var wadahP = root.querySelector('[data-wadah-pengawas]');
      if (!wadahP) return;

      if (p.gagal) {
        var errP = el('p', 'meta pesan-galat');
        errP.setAttribute('role', 'status');
        errP.appendChild(buatIkon('i-circle-alert'));
        errP.appendChild(el('span', '', 'Data pengawas ruang gagal dimuat. Tekan Segarkan untuk mencoba lagi.'));
        wadahP.replaceChildren(errP);
        return;
      }
      if (!ruang.length) {
        var kR = el('div', 'kosong-pengawas');
        kR.appendChild(el('p', 'meta', 'Belum ada ruang ujian yang dibuat. Tambahkan ruang terlebih dahulu untuk menampilkan matriks pengawas.'));
        var aR = el('a', 'tombol tombol-kecil tombol-lembut', 'Tambah ruang');
        aR.href = '/admin/ruang';
        kR.appendChild(aR);
        wadahP.replaceChildren(kR);
        return;
      }
      if (!slot.length) {
        var kS = el('div', 'kosong-pengawas');
        kS.appendChild(el('p', 'meta', 'Belum ada jadwal ujian atau slot pengawas untuk hari ini (' + ruang.length + ' ruang siap dipakai).'));
        if (p.bisa_atur) {
          var bS = el('button', 'tombol tombol-kecil tombol-lembut', 'Tambah slot pengawas');
          bS.type = 'button';
          bS.setAttribute('data-buka-pengawas', '');
          kS.appendChild(bS);
        }
        wadahP.replaceChildren(kS);
        return;
      }

      var gulir = el('div', 'matriks-gulir');
      var tabel = el('table', 'tabel-matriks');
      var thead = el('thead');
      var trH = el('tr');
      var thR = el('th', 'kolom-ruang', 'Ruang');
      thR.setAttribute('scope', 'col');
      trH.appendChild(thR);

      slot.forEach(function (sl) {
        var th = el('th', 'kolom-slot' + (sl.status === 'berlangsung' ? ' slot-aktif' : ''));
        th.setAttribute('scope', 'col');
        var kp = el('div', 'slot-kepala');
        kp.appendChild(el('span', 'slot-jam angka', sl.rentang));
        var bdgKelas = sl.status === 'berlangsung' ? 'st-berlangsung' : (sl.status === 'selesai' ? 'st-selesai' : 'st-menunggu');
        kp.appendChild(el('span', 'badge ' + bdgKelas, sl.status_label));
        th.appendChild(kp);
        if (sl.mapel) {
          var sm = el('span', 'slot-mapel', sl.mapel);
          sm.title = sl.mapel;
          th.appendChild(sm);
        }
        trH.appendChild(th);
      });
      thead.appendChild(trH);
      tabel.appendChild(thead);

      var tbody = el('tbody');
      baris.forEach(function (b) {
        var tr = el('tr');
        var th = el('th', 'kolom-ruang');
        th.setAttribute('scope', 'row');
        var aRuang = el('a', 'ruang-nama-tautan', b.ruang.nama);
        aRuang.href = '/admin/ruang/' + b.ruang.id;
        aRuang.title = 'Lihat denah ' + b.ruang.nama;
        th.appendChild(aRuang);
        th.appendChild(el('span', 'meta angka', b.ruang.terisi + '/' + b.ruang.kursi + ' kursi'));
        if (b.ruang.komposisi) {
          var kSpan = el('span', 'ruang-kelas', b.ruang.komposisi);
          kSpan.title = b.ruang.komposisi;
          th.appendChild(kSpan);
        }
        tr.appendChild(th);

        (b.sel || []).forEach(function (s) {
          var cls = 'sel-pengawas' + (s.aktif ? ' slot-aktif' : '') + (!s.nama_guru ? ' kosong' : '') + (s.bentrok ? ' bentrok' : '');
          var td = el('td', cls);
          if (p.bisa_atur) {
            var btn = el('button', 'tombol-sel-pengawas');
            btn.type = 'button';
            btn.setAttribute('data-ubah-sel', '');
            btn.setAttribute('data-jam-mulai', s.jam_mulai);
            btn.setAttribute('data-jam-selesai', s.jam_selesai);
            btn.setAttribute('data-ruang-id', String(b.ruang.id));
            btn.setAttribute('aria-label', 'Atur pengawas ' + b.ruang.nama + ' pukul ' + s.jam_mulai + ' sampai ' + s.jam_selesai);
            if (s.nama_guru) {
              var ng = el('span', 'nama-pengawas', s.nama_guru);
              ng.setAttribute('dir', 'auto');
              btn.appendChild(ng);
              if (s.bentrok) btn.appendChild(el('span', 'tanda-bentrok', 'Ganda'));
            } else {
              btn.appendChild(el('span', 'pengawas-kosong', 'Belum diatur'));
            }
            td.appendChild(btn);
          } else if (s.nama_guru) {
            var ng2 = el('span', 'nama-pengawas', s.nama_guru);
            ng2.setAttribute('dir', 'auto');
            td.appendChild(ng2);
            if (s.bentrok) td.appendChild(el('span', 'tanda-bentrok', 'Ganda'));
          } else {
            td.appendChild(el('span', 'pengawas-kosong', 'Belum diatur'));
          }
          tr.appendChild(td);
        });
        tbody.appendChild(tr);
      });
      tabel.appendChild(tbody);
      gulir.appendChild(tabel);
      wadahP.replaceChildren(gulir);
    }

    function perbaruiPitaTindakan(data) {
      var pita = root.querySelector('[data-pita-tindakan]');
      if (!pita) return;
      var daftar = pita.querySelector('[data-pita-daftar]');
      var jumlahEl = pita.querySelector('[data-pita-jumlah]');
      var terkunci = (data.ringkasan && data.ringkasan.terkunci) || 0;
      var tindakan = data.tindakan || [];
      var total = tindakan.length + (terkunci > 0 ? 1 : 0);
      if (total === 0) {
        pita.hidden = true;
        if (daftar) daftar.replaceChildren();
        return;
      }
      pita.hidden = false;
      if (jumlahEl) jumlahEl.textContent = ribuan(total);
      if (!daftar) return;
      var frag = document.createDocumentFragment();
      if (terkunci > 0) {
        var liK = el('li');
        var aK = el('a', 'chip-tindakan mendesak');
        aK.href = '/admin/pemantauan';
        aK.appendChild(buatIkon('i-lock'));
        aK.appendChild(el('span', '', ribuan(terkunci) + ' siswa terkunci · Buka monitor'));
        liK.appendChild(aK);
        frag.appendChild(liK);
      }
      tindakan.forEach(function (t) {
        var li = el('li');
        var a = el('a', 'chip-tindakan' + (t.mendesak ? ' mendesak' : ''));
        a.href = t.href;
        a.appendChild(buatIkon(t.ikon || 'i-triangle-alert'));
        a.appendChild(el('span', '', t.teks + (t.ujian ? ' · ' + t.ujian : '')));
        li.appendChild(a);
        frag.appendChild(li);
      });
      daftar.replaceChildren(frag);
    }

    function terapkanData(data) {
      snapshotTerakhir = data;
      if (data.detik_segar) root.setAttribute('data-detik-segar', String(data.detik_segar));
      var tglEl = root.querySelector('[data-tanggal-ini]');
      if (tglEl && data.tanggal) tglEl.textContent = data.tanggal;

      var adaLive = data.berlangsung && data.berlangsung.length > 0;
      tandaiStatus('segar', adaLive ? 'Langsung · Diperbarui ' : 'Diperbarui ', data.jam_segar, data.iso, adaLive);

      perbaruiPitaTindakan(data);
      perbaruiSekolah(data.sekolah);
      perbaruiJadwal(data);
      perbaruiPengawas(data.pengawas);
    }

    function segarkan(paksa) {
      if (sedang) return;
      if (!paksa && document.hidden) { jadwalkan(jedaMs()); return; }
      var dlg = document.getElementById('dialog-pengawas');
      if (!paksa && dlg && dlg.open) { jadwalkan(jedaMs()); return; }

      var kendali = new AbortController();
      var batas = setTimeout(function () { kendali.abort(); }, 8000);
      sedang = true;
      tandaiStatus('memuat');

      fetch(urlLive, {
        signal: kendali.signal,
        credentials: 'same-origin',
        headers: { Accept: 'application/json' },
        cache: 'no-store'
      })
        .then(function (r) {
          if (r.redirected || r.status === 401 || r.status === 403) throw new Error('sesi');
          if (!r.ok) throw new Error('server');
          return r.json();
        })
        .then(function (data) {
          terapkanData(data);
          sedang = false;
          jadwalkan(jedaMs());
        })
        .catch(function (e) {
          sedang = false;
          if (e && e.message === 'sesi') {
            tandaiStatus('gagal', 'Sesi berakhir, muat ulang halaman · terakhir ');
            return;
          }
          tandaiStatus('gagal', 'Gagal memperbarui, mencoba lagi · terakhir ');
          jadwalkan(JEDA_GAGAL);
        })
        .finally(function () { clearTimeout(batas); });
    }

    // Dialog atur pengawas ruangan
    var dlg = document.getElementById('dialog-pengawas');
    function tampilToast(teks) {
      if (typeof window.CBT_TOAST === 'function') {
        window.CBT_TOAST(teks, 'sukses');
        return;
      }
      var area = document.querySelector('.wilayah-toast');
      if (!area) return;
      var t = el('div', 'toast toast-sukses', teks);
      t.setAttribute('role', 'status');
      area.replaceChildren(t);
      setTimeout(function () { if (t.parentNode) t.remove(); }, 3500);
    }

    function cekBentrokDialog() {
      if (!dlg) return;
      var peringatan = dlg.querySelector('[data-peringatan-bentrok]');
      if (!peringatan) return;
      var hitung = {};
      var nama = {};
      dlg.querySelectorAll('[data-ruang-select]').forEach(function (sel) {
        var val = sel.value;
        if (!val || val === '0') return;
        hitung[val] = (hitung[val] || 0) + 1;
        nama[val] = sel.options[sel.selectedIndex] ? sel.options[sel.selectedIndex].textContent : '';
      });
      var ganda = Object.keys(hitung).filter(function (k) { return hitung[k] > 1; }).map(function (k) { return nama[k]; });
      if (ganda.length) {
        peringatan.textContent = 'Catatan: ' + ganda.join(', ') + ' dipilih di lebih dari satu ruang pada jam ini.';
        peringatan.hidden = false;
      } else {
        peringatan.hidden = true;
        peringatan.textContent = '';
      }
    }

    function isiPilihanSlotDariSnapshot(jamMulai, jamSelesai) {
      if (!dlg || !snapshotTerakhir || !snapshotTerakhir.pengawas) return;
      var p = snapshotTerakhir.pengawas;
      var pilihSlot = dlg.querySelector('[data-pilih-slot]');
      var tglInput = dlg.querySelector('[data-pengawas-tanggal]');
      var inputMulai = dlg.querySelector('#pengawas-jam-mulai');
      var inputSelesai = dlg.querySelector('#pengawas-jam-selesai');
      var kustom = dlg.querySelector('[data-jam-kustom]');
      var wadahRuang = dlg.querySelector('[data-daftar-ruang-pengawas]');

      if (tglInput && p.tanggal) tglInput.value = p.tanggal;

      // Perbarui opsi slot
      if (pilihSlot) {
        var fragSlot = document.createDocumentFragment();
        (p.slot || []).forEach(function (sl) {
          var opt = document.createElement('option');
          opt.value = sl.jam_mulai + '|' + sl.jam_selesai;
          opt.textContent = sl.rentang + (sl.mapel ? ' · ' + sl.mapel : '') + ' (' + sl.status_label + ')';
          fragSlot.appendChild(opt);
        });
        var optLain = document.createElement('option');
        optLain.value = '__baru__';
        optLain.textContent = 'Slot jam lain';
        fragSlot.appendChild(optLain);
        pilihSlot.replaceChildren(fragSlot);
      }

      // Perbarui baris ruang + opsi guru aktif terbaru
      if (wadahRuang && p.ruang) {
        var fragR = document.createDocumentFragment();
        p.ruang.forEach(function (rg) {
          var baris = el('div', 'baris-pilih-pengawas');
          var lbl = el('label', 'label');
          lbl.setAttribute('for', 'pilih-ruang-' + rg.id);
          lbl.appendChild(el('span', '', rg.nama));
          var subRg = rg.terisi + '/' + rg.kursi + ' kursi' + (rg.komposisi ? ' · ' + rg.komposisi : '');
          lbl.appendChild(el('span', 'meta angka', subRg));
          var sel = el('select', 'select');
          sel.id = 'pilih-ruang-' + rg.id;
          sel.name = 'ruang_' + rg.id;
          sel.setAttribute('data-ruang-select', String(rg.id));
          var opt0 = document.createElement('option');
          opt0.value = '0';
          opt0.textContent = '— Belum ditugaskan —';
          sel.appendChild(opt0);
          (p.guru_aktif || []).forEach(function (g) {
            var opt = document.createElement('option');
            opt.value = String(g.id);
            opt.textContent = g.nama;
            sel.appendChild(opt);
          });
          baris.appendChild(lbl);
          baris.appendChild(sel);
          fragR.appendChild(baris);
        });
        wadahRuang.replaceChildren(fragR);
      }

      // Pilih slot aktif
      var targetNilai = (jamMulai && jamSelesai) ? (jamMulai + '|' + jamSelesai) : '';
      var cocok = false;
      if (pilihSlot && targetNilai) {
        Array.prototype.forEach.call(pilihSlot.options, function (o) {
          if (o.value === targetNilai) cocok = true;
        });
      }
      if (cocok && pilihSlot) {
        pilihSlot.value = targetNilai;
        if (kustom) kustom.hidden = true;
        if (inputMulai) inputMulai.value = jamMulai;
        if (inputSelesai) inputSelesai.value = jamSelesai;
      } else if (p.slot && p.slot.length && pilihSlot && !jamMulai) {
        var aktifSlot = p.slot.find(function (s) { return s.status === 'berlangsung'; }) || p.slot[0];
        pilihSlot.value = aktifSlot.jam_mulai + '|' + aktifSlot.jam_selesai;
        if (kustom) kustom.hidden = true;
        if (inputMulai) inputMulai.value = aktifSlot.jam_mulai;
        if (inputSelesai) inputSelesai.value = aktifSlot.jam_selesai;
      } else if (pilihSlot) {
        pilihSlot.value = '__baru__';
        if (kustom) kustom.hidden = false;
        if (inputMulai && jamMulai) inputMulai.value = jamMulai;
        if (inputSelesai && jamSelesai) inputSelesai.value = jamSelesai;
      }

      terapkanPilihanGuruUntukSlot(inputMulai ? inputMulai.value : '', inputSelesai ? inputSelesai.value : '');
    }

    function terapkanPilihanGuruUntukSlot(jm, js) {
      if (!dlg) return;
      var kunci = jm + '-' + js;
      var peta = {};
      if (snapshotTerakhir && snapshotTerakhir.pengawas && snapshotTerakhir.pengawas.baris) {
        snapshotTerakhir.pengawas.baris.forEach(function (b) {
          (b.sel || []).forEach(function (s) {
            if (s.slot_kunci === kunci && s.guru_id) peta[String(b.ruang.id)] = String(s.guru_id);
          });
        });
      }
      dlg.querySelectorAll('[data-ruang-select]').forEach(function (sel) {
        var rid = sel.getAttribute('data-ruang-select');
        sel.value = peta[rid] || '0';
      });
      cekBentrokDialog();
    }

    function bukaDialogPengawas(jamMulai, jamSelesai, fokusRuangID) {
      if (!dlg) return;
      var galat = dlg.querySelector('[data-galat-pengawas]');
      if (galat) { galat.hidden = true; galat.textContent = ''; }
      if (snapshotTerakhir) {
        isiPilihanSlotDariSnapshot(jamMulai, jamSelesai);
      } else {
        var pilihSlot = dlg.querySelector('[data-pilih-slot]');
        var inputMulai = dlg.querySelector('#pengawas-jam-mulai');
        var inputSelesai = dlg.querySelector('#pengawas-jam-selesai');
        var kustom = dlg.querySelector('[data-jam-kustom]');
        if (jamMulai && jamSelesai && pilihSlot) {
          var v = jamMulai + '|' + jamSelesai;
          var ada = Array.prototype.some.call(pilihSlot.options, function (o) { return o.value === v; });
          pilihSlot.value = ada ? v : '__baru__';
          if (kustom) kustom.hidden = ada;
          if (inputMulai) inputMulai.value = jamMulai;
          if (inputSelesai) inputSelesai.value = jamSelesai;
        }
        cekBentrokDialog();
      }
      if (!dlg.open) dlg.showModal();
      if (fokusRuangID) {
        var target = dlg.querySelector('[data-ruang-select="' + CSS.escape(String(fokusRuangID)) + '"]');
        if (target) { target.focus(); return; }
      }
      var awal = dlg.querySelector('#pengawas-slot, [data-ruang-select]');
      if (awal) awal.focus();
    }

    if (dlg) {
      dlg.addEventListener('change', function (e) {
        if (e.target.matches('[data-pilih-slot]')) {
          var val = e.target.value;
          var kustom = dlg.querySelector('[data-jam-kustom]');
          var inputMulai = dlg.querySelector('#pengawas-jam-mulai');
          var inputSelesai = dlg.querySelector('#pengawas-jam-selesai');
          if (val === '__baru__') {
            if (kustom) kustom.hidden = false;
            terapkanPilihanGuruUntukSlot(inputMulai ? inputMulai.value : '', inputSelesai ? inputSelesai.value : '');
          } else {
            var bag = val.split('|');
            if (kustom) kustom.hidden = true;
            if (inputMulai) inputMulai.value = bag[0] || '';
            if (inputSelesai) inputSelesai.value = bag[1] || '';
            terapkanPilihanGuruUntukSlot(bag[0] || '', bag[1] || '');
          }
        } else if (e.target.matches('[data-ruang-select]')) {
          cekBentrokDialog();
        }
      });

      var form = dlg.querySelector('[data-form-pengawas]');
      if (form) {
        form.addEventListener('submit', function (e) {
          e.preventDefault();
          var tombolSimpan = dlg.querySelector('[data-simpan-pengawas]');
          var galat = dlg.querySelector('[data-galat-pengawas]');
          var tgl = (dlg.querySelector('[data-pengawas-tanggal]') || {}).value || '';
          var jm = (dlg.querySelector('#pengawas-jam-mulai') || {}).value || '';
          var js = (dlg.querySelector('#pengawas-jam-selesai') || {}).value || '';
          var penugasan = {};
          dlg.querySelectorAll('[data-ruang-select]').forEach(function (sel) {
            var rid = sel.getAttribute('data-ruang-select');
            penugasan[rid] = parseInt(sel.value, 10) || 0;
          });
          if (galat) { galat.hidden = true; galat.textContent = ''; }
          if (tombolSimpan) {
            tombolSimpan.disabled = true;
            tombolSimpan.setAttribute('aria-busy', 'true');
          }
          fetch(urlPengawas, {
            method: 'POST',
            credentials: 'same-origin',
            headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
            body: JSON.stringify({ tanggal: tgl, jam_mulai: jm, jam_selesai: js, penugasan: penugasan })
          })
            .then(function (r) {
              return r.json().catch(function () { return {}; }).then(function (body) {
                if (!r.ok) throw new Error(body.pesan || 'Pengawas ruang gagal disimpan.');
                return body;
              });
            })
            .then(function (data) {
              terapkanData(data);
              dlg.close();
              tampilToast('Pengawas ruangan disimpan.');
              jadwalkan(jedaMs());
            })
            .catch(function (err) {
              if (galat) {
                galat.textContent = (err && err.message) || 'Pengawas ruang gagal disimpan.';
                galat.hidden = false;
              }
            })
            .finally(function () {
              if (tombolSimpan) {
                tombolSimpan.disabled = false;
                tombolSimpan.removeAttribute('aria-busy');
              }
            });
        });
      }

      dlg.addEventListener('click', function (e) {
        if (e.target.closest && e.target.closest('[data-tutup-pengawas]')) dlg.close();
      });
    }

    root.addEventListener('click', function (e) {
      var perbarui = e.target.closest && e.target.closest('[data-perbarui]');
      if (perbarui) { segarkan(true); return; }

      var buka = e.target.closest && e.target.closest('[data-buka-pengawas]');
      if (buka) { bukaDialogPengawas('', '', ''); return; }

      var sel = e.target.closest && e.target.closest('[data-ubah-sel]');
      if (sel) {
        bukaDialogPengawas(sel.getAttribute('data-jam-mulai'), sel.getAttribute('data-jam-selesai'), sel.getAttribute('data-ruang-id'));
      }
    });

    document.addEventListener('visibilitychange', function () {
      if (!document.hidden) segarkan(false);
    });

    bacaNilaiAwal();
    // Ambil snapshot pertama diam-diam setelah sebentar agar dialog pengawas punya data guru/slot sinkron
    jadwalkan(jedaMs());
    fetch(urlLive, { credentials: 'same-origin', headers: { Accept: 'application/json' }, cache: 'no-store' })
      .then(function (r) { return r.ok ? r.json() : null; })
      .then(function (d) { if (d) snapshotTerakhir = d; })
      .catch(function () {});
  }

  function inisialisasiBerandaGuru(root) {
    var JEDA_GAGAL = 15000;
    var pewaktu = 0;
    var sedang = false;
    var awal = potret();

    function semua(pilih, fn) { Array.prototype.forEach.call(root.querySelectorAll(pilih), fn); }

    function potret() {
      var o = { angka: {}, kunci: {}, jam: '' };
      semua('[data-pantau]', function (el) { o.angka[el.getAttribute('data-pantau')] = parseInt(el.textContent, 10); });
      semua('[data-kunci]', function (el) { o.kunci[el.getAttribute('data-kunci')] = true; });
      var j = root.querySelector('[data-jam-segar]');
      if (j) o.jam = j.textContent.slice(0, 5);
      return o;
    }

    function tandaiPerubahan() {
      semua('[data-pantau]', function (el) {
        var lama = awal.angka[el.getAttribute('data-pantau')];
        var kini = parseInt(el.textContent, 10);
        if (isNaN(lama) || isNaN(kini) || lama === kini) return;
        var beda = kini - lama;
        var tanda = document.createElement('span');
        tanda.className = 'ubah-angka';
        tanda.textContent = (beda > 0 ? '+' : '−') + Math.abs(beda) + ' sejak ' + awal.jam;
        el.insertAdjacentElement('afterend', tanda);
      });
      semua('[data-kunci]', function (el) {
        if (awal.kunci[el.getAttribute('data-kunci')]) return;
        var baris = el.querySelector('.baris-tindakan');
        if (!baris) return;
        var tanda = document.createElement('span');
        tanda.className = 'badge st-berlangsung';
        tanda.textContent = 'Baru';
        baris.appendChild(document.createTextNode(' '));
        baris.appendChild(tanda);
      });
    }

    function jeda() {
      var d = parseInt(root.getAttribute('data-detik-segar'), 10);
      return (d > 0 ? d : 30) * 1000;
    }

    function jadwalkan(ms) {
      clearTimeout(pewaktu);
      pewaktu = setTimeout(function () { segarkan(false); }, ms);
    }

    function tandai(keadaan, teks) {
      var s = root.querySelector('[data-status-segar]');
      if (!s) return;
      s.setAttribute('data-keadaan', keadaan);
      var t = s.querySelector('[data-teks-segar]');
      if (!t || !teks) return;
      var jam = s.querySelector('[data-jam-segar]');
      t.replaceChildren(teks, jam || '—', ' WIB');
    }

    function segarkan(paksa) {
      if (sedang) return;
      if (!paksa && document.hidden) { jadwalkan(jeda()); return; }
      var kendali = new AbortController();
      var batas = setTimeout(function () { kendali.abort(); }, 10000);
      sedang = true;
      tandai('memuat');
      fetch(location.href, { signal: kendali.signal, credentials: 'same-origin', headers: { Accept: 'text/html' }, cache: 'no-store' })
        .then(function (r) {
          if (r.redirected || r.status === 401 || r.status === 403) throw new Error('sesi');
          if (!r.ok) throw new Error('server');
          return r.text();
        })
        .then(function (html) {
          var baru = new DOMParser().parseFromString(html, 'text/html').querySelector('[data-beranda]');
          if (!baru) throw new Error('server');
          var aktif = document.activeElement;
          var pulihkan = root.contains(aktif);
          var rincian = aktif && aktif.closest('details');
          var tujuan = aktif && aktif.getAttribute('href');
          semua('details[open][id]', function (el) {
            var berikut = baru.querySelector('#' + CSS.escape(el.id));
            if (berikut) berikut.open = true;
          });
          root.setAttribute('data-detik-segar', baru.getAttribute('data-detik-segar') || '');
          root.replaceChildren.apply(root, Array.prototype.slice.call(baru.childNodes));
          tandaiPerubahan();
          if (pulihkan) {
            var fokus = rincian && root.querySelector('#' + CSS.escape(rincian.id) + ' summary');
            if (tujuan) fokus = Array.from(root.querySelectorAll('a')).find(function (a) {
              return a.getAttribute('href') === tujuan && a.getAttribute('aria-label') === aktif.getAttribute('aria-label');
            });
            (fokus || root.querySelector('[data-perbarui]')).focus({ preventScroll: true });
          }
          sedang = false;
          jadwalkan(jeda());
        })
        .catch(function (e) {
          sedang = false;
          if (e && e.message === 'sesi') {
            tandai('gagal', 'Sesi berakhir, muat ulang halaman untuk masuk lagi · data terakhir ');
            return;
          }
          tandai('gagal', 'Gagal memperbarui, mencoba lagi · data terakhir ');
          jadwalkan(JEDA_GAGAL);
        }).finally(function () { clearTimeout(batas); });
    }

    root.addEventListener('click', function (e) {
      var t = e.target.closest && e.target.closest('[data-perbarui]');
      if (t) segarkan(true);
    });
    document.addEventListener('visibilitychange', function () {
      if (!document.hidden) segarkan(false);
    });
    jadwalkan(jeda());
  }
})();
