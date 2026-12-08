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

  var kartuMap = new Map();
  var filterAktif = "semua";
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
    return "-";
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
        bingkai: butuh ? "kartu-aksen" : ""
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

  function buatKartu(siswaId) {
    var li = document.createElement("li");
    li.className = "kartu kartu-monitor";
    li.dataset.siswaId = String(siswaId);

    var atas = document.createElement("div");
    atas.className = "kartu-monitor-atas";

    var no = document.createElement("span");
    no.className = "penanda angka";

    var info = document.createElement("div");
    info.className = "kartu-monitor-info";

    var nama = document.createElement("div");
    nama.className = "kartu-monitor-nama";

    var sub = document.createElement("div");
    sub.className = "meta";

    info.appendChild(nama);
    info.appendChild(sub);
    atas.appendChild(no);
    atas.appendChild(info);

    var bawah = document.createElement("div");
    bawah.className = "kartu-monitor-bawah";

    var lencana = document.createElement("span");
    lencana.className = "badge st-netral";

    var kanan = document.createElement("div");
    kanan.className = "kartu-monitor-kanan meta angka";

    var dijawab = document.createElement("span");
    var pelanggaran = document.createElement("span");
    var waktu = document.createElement("span");

    kanan.appendChild(dijawab);
    kanan.appendChild(pelanggaran);
    kanan.appendChild(waktu);
    bawah.appendChild(lencana);
    bawah.appendChild(kanan);

    li.appendChild(atas);
    li.appendChild(bawah);

    return {
      li: li,
      no: no,
      nama: nama,
      sub: sub,
      lencana: lencana,
      dijawab: dijawab,
      pelanggaran: pelanggaran,
      waktu: waktu,
      statusKunci: "",
      tindakan: false,
      sisaDasar: 0
    };
  }

  function teksWaktuKartu(b, st, sisaDetik) {
    if (st.kunci === "mengerjakan" || st.kunci === "terkunci") {
      return formatMMSS(sisaDetik);
    }
    if (st.kunci === "offline") {
      if (b.detik_tak_aktif === -1) {
        return "belum pernah aktif";
      }
      return "terakhir " + formatJamMenitWIB(kiniMs - b.detik_tak_aktif * 1000);
    }
    return "";
  }

  function perbaruiTimerLokal() {
    if (!dataTerakhir) {
      return;
    }
    var lewatDetik = Math.max(0, Math.floor((performance.now() - acuanPerfMs) / 1000));

    if (selesaiMs > 0) {
      var sisaUjian = Math.floor((selesaiMs - (kiniMs + lewatDetik * 1000)) / 1000);
      if (sisaUjian <= 0) {
        setTeks(elLabelTutup, "Ujian sudah ditutup");
        setTeks(elHitungTutup, "00:00:00");
      } else {
        setTeks(elLabelTutup, "Ujian ditutup dalam");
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
      if (entri.statusKunci === "mengerjakan" || entri.statusKunci === "terkunci") {
        var sisa = Math.max(0, entri.sisaDasar - lewatDetik);
        setTeks(entri.waktu, formatMMSS(sisa));
      }
    }
  }

  function terapkanFilter() {
    for (var i = 0; i < filterBtns.length; i++) {
      var btn = filterBtns[i];
      btn.setAttribute("aria-pressed", btn.dataset.filter === filterAktif ? "true" : "false");
    }
    kartuMap.forEach(function (entri) {
      var tampil = cocokFilter({ kunci: entri.statusKunci, tindakan: entri.tindakan }, filterAktif);
      entri.li.hidden = !tampil;
    });
  }

  function renderSnapshot(mon) {
    dataTerakhir = mon;
    acuanPerfMs = performance.now();
    kiniMs = Date.parse(mon.kini) || Date.now();
    selesaiMs = mon.selesai ? Date.parse(mon.selesai) : 0;

    setTeks(elPerbarui, formatJamMenitDetikWIB(kiniMs));

    var baris = Array.isArray(mon.baris) ? mon.baris : [];
    var jumlahSoal = mon.jumlah_soal || 0;
    var batasPel = mon.batas_pelanggaran || 0;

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

      setKelas(entri.li, cls.bingkai ? "kartu kartu-monitor " + cls.bingkai : "kartu kartu-monitor");
      setTeks(entri.no, String(k + 1));
      setTeks(entri.nama, s.nama || "");
      setTeks(entri.sub, "NIS " + (s.nis || "") + " · " + formatPerangkat(s.perangkat) + (s.kelas ? " · " + s.kelas : ""));
      setKelas(entri.lencana, cls.lencana);
      setTeks(entri.lencana, cls.label);

      if (cls.kunci === "belum") {
        setTeks(entri.dijawab, "");
        setTeks(entri.pelanggaran, "");
      } else {
        setTeks(entri.dijawab, (s.dijawab || 0) + "/" + jumlahSoal + " dijawab");
        setTeks(entri.pelanggaran, s.pelanggaran > 0 ? "Pelanggaran " + s.pelanggaran + "/" + batasPel : "");
      }
      setTeks(entri.waktu, teksWaktuKartu(s, cls, s.sisa_detik || 0));
      entri.li.hidden = !cocokFilter(cls, filterAktif);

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

    perbaruiTimerLokal();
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
        jadwalkanPoll(jedaMs);
      });
    }).catch(function () {
      sedangFetch = false;
      if (dihentikan) {
        return;
      }
      var cap = kiniMs ? formatJamMenitDetikWIB(kiniMs) : "--.--.--";
      tampilGalat("Koneksi terputus. Data terakhir pukul " + cap + ".");
      backoffDetik = backoffDetik === 0 ? 2 : Math.min(30, backoffDetik * 2);
      var tundaMs = (backoffDetik + Math.random()) * 1000;
      jadwalkanPoll(tundaMs);
    });
  }

  for (var i = 0; i < filterBtns.length; i++) {
    filterBtns[i].addEventListener("click", function (e) {
      filterAktif = e.currentTarget.dataset.filter || "semua";
      terapkanFilter();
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

  timerDetik = setInterval(perbaruiTimerLokal, 1000);
  jadwalkanPoll(jedaMs);
})();
