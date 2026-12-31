(function () {
  "use strict";

  var akar = document.getElementById("akar-monitor");
  var dataEl = document.getElementById("data-monitor");
  if (!akar || !dataEl) {
    return;
  }

  var ujianId = akar.dataset.ujianId;
  var jedaMs = (Number(akar.dataset.jedaMonitor) || 2) * 1000;

  var elDaftar = document.getElementById("daftar-monitor");
  var elKerangka = document.getElementById("kerangka-monitor");
  var elKosong = document.getElementById("kosong-monitor");
  var elPita = document.getElementById("pita-galat-monitor");
  var elUmum = document.getElementById("umum-monitor");
  var elPerbarui = document.getElementById("waktu-perbarui");
  var elLabelTutup = document.getElementById("label-tutup-ujian");
  var elHitungTutup = document.getElementById("hitung-mundur-ujian");
  var filterBtns = akar.querySelectorAll(".tombol-filter");
  var elCari = document.getElementById("cari-monitor");
  var elKelas = document.getElementById("kelas-monitor");
  var elKosongSaring = document.getElementById("kosong-saring");
  var btnResetSaring = document.getElementById("reset-saring");
  var elJumlahSelesai = document.getElementById("jumlah-selesai");
  var elJumlahPeserta = document.getElementById("jumlah-peserta");
  var elJumlahSisa = document.getElementById("jumlah-sisa");
  var elJumlahTampil = document.getElementById("jumlah-tampil");
  var elJumlahSemua = document.getElementById("jumlah-semua");
  var elJumlahTindakan = document.getElementById("jumlah-tindakan");

  var kartuMap = new Map();
  var filterAktif = "semua";
  var kataCari = "";
  var kelasAktif = "";
  var dataTerakhir = null;
  var acuanPerfMs = 0;
  var kiniMs = 0;
  var selesaiMs = 0;
  var jumlahTindakanLalu = 0;
  var sudahRenderAwal = false;

  var timerPoll = null;
  var timerDetik = null;
  var backoffDetik = 0;
  var dihentikan = false;
  var sedangFetch = false;
  var perluPollUlang = false;

  var elTambahSemua = document.getElementById("tombol-tambah-semua");
  var elTambahSemuaHp = document.getElementById("tambah-semua-hp");

  var dlgKelola = document.getElementById("dlg-kelola");
  var elKelolaJudul = document.getElementById("kelola-judul");
  var elKelolaMeta = document.getElementById("kelola-meta");
  var elKelolaStatus = document.getElementById("kelola-status");
  var elKelolaTerjawab = document.getElementById("kelola-terjawab");
  var elKelolaPelanggaran = document.getElementById("kelola-pelanggaran");
  var elKelolaBarisSisa = document.getElementById("kelola-baris-sisa");
  var elKelolaKet = document.getElementById("kelola-ket");
  var elKelolaBagianWaktu = document.getElementById("kelola-bagian-waktu");
  var elKelolaBagianPaksa = document.getElementById("kelola-bagian-paksa");
  var elKelolaSisa = document.getElementById("kelola-sisa");
  var elKelolaGalat = document.getElementById("kelola-galat");
  var elKelolaSelesai = document.getElementById("kelola-status-selesai");
  var elKelolaBagianBuka = document.getElementById("kelola-bagian-buka");
  var elInputAlasan = document.getElementById("input-alasan-buka");
  var btnBukaKunci = document.getElementById("btn-buka-kunci");
  var elInputMenitSatu = document.getElementById("input-menit-satu");
  var btnTambahSatu = document.getElementById("btn-tambah-satu");
  var btnBukaPaksa = document.getElementById("btn-buka-paksa");
  var btnKelolaTutup = document.getElementById("btn-kelola-tutup");

  var dlgPaksa = document.getElementById("dlg-paksa");
  var elPaksaJudul = document.getElementById("paksa-judul");
  var elPaksaGalat = document.getElementById("paksa-galat");
  var btnPaksaBatal = document.getElementById("btn-paksa-batal");
  var btnPaksaYa = document.getElementById("btn-paksa-ya");

  var dlgSemua = document.getElementById("dlg-tambah-semua");
  var elSemuaInfo = document.getElementById("semua-info");
  var elInputMenitSemua = document.getElementById("input-menit-semua");
  var elSemuaGalat = document.getElementById("semua-galat");
  var btnSemuaBatal = document.getElementById("btn-semua-batal");
  var btnSemuaYa = document.getElementById("btn-semua-ya");

  var siswaIdAktif = 0;
  var tombolPemicu = null;
  var sedangAksi = false;
  var jumlahAktifTerakhir = 0;

  function pad2(n) {
    return (n < 10 ? "0" : "") + n;
  }

  // Hitung komponen jam WIB (+07:00) tanpa bergantung zona waktu perangkat pengawas.
  function bagianWIB(utcMs) {
    var d = new Date(utcMs + 7 * 3600 * 1000);
    return {
      jam: pad2(d.getUTCHours()),
      menit: pad2(d.getUTCMinutes()),
      detik: pad2(d.getUTCSeconds())
    };
  }

  function formatJamMenitWIB(utcMs) {
    var w = bagianWIB(utcMs);
    return w.jam + "." + w.menit;
  }

  function formatJamMenitDetikWIB(utcMs) {
    var w = bagianWIB(utcMs);
    return w.jam + "." + w.menit + "." + w.detik;
  }

  function formatMMSS(detik) {
    var d = Math.max(0, Math.floor(detik));
    return pad2(Math.floor(d / 60)) + ":" + pad2(d % 60);
  }

  // Sisa waktu siswa: MM:SS di bawah satu jam, J:MM:SS bila lebih.
  function formatSisa(detik) {
    var d = Math.max(0, Math.floor(detik));
    if (d < 3600) return formatMMSS(d);
    return Math.floor(d / 3600) + ":" + pad2(Math.floor((d % 3600) / 60)) + ":" + pad2(d % 60);
  }

  function formatHHMMSS(detik) {
    var d = Math.max(0, Math.floor(detik));
    var jam = Math.floor(d / 3600);
    var menit = Math.floor((d % 3600) / 60);
    var sisa = d % 60;
    return pad2(jam) + ":" + pad2(menit) + ":" + pad2(sisa);
  }

  function formatPerangkat(p) {
    if (p === "hp") return "HP";
    if (p === "laptop") return "Laptop";
    return "";
  }

  function formatLalu(detik) {
    if (detik < 60) return "baru saja";
    var menit = Math.floor(detik / 60);
    if (menit < 60) return menit + " menit lalu";
    return Math.floor(menit / 60) + " jam " + (menit % 60) + " menit lalu";
  }

  function formatDurasi(detik) {
    if (detik < 60) return detik + " dtk";
    var menit = Math.floor(detik / 60);
    if (menit < 60) return menit + " mnt";
    return Math.floor(menit / 60) + " jam " + (menit % 60) + " mnt";
  }

  // Jejak yang dicatat server: ujian dipindah ke perangkat lain dan detak yang putus.
  function teksJejak(s) {
    var bagian = [];
    if (s.pindah_perangkat > 0) bagian.push("Pindah perangkat " + s.pindah_perangkat + "x");
    if (s.putus_jumlah > 0) {
      bagian.push("Terputus " + s.putus_jumlah + "x, terlama " + formatDurasi(s.putus_terlama_detik || 0));
    }
    return bagian.join(" · ");
  }

  function teksCaraSelesai(cara) {
    if (cara === "siswa") return "Dikumpulkan siswa";
    if (cara === "waktu_habis") return "Waktu habis, dikumpulkan otomatis";
    if (cara === "paksa_pengawas") return "Dipaksa selesai oleh pengawas";
    if (cara === "autofinalize_kunci") return "Waktu habis saat terkunci";
    return "Sudah dikumpulkan";
  }

  function subSiswa(s) {
    return [s.nomor_peserta, s.kelas].filter(Boolean).join(" · ");
  }

  function klasifikasiStatus(b) {
    if (b.status === "keluar_paksa") {
      return {
        kunci: "terkunci",
        label: "Terkunci",
        lencana: "badge st-terkunci",
        tindakan: true,
        peringkat: 1,
        bingkai: "kartu-bahaya"
      };
    }
    if (b.status === "sedang_ujian" && !b.online) {
      var butuh = b.detik_tak_aktif > 120 || b.detik_tak_aktif === -1;
      return {
        kunci: "offline",
        label: "Offline",
        lencana: "badge st-menunggu",
        tindakan: butuh,
        peringkat: butuh ? 2 : 9,
        bingkai: ""
      };
    }
    if (b.status === "sedang_ujian" && b.online) {
      return {
        kunci: "mengerjakan",
        label: "Mengerjakan",
        lencana: "badge st-berlangsung",
        tindakan: false,
        peringkat: 9,
        bingkai: ""
      };
    }
    if (b.status === "selesai") {
      return {
        kunci: "selesai",
        label: "Selesai",
        lencana: "badge st-selesai",
        tindakan: false,
        peringkat: 9,
        bingkai: ""
      };
    }
    if (b.status === "belum_mulai") {
      return {
        kunci: "belum",
        label: "Belum masuk",
        lencana: "badge st-netral",
        tindakan: false,
        peringkat: 9,
        bingkai: ""
      };
    }
    return {
      kunci: "lain",
      label: "Tidak diketahui",
      lencana: "badge st-netral",
      tindakan: false,
      peringkat: 9,
      bingkai: ""
    };
  }

  function cocokFilter(st, filter) {
    if (filter === "semua") return true;
    if (filter === "tindakan") return st.tindakan;
    return st.kunci === filter;
  }

  function cocokSaring(entri) {
    if (!cocokFilter({ kunci: entri.statusKunci, tindakan: entri.tindakan }, filterAktif)) return false;
    if (kelasAktif && entri.kelas !== kelasAktif) return false;
    if (kataCari && entri.teksCari.indexOf(kataCari) === -1) return false;
    return true;
  }

  function setTeks(el, nilai) {
    if (el.textContent !== nilai) {
      el.textContent = nilai;
    }
  }

  function setKelas(el, nilai) {
    if (el.className !== nilai) {
      el.className = nilai;
    }
  }

  // Seluruh kartu membuka panel peserta lewat tombol nama (area kliknya selebar kartu).
  function buatKartu(siswaId) {
    var li = document.createElement("li");
    li.className = "kartu kartu-monitor";
    li.dataset.siswaId = String(siswaId);

    var info = document.createElement("div");
    info.className = "kartu-monitor-info";

    var nama = document.createElement("button");
    nama.type = "button";
    nama.className = "kartu-monitor-nama";
    nama.dir = "auto";
    nama.setAttribute("aria-haspopup", "dialog");
    nama.addEventListener("click", function () {
      tombolPemicu = nama;
      bukaDialogKelola(siswaId);
    });

    var sub = document.createElement("div");
    sub.className = "meta";
    info.appendChild(nama);
    info.appendChild(sub);

    var progres = document.createElement("progress");
    progres.className = "progres-peserta";
    progres.setAttribute("aria-hidden", "true");

    var status = document.createElement("div");
    status.className = "kartu-monitor-status";
    var lencana = document.createElement("span");
    lencana.className = "badge st-netral";
    var dijawab = document.createElement("span");
    dijawab.className = "angka kartu-monitor-jumlah";
    status.appendChild(lencana);
    status.appendChild(dijawab);

    li.appendChild(info);
    li.appendChild(progres);
    li.appendChild(status);

    return {
      li: li,
      nama: nama,
      sub: sub,
      lencana: lencana,
      dijawab: dijawab,
      progres: progres,
      statusKunci: "",
      tindakan: false,
      sisaDasar: 0,
      kelas: "",
      teksCari: ""
    };
  }

  // Waktu tetap berjalan untuk siswa offline, jadi sisa waktu ditampilkan untuk
  // semua sesi yang masih aktif (mengerjakan, offline, terkunci).
  function sesiAktif(kunci) {
    return kunci === "mengerjakan" || kunci === "terkunci" || kunci === "offline";
  }

  function teksKetKartu(b, st) {
    if (st.kunci === "terkunci") return "Menunggu dibuka pengawas";
    if (st.kunci === "offline") {
      if (b.detik_tak_aktif === -1) return "Belum pernah terhubung";
      return "Terakhir aktif " + formatJamMenitWIB(kiniMs - b.detik_tak_aktif * 1000) + " WIB (" + formatLalu(b.detik_tak_aktif) + ")";
    }
    if (st.kunci === "selesai") return teksCaraSelesai(b.cara_selesai);
    if (st.kunci === "belum") return "Belum memulai ujian";
    return "";
  }

  // Tik sejajar dengan batas detik penuh sejak acuan snapshot (bukan setInterval
  // 1000 ms yang melenceng fasenya), supaya hitungan mundur turun tepat satu
  // detik per tik dan tidak melompat atau menahan angka yang sama dua kali.
  function jadwalkanTikLokal() {
    if (timerDetik) {
      clearTimeout(timerDetik);
    }
    var lewat = performance.now() - acuanPerfMs;
    var tunda = 1000 - (lewat % 1000) + 20;
    timerDetik = setTimeout(function () {
      perbaruiTimerLokal();
      jadwalkanTikLokal();
    }, tunda);
  }

  function perbaruiTimerLokal() {
    if (!dataTerakhir) {
      return;
    }
    var lewatDetik = Math.max(0, Math.floor((performance.now() - acuanPerfMs) / 1000));

    if (selesaiMs > 0) {
      var sisaUjian = Math.floor((selesaiMs - (kiniMs + lewatDetik * 1000)) / 1000);
      if (sisaUjian <= 0) {
        if (jumlahAktifTerakhir > 0) {
          setTeks(elLabelTutup, "Jadwal berakhir, " + jumlahAktifTerakhir + " siswa masih aktif");
        } else {
          setTeks(elLabelTutup, "Ujian sudah ditutup");
        }
        setTeks(elHitungTutup, "00:00:00");
      } else {
        setTeks(elLabelTutup, "Ditutup dalam");
        setTeks(elHitungTutup, formatHHMMSS(sisaUjian));
      }
    }

    var baris = dataTerakhir.baris || [];
    for (var i = 0; i < baris.length; i++) {
      var b = baris[i];
      var entri = kartuMap.get(b.siswa_id);
      if (!entri) {
        continue;
      }
      if (sesiAktif(entri.statusKunci)) {
        var sisa = Math.max(0, entri.sisaDasar - lewatDetik);
        if (dlgKelola && dlgKelola.open && b.siswa_id === siswaIdAktif && elKelolaSisa) {
          setTeks(elKelolaSisa, formatSisa(sisa));
        }
      }
    }
  }

  function terapkanFilter() {
    for (var i = 0; i < filterBtns.length; i++) {
      var btn = filterBtns[i];
      btn.setAttribute("aria-pressed", btn.dataset.filter === filterAktif ? "true" : "false");
    }
    var jumlahTampil = 0;
    kartuMap.forEach(function (entri) {
      var tampil = cocokSaring(entri);
      entri.li.hidden = !tampil;
      if (tampil) jumlahTampil++;
    });
    setTeks(elJumlahTampil, String(jumlahTampil));
    setTeks(elJumlahSemua, String(kartuMap.size));
    if (elKosongSaring) {
      elKosongSaring.hidden = jumlahTampil > 0 || kartuMap.size === 0;
    }
  }

  // Rekap seluruh peserta, terlepas dari pencarian dan filter kartu.
  var rekapTerakhir = "";
  function tampilkanKelas(baris) {
    var kelas = new Map();
    baris.forEach(function (b) {
      var nama = b.kelas || "";
      var k = kelas.get(nama) || { nama: nama, total: 0, selesai: 0 };
      k.total++;
      if (b.status === "selesai") k.selesai++;
      kelas.set(nama, k);
    });
    var daftar = Array.from(kelas.values()).sort(function (a, b) {
      return a.nama.localeCompare(b.nama, "id", { numeric: true });
    });
    var rekap = JSON.stringify(daftar);
    if (rekap === rekapTerakhir) return;
    rekapTerakhir = rekap;
    var nama = daftar.map(function (k) { return k.nama; }).filter(Boolean);
    setTeks(document.getElementById("nama-kelas-monitor"), nama.length ? "Kelas " + nama.join(", ") + " · " : "");
    setTeks(document.getElementById("total-kelas-monitor"), nama.length + " kelas");
    var opsiBerubah = elKelas && (elKelas.options.length !== nama.length + 1 ||
      nama.some(function (n, i) { return elKelas.options[i + 1].value !== n; }));
    if (opsiBerubah) {
      if (nama.indexOf(kelasAktif) < 0 || nama.length < 2) kelasAktif = "";
      elKelas.replaceChildren(new Option("Semua kelas", ""));
      nama.forEach(function (n) { elKelas.add(new Option(n, n)); });
      elKelas.value = kelasAktif;
      elKelas.hidden = nama.length < 2;
    }
    var isi = document.getElementById("progres-kelas");
    isi.textContent = daftar.length ? "" : "Belum ada peserta.";
    daftar.forEach(function (k) {
      var label = document.createElement("label");
      var batang = document.createElement("progress");
      batang.className = "progres-soal";
      batang.max = k.total;
      batang.value = k.selesai;
      var angka = document.createElement("span");
      angka.textContent = Math.floor(100 * k.selesai / k.total) + "% · " + k.selesai + "/" + k.total + " selesai · " + (k.total - k.selesai) + " belum";
      label.append(k.nama || "Tanpa kelas", batang, angka);
      isi.appendChild(label);
    });
  }

  function renderSnapshot(mon) {
    dataTerakhir = mon;
    acuanPerfMs = performance.now();
    if (timerDetik) {
      jadwalkanTikLokal();
    }
    kiniMs = Date.parse(mon.kini) || Date.now();
    selesaiMs = mon.selesai ? Date.parse(mon.selesai) : 0;

    setTeks(elPerbarui, formatJamMenitDetikWIB(kiniMs));

    var baris = Array.isArray(mon.baris) ? mon.baris : [];
    tampilkanKelas(baris);
    var jumlahSoal = mon.jumlah_soal || 0;

    if (elKerangka) {
      elKerangka.hidden = true;
    }
    if (elKosong) {
      elKosong.hidden = baris.length > 0;
    }

    var hitung = {
      semua: baris.length,
      tindakan: 0,
      terkunci: 0,
      offline: 0,
      mengerjakan: 0,
      selesai: 0,
      belum: 0
    };

    var terurut = new Array(baris.length);
    for (var i = 0; i < baris.length; i++) {
      var b = baris[i];
      var st = klasifikasiStatus(b);
      if (st.tindakan) hitung.tindakan++;
      if (hitung[st.kunci] !== undefined) hitung[st.kunci]++;
      terurut[i] = { b: b, st: st, indeksAsli: i };
    }

    terurut.sort(function (a, z) {
      if (a.st.peringkat !== z.st.peringkat) {
        return a.st.peringkat - z.st.peringkat;
      }
      return a.indeksAsli - z.indeksAsli;
    });

    for (var j = 0; j < filterBtns.length; j++) {
      var fBtn = filterBtns[j];
      var spanHitung = fBtn.querySelector("[data-hitung]");
      if (spanHitung) {
        setTeks(spanHitung, String(hitung[fBtn.dataset.filter] || 0));
      }
    }

    if (sudahRenderAwal && hitung.tindakan > jumlahTindakanLalu && elUmum) {
      var pesanUmum = hitung.tindakan + " siswa perlu tindakan";
      elUmum.textContent = "";
      window.requestAnimationFrame(function () {
        elUmum.textContent = pesanUmum;
      });
    }
    jumlahTindakanLalu = hitung.tindakan;
    sudahRenderAwal = true;
    jumlahAktifTerakhir = hitung.terkunci + hitung.offline + hitung.mengerjakan;
    if (elTambahSemua) {
      elTambahSemua.disabled = jumlahAktifTerakhir === 0;
    }
    if (elTambahSemuaHp) elTambahSemuaHp.disabled = jumlahAktifTerakhir === 0;
    if (elJumlahSelesai) setTeks(elJumlahSelesai, String(hitung.selesai));
    if (elJumlahPeserta) setTeks(elJumlahPeserta, String(hitung.semua));
    if (elJumlahSisa) setTeks(elJumlahSisa, String(hitung.semua - hitung.selesai));
    if (elJumlahTindakan) {
      setTeks(elJumlahTindakan, String(hitung.tindakan));
      setKelas(elJumlahTindakan, hitung.tindakan > 0 ? "status-bahaya" : "");
    }

    var hadirIds = new Set();
    var fragBaru = document.createDocumentFragment();
    var semuaBaru = kartuMap.size === 0;

    for (var k = 0; k < terurut.length; k++) {
      var item = terurut[k];
      var s = item.b;
      var cls = item.st;
      hadirIds.add(s.siswa_id);

      var entri = kartuMap.get(s.siswa_id);
      if (!entri) {
        entri = buatKartu(s.siswa_id);
        kartuMap.set(s.siswa_id, entri);
      }

      entri.statusKunci = cls.kunci;
      entri.tindakan = cls.tindakan;
      entri.sisaDasar = s.sisa_detik || 0;
      entri.kelas = s.kelas || "";
      entri.teksCari = ((s.nama || "") + " " + (s.nomor_peserta || "")).toLowerCase();

      setKelas(entri.li, cls.bingkai ? "kartu kartu-monitor " + cls.bingkai : "kartu kartu-monitor");
      setTeks(entri.nama, s.nama || "");
      entri.nama.title = s.nama || "";
      setTeks(entri.sub, subSiswa(s));
      setKelas(entri.lencana, cls.lencana);
      setTeks(entri.lencana, cls.label);

      var jumlahDijawab = s.dijawab || 0;
      entri.li.dataset.statusPeserta = cls.kunci;
      entri.progres.max = Math.max(1, jumlahSoal);
      entri.progres.value = jumlahDijawab;
      setTeks(entri.dijawab, jumlahDijawab + "/" + jumlahSoal);
      entri.dijawab.setAttribute("aria-label", jumlahDijawab + " dari " + jumlahSoal + " soal terjawab");

      if (semuaBaru) {
        fragBaru.appendChild(entri.li);
      } else {
        var nodeSekarang = elDaftar.children[k];
        if (nodeSekarang !== entri.li) {
          elDaftar.insertBefore(entri.li, nodeSekarang || null);
        }
      }
    }

    if (semuaBaru) {
      elDaftar.appendChild(fragBaru);
    } else {
      kartuMap.forEach(function (entri, sid) {
        if (!hadirIds.has(sid)) {
          if (entri.li.parentNode === elDaftar) {
            elDaftar.removeChild(entri.li);
          }
          kartuMap.delete(sid);
        }
      });
    }

    terapkanFilter();
    perbaruiTimerLokal();
    if (dlgKelola && dlgKelola.open) {
      perbaruiIsiDialogKelola();
    }
    if (dlgSemua && dlgSemua.open && elSemuaInfo) {
      setTeks(elSemuaInfo, jumlahAktifTerakhir + " siswa aktif (mengerjakan, offline, atau terkunci) akan mendapat tambahan waktu.");
    }
  }

  function tampilGalat(pesan) {
    if (!elPita) return;
    setTeks(elPita, pesan);
    elPita.hidden = false;
  }

  function sembunyiGalat() {
    if (!elPita) return;
    elPita.hidden = true;
  }

  function jadwalkanPoll(ms) {
    if (dihentikan || document.hidden) {
      return;
    }
    if (timerPoll) {
      clearTimeout(timerPoll);
    }
    timerPoll = setTimeout(ambilMonitor, ms);
  }

  function ambilMonitor() {
    if (dihentikan || document.hidden || sedangFetch) {
      return;
    }
    sedangFetch = true;
    fetch("/api/ujian/" + ujianId + "/monitor", {
      method: "GET",
      credentials: "same-origin"
    }).then(function (res) {
      sedangFetch = false;
      if (res.status === 401) {
        dihentikan = true;
        window.location.replace("/login");
        return;
      }
      if (res.status === 403 || res.status === 404) {
        dihentikan = true;
        tampilGalat("Akses ke monitor ujian ini sudah tidak tersedia.");
        return;
      }
      if (!res.ok) {
        throw new Error("HTTP " + res.status);
      }
      return res.json().then(function (mon) {
        backoffDetik = 0;
        sembunyiGalat();
        renderSnapshot(mon);
        if (perluPollUlang) {
          perluPollUlang = false;
          jadwalkanPoll(0);
        } else {
          jadwalkanPoll(jedaMs);
        }
      });
    }).catch(function () {
      sedangFetch = false;
      if (dihentikan) {
        return;
      }
      var cap = kiniMs ? formatJamMenitDetikWIB(kiniMs) : "--.--.--";
      tampilGalat("Koneksi terputus. Data terakhir pukul " + cap + ".");
      if (perluPollUlang) {
        perluPollUlang = false;
        jadwalkanPoll(0);
        return;
      }
      backoffDetik = backoffDetik === 0 ? 2 : Math.min(30, backoffDetik * 2);
      var tundaMs = (backoffDetik + Math.random()) * 1000;
      jadwalkanPoll(tundaMs);
    });
  }

  function ambilMonitorSegera() {
    if (dihentikan) {
      return;
    }
    if (timerPoll) {
      clearTimeout(timerPoll);
      timerPoll = null;
    }
    if (sedangFetch) {
      perluPollUlang = true;
      return;
    }
    ambilMonitor();
  }

  function cariBarisSiswa(sid) {
    if (!dataTerakhir || !Array.isArray(dataTerakhir.baris)) {
      return null;
    }
    for (var i = 0; i < dataTerakhir.baris.length; i++) {
      if (dataTerakhir.baris[i].siswa_id === sid) {
        return dataTerakhir.baris[i];
      }
    }
    return null;
  }

  function tampilToast(pesan) {
    if (typeof window.CBT_TOAST === "function") window.CBT_TOAST(pesan, "sukses");
  }

  function tampilGalatDialog(el, pesan) {
    if (!el) return;
    setTeks(el, pesan);
    el.hidden = false;
  }

  function sembunyiGalatDialog(el) {
    if (!el) return;
    setTeks(el, "");
    el.hidden = true;
  }

  function petaGalatKode(kode, untukBuka) {
    if (kode === "konflik") return "Siswa ini sudah tidak terkunci.";
    if (kode === "waktu_habis") return "Waktu siswa ini sudah habis. Tambah waktu dulu, lalu buka kunci.";
    if (kode === "sudah_selesai") return "Siswa ini sudah selesai.";
    if (kode === "sesi_tidak_aktif") return "Sesi siswa ini sudah tidak aktif.";
    if (kode === "tidak_valid") {
      return untukBuka ? "Alasan terlalu panjang, maksimal 255 karakter." : "Isi menit dari 1 sampai 120.";
    }
    if (kode === "tidak_ditemukan") return "Data siswa tidak ditemukan. Muat ulang halaman.";
    return "Status belum pasti. Periksa kartu siswa sebelum mencoba lagi.";
  }

  function validasiMenit(inputEl) {
    var raw = String((inputEl && inputEl.value) || "").trim();
    if (!/^\d+$/.test(raw)) {
      return 0;
    }
    var m = Number(raw);
    return m >= 1 && m <= 120 ? m : 0;
  }

  function setSibukDialog(dlg, btn, labelAsli, sibuk) {
    if (dlg) {
      var btns = dlg.querySelectorAll("button");
      for (var i = 0; i < btns.length; i++) {
        btns[i].disabled = sibuk;
      }
    }
    if (btn) {
      if (sibuk) {
        btn.setAttribute("aria-busy", "true");
        setTeks(btn, "Memproses");
      } else {
        btn.removeAttribute("aria-busy");
        setTeks(btn, labelAsli);
      }
    }
  }

  function perbaruiIsiDialogKelola() {
    if (!dlgKelola) return;
    var s = cariBarisSiswa(siswaIdAktif);
    var jumlahSoal = (dataTerakhir && dataTerakhir.jumlah_soal) || 0;
    var batasPel = (dataTerakhir && dataTerakhir.batas_pelanggaran) || 0;

    if (!s) {
      return;
    }

    var cls = klasifikasiStatus(s);
    var aktif = sesiAktif(cls.kunci);
    setTeks(elKelolaJudul, s.nama || "");
    setTeks(elKelolaMeta, subSiswa(s));
    setTeks(elKelolaStatus, cls.label);
    setKelas(elKelolaStatus, cls.kunci === "terkunci" ? "status-bahaya" : "");
    setTeks(elKelolaTerjawab, (s.dijawab || 0) + " dari " + jumlahSoal);
    setTeks(elKelolaPelanggaran, (s.pelanggaran || 0) + " dari " + batasPel);
    setTeks(elKelolaSisa, formatSisa(s.sisa_detik || 0));
    elKelolaBarisSisa.hidden = !aktif;

    // Rincian yang tidak dimuat di kartu: keterangan status, perangkat, dan jejak koneksi.
    var ket = [cls.kunci === "terkunci" ? "" : teksKetKartu(s, cls), formatPerangkat(s.perangkat), cls.kunci === "belum" ? "" : teksJejak(s)].filter(Boolean).join(" · ");
    setTeks(elKelolaKet, ket);
    elKelolaKet.hidden = !ket;

    setTeks(elKelolaSelesai, cls.kunci === "selesai" ? "Siswa ini sudah selesai. Tidak ada tindakan yang bisa dilakukan." : "Siswa ini belum memulai ujian.");
    elKelolaSelesai.hidden = aktif;
    elKelolaBagianBuka.hidden = cls.kunci !== "terkunci";
    elKelolaBagianWaktu.hidden = !aktif;
    elKelolaBagianPaksa.hidden = !aktif;
    if (!sedangAksi) {
      btnBukaKunci.disabled = cls.kunci !== "terkunci";
      btnTambahSatu.disabled = !aktif;
      btnBukaPaksa.disabled = !aktif;
    }
  }

  function bukaDialogKelola(sid) {
    if (!dlgKelola) return;
    siswaIdAktif = sid;
    sembunyiGalatDialog(elKelolaGalat);
    if (elInputAlasan) elInputAlasan.value = "";
    if (elInputMenitSatu) elInputMenitSatu.value = "10";
    perbaruiIsiDialogKelola();
    dlgKelola.showModal();
  }

  function tutupSemuaDialog() {
    if (dlgPaksa && dlgPaksa.open) dlgPaksa.close();
    if (dlgKelola && dlgKelola.open) dlgKelola.close();
    if (dlgSemua && dlgSemua.open) dlgSemua.close();
  }

  function kirimAksi(url, payload, opsi) {
    if (sedangAksi) {
      return;
    }
    sedangAksi = true;
    setSibukDialog(opsi.dlg, opsi.btn, opsi.labelAsli, true);
    sembunyiGalatDialog(opsi.elGalat);

    function selesai() {
      sedangAksi = false;
      setSibukDialog(opsi.dlg, opsi.btn, opsi.labelAsli, false);
      if (dlgKelola && dlgKelola.open) {
        perbaruiIsiDialogKelola();
      }
    }

    fetch(url, {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    }).then(function (res) {
      if (res.status === 401) {
        selesai();
        dihentikan = true;
        window.location.replace("/login");
        return;
      }
      return res.json().catch(function () {
        return {};
      }).then(function (body) {
        selesai();
        if (res.ok) {
          if (opsi.dlg && opsi.dlg.open) opsi.dlg.close();
          if (opsi.tutupKelola && dlgKelola && dlgKelola.open) dlgKelola.close();
          tampilToast(opsi.pesanSukses(body));
          ambilMonitorSegera();
          return;
        }
        var kode = (body && body.error && body.error.kode) || "";
        if (kode === "terlarang") {
          tutupSemuaDialog();
          dihentikan = true;
          tampilGalat("Akses ke monitor ujian ini sudah tidak tersedia.");
          return;
        }
        tampilGalatDialog(opsi.elGalat, petaGalatKode(kode, opsi.untukBuka));
        ambilMonitorSegera();
      });
    }).catch(function () {
      selesai();
      tampilGalatDialog(opsi.elGalat, "Status belum pasti. Periksa kartu siswa sebelum mencoba lagi.");
      ambilMonitorSegera();
    });
  }

  if (dlgKelola) {
    dlgKelola.addEventListener("close", function () {
      if (tombolPemicu && !tombolPemicu.hidden && typeof tombolPemicu.focus === "function") {
        tombolPemicu.focus();
      }
    });
  }
  if (btnKelolaTutup) {
    btnKelolaTutup.addEventListener("click", function () {
      if (!sedangAksi && dlgKelola && dlgKelola.open) dlgKelola.close();
    });
  }
  if (btnBukaKunci) {
    btnBukaKunci.addEventListener("click", function () {
      var s = cariBarisSiswa(siswaIdAktif);
      if (!s || !s.sesi_id) {
        tampilGalatDialog(elKelolaGalat, "Data siswa tidak ditemukan. Muat ulang halaman.");
        return;
      }
      var nama = s.nama || "";
      var alasan = elInputAlasan ? elInputAlasan.value : "";
      kirimAksi("/api/staf/sesi/" + s.sesi_id + "/buka-kunci", { alasan: alasan }, {
        dlg: dlgKelola,
        btn: btnBukaKunci,
        labelAsli: "Buka kunci",
        elGalat: elKelolaGalat,
        untukBuka: true,
        pesanSukses: function () {
          return "Kunci " + nama + " dibuka.";
        }
      });
    });
  }
  if (btnTambahSatu) {
    btnTambahSatu.addEventListener("click", function () {
      var m = validasiMenit(elInputMenitSatu);
      if (!m) {
        tampilGalatDialog(elKelolaGalat, "Isi menit dari 1 sampai 120.");
        return;
      }
      var s = cariBarisSiswa(siswaIdAktif);
      if (!s || !s.sesi_id) {
        tampilGalatDialog(elKelolaGalat, "Data siswa tidak ditemukan. Muat ulang halaman.");
        return;
      }
      var nama = s.nama || "";
      kirimAksi("/api/ujian/" + ujianId + "/tambah-waktu", { menit: m, sesi_id: s.sesi_id }, {
        dlg: dlgKelola,
        btn: btnTambahSatu,
        labelAsli: "Tambah waktu",
        elGalat: elKelolaGalat,
        pesanSukses: function () {
          return "Waktu " + nama + " ditambah " + m + " menit.";
        }
      });
    });
  }
  if (btnBukaPaksa) {
    btnBukaPaksa.addEventListener("click", function () {
      var s = cariBarisSiswa(siswaIdAktif);
      if (!s || !dlgPaksa) return;
      sembunyiGalatDialog(elPaksaGalat);
      setTeks(elPaksaJudul, "Paksa selesai ujian " + (s.nama || "") + "?");
      dlgPaksa.showModal();
    });
  }
  if (btnPaksaBatal) {
    btnPaksaBatal.addEventListener("click", function () {
      if (!sedangAksi && dlgPaksa && dlgPaksa.open) dlgPaksa.close();
    });
  }
  if (btnPaksaYa) {
    btnPaksaYa.addEventListener("click", function () {
      var s = cariBarisSiswa(siswaIdAktif);
      if (!s || !s.sesi_id) {
        tampilGalatDialog(elPaksaGalat, "Data siswa tidak ditemukan. Muat ulang halaman.");
        return;
      }
      var nama = s.nama || "";
      kirimAksi("/api/staf/sesi/" + s.sesi_id + "/paksa-selesai", {}, {
        dlg: dlgPaksa,
        btn: btnPaksaYa,
        labelAsli: "Ya, paksa selesai",
        elGalat: elPaksaGalat,
        tutupKelola: true,
        pesanSukses: function () {
          return "Ujian " + nama + " diselesaikan.";
        }
      });
    });
  }
  if (elTambahSemua) {
    elTambahSemua.addEventListener("click", function () {
      if (!dlgSemua || jumlahAktifTerakhir === 0) return;
      sembunyiGalatDialog(elSemuaGalat);
      if (elInputMenitSemua) elInputMenitSemua.value = "10";
      setTeks(elSemuaInfo, jumlahAktifTerakhir + " siswa aktif (mengerjakan, offline, atau terkunci) akan mendapat tambahan waktu.");
      dlgSemua.showModal();
    });
  }
  if (elTambahSemuaHp && elTambahSemua) {
    elTambahSemuaHp.addEventListener("click", function () { elTambahSemua.click(); });
  }
  if (dlgSemua) {
    dlgSemua.addEventListener("close", function () {
      if (elTambahSemua && !elTambahSemua.disabled && typeof elTambahSemua.focus === "function") {
        elTambahSemua.focus();
      }
    });
  }
  if (btnSemuaBatal) {
    btnSemuaBatal.addEventListener("click", function () {
      if (!sedangAksi && dlgSemua && dlgSemua.open) dlgSemua.close();
    });
  }
  if (btnSemuaYa) {
    btnSemuaYa.addEventListener("click", function () {
      var m = validasiMenit(elInputMenitSemua);
      if (!m) {
        tampilGalatDialog(elSemuaGalat, "Isi menit dari 1 sampai 120.");
        return;
      }
      kirimAksi("/api/ujian/" + ujianId + "/tambah-waktu", { menit: m }, {
        dlg: dlgSemua,
        btn: btnSemuaYa,
        labelAsli: "Tambah waktu",
        elGalat: elSemuaGalat,
        pesanSukses: function (body) {
          var jml = body && typeof body.jumlah === "number" ? body.jumlah : 0;
          if (jml === 0) {
            return "Tidak ada siswa yang sedang mengerjakan.";
          }
          return "Waktu " + jml + " siswa ditambah " + m + " menit.";
        }
      });
    });
  }

  for (var i = 0; i < filterBtns.length; i++) {
    filterBtns[i].addEventListener("click", function (e) {
      filterAktif = e.currentTarget.dataset.filter || "semua";
      terapkanFilter();
    });
  }
  if (elCari) {
    elCari.addEventListener("input", function () {
      kataCari = elCari.value.trim().toLowerCase();
      terapkanFilter();
    });
  }
  if (elKelas) {
    elKelas.addEventListener("change", function () {
      kelasAktif = elKelas.value;
      terapkanFilter();
    });
  }
  if (btnResetSaring) {
    btnResetSaring.addEventListener("click", function () {
      filterAktif = "semua";
      kataCari = "";
      kelasAktif = "";
      if (elCari) elCari.value = "";
      if (elKelas) elKelas.value = "";
      terapkanFilter();
      if (elCari) elCari.focus();
    });
  }

  document.addEventListener("visibilitychange", function () {
    if (dihentikan) {
      return;
    }
    if (document.hidden) {
      if (timerPoll) {
        clearTimeout(timerPoll);
        timerPoll = null;
      }
    } else {
      ambilMonitor();
    }
  });

  try {
    var awal = JSON.parse(dataEl.textContent || "{}");
    renderSnapshot(awal);
  } catch (_err) {
    tampilGalat("Data awal monitor tidak dapat dibaca.");
  }

  jadwalkanTikLokal();
  jadwalkanPoll(jedaMs);
})();
