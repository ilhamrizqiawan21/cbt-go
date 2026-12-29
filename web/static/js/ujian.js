(function () {
  "use strict";

  var akar = document.getElementById("akar-ujian");
  // UJ-03: pratinjau guru/admin tanpa sesi (stub di pratinjau.js).
  var pratinjau = !!akar && akar.dataset.pratinjau === "1";
  // EB-02 (G-123): dibuka dari APK sekolah; kunci layar native menggantikan gerbang layar penuh.
  var aplikasi = !pratinjau && !!akar && akar.dataset.aplikasi === "1" && !!window.CBTGoUjian;
  if (!akar || (pratinjau ? !window.CBT_PRATINJAU : typeof window.CBT_ANTREAN !== "function" || typeof window.CBT_PELANGGARAN !== "function")) {
    return;
  }

  var sesiId = akar.dataset.sesiId;
  var ujianId = akar.dataset.ujianId;
  var urlSoal = akar.dataset.urlSoal || "/api/sesi/" + sesiId + "/soal";
  var jedaSinkronMs = (Number(akar.dataset.jedaSinkron) || 5) * 1000;
  var jedaDetakMs = (Number(akar.dataset.jedaDetak) || 15) * 1000;

  var elStatus = document.getElementById("status-simpan");
  var elPosisi = document.getElementById("posisi-soal");
  var elTimer = document.getElementById("timer-ujian");
  var elUmumWaktu = document.getElementById("pengumuman-waktu");
  var elProgres = document.getElementById("bilah-progres");
  var elPitaOffline = document.getElementById("pita-offline");
  var elSkeleton = document.getElementById("kerangka-muat");
  var elKartuSoal = document.getElementById("kartu-soal");
  var elPanelNav = document.getElementById("panel-navigasi");
  var elBarBawah = document.getElementById("bar-bawah-hp");
  var elUkuranKurang = document.getElementById("tombol-ukuran-kurang");
  var elUkuranTambah = document.getElementById("tombol-ukuran-tambah");
  var elTombolRagu = document.getElementById("tombol-ragu");
  var elPertanyaan = document.getElementById("wadah-pertanyaan");
  var elGambar = document.getElementById("wadah-gambar");
  var elJawaban = document.getElementById("wadah-jawaban");
  var elGridNomor = document.getElementById("grid-nomor");
  var elRingkasan = document.getElementById("ringkasan-soal");
  var elTombolSebelum = document.getElementById("tombol-sebelum");
  var elTombolBerikut = document.getElementById("tombol-berikut");
  var elTombolSebelumLap = document.getElementById("tombol-sebelum-laptop");
  var elTombolBerikutLap = document.getElementById("tombol-berikut-laptop");
  var elTombolSelesai = document.getElementById("tombol-selesai");

  var dlgPeta = document.getElementById("dlg-peta-soal");
  var elKolomUjian = document.getElementById("kolom-ujian");
  var elBukaPeta = document.getElementById("buka-peta-soal");
  var elTutupPeta = document.getElementById("tutup-peta-soal");
  var dlgSelesai = document.getElementById("dlg-selesai");
  var elTeksBelum = document.getElementById("teks-belum-dijawab");
  var elGalatSelesai = document.getElementById("galat-selesai");
  var elBatalSelesai = document.getElementById("batal-selesai");
  var elKonfirmasiSelesai = document.getElementById("konfirmasi-selesai");

  var layarTerkunci = document.getElementById("layar-terkunci");
  var layarDiambilAlih = document.getElementById("layar-diambil-alih");
  var layarWaktuHabis = document.getElementById("layar-waktu-habis");

  // Huruf menurut posisi di layar; ID asli pilihan tetap yang disimpan dan dinilai.
  var HURUF_PILIHAN = "ABCDEFGHIJ";
  // Nama berkas gambar soal/opsi dari server: 32 hex + ekstensi (internal/gambar).
  var POLA_GAMBAR = /^[0-9a-f]{32}\.(jpg|png)$/;

  // Gambar opsi PG; berkasnya boleh dibuka siswa selama sesi (siswaBerhakGambar memeriksa soal.opsi).
  function buatGambarOpsi(o) {
    var img = document.createElement("img");
    img.className = "gambar-opsi";
    img.alt = "Gambar " + (o.teks || "pilihan");
    img.src = "/media/soal/" + o.gambar;
    img.addEventListener("error", function () {
      var pesan = document.createElement("span");
      pesan.className = "meta";
      pesan.textContent = "Gambar pilihan belum termuat.";
      img.replaceWith(pesan);
    });
    return img;
  }
  var soalList = [];
  var jawabanLokal = {};
  var indexAktif = 0;

  var terkunci = false;
  var diambilAlih = false;
  var selesai = false;
  var waktuHabis = false;
  var menungguSelesai = false;
  var tolakWaktu = false;
  var timerMuat = null;
  var muatDetik = 0;
  var sedangKirim = false;
  var kirimLagi = false;
  var offline = false;
  var backoffDetik = 0;
  var backoffSelesaiDetik = 0;

  var sisaDetikDasar = 0;
  var waktuDasarMs = 0;
  var umum5Menit = false;
  var umum1Menit = false;

  var timerDebounce = null;
  var timerBackoff = null;
  var timerRetrySelesai = null;
  var intervalSinkron = null;
  var intervalDetak = null;
  var intervalTimer = null;
  var kunciUkuranTeks = "cbt:ukuran-teks-soal";
  var tingkatUkuranTeks = 0;

  function bacaTingkatUkuranTeks() {
    try {
      var raw = window.localStorage.getItem(kunciUkuranTeks);
      var nilai = Number.parseInt(raw, 10);
      if (nilai >= 0 && nilai <= 2) {
        return nilai;
      }
    } catch (_err) {
      return 0;
    }
    return 0;
  }

  function simpanTingkatUkuranTeks() {
    try {
      window.localStorage.setItem(kunciUkuranTeks, String(tingkatUkuranTeks));
    } catch (_err) {
      // Penyimpanan browser yang penuh/diblokir tidak boleh mengganggu ujian.
    }
  }

  function terapkanUkuranTeks() {
    akar.dataset.ukuranTeks = String(tingkatUkuranTeks);
    if (elUkuranKurang) {
      elUkuranKurang.disabled = tingkatUkuranTeks === 0;
    }
    if (elUkuranTambah) {
      elUkuranTambah.disabled = tingkatUkuranTeks === 2;
    }
  }

  function ubahUkuranTeks(delta) {
    var berikut = tingkatUkuranTeks + delta;
    if (berikut < 0 || berikut > 2 || berikut === tingkatUkuranTeks) {
      return;
    }
    tingkatUkuranTeks = berikut;
    simpanTingkatUkuranTeks();
    terapkanUkuranTeks();
  }

  tingkatUkuranTeks = bacaTingkatUkuranTeks();
  terapkanUkuranTeks();
  if (elUkuranKurang) {
    elUkuranKurang.addEventListener("click", function () {
      ubahUkuranTeks(-1);
    });
  }
  if (elUkuranTambah) {
    elUkuranTambah.addEventListener("click", function () {
      ubahUkuranTeks(1);
    });
  }

  var antrean = pratinjau ? window.CBT_PRATINJAU.antrean() : window.CBT_ANTREAN(sesiId, function () {
    tampilToast("Penyimpanan perangkat penuh. Jangan muat ulang halaman sampai jawaban terkirim.");
  });

  function tampilToast(pesan, peringatan) {
    var wadah = document.getElementById("wadah-toast");
    if (!wadah) {
      return;
    }
    var div = document.createElement("div");
    div.className = peringatan ? "toast toast-peringatan" : "toast";
    div.setAttribute("role", peringatan ? "alert" : "status");
    var tplIkon = peringatan ? document.getElementById("ikon-peringatan") : null;
    if (tplIkon && tplIkon.content) {
      div.appendChild(tplIkon.content.cloneNode(true));
      var teks = document.createElement("span");
      teks.textContent = pesan;
      div.appendChild(teks);
    } else {
      div.textContent = pesan;
    }
    wadah.appendChild(div);
    setTimeout(function () {
      window.CBT_TUTUP_TOAST(div);
    }, peringatan ? 8000 : 5000);
  }

  function ujianAktif() {
    return soalList.length > 0 && !terkunci && !diambilAlih && !selesai && !waktuHabis;
  }

  var pelapor = pratinjau ? window.CBT_PRATINJAU.pelapor : window.CBT_PELANGGARAN(sesiId, {
    kirim: function (jenis) {
      return kirimJSON("/api/sesi/" + sesiId + "/pelanggaran", "POST", { jenis: jenis });
    },
    bolehLapor: ujianAktif,
    onHasil: function (hasil) {
      if (!hasil) {
        return;
      }
      setOffline(false);
      prosesStatusSesi(hasil);
      if (hasil.status === "sedang_ujian" && !hasil.diabaikan) {
        var batas = hasil.batas_pelanggaran;
        tampilToast("Pelanggaran ke-" + hasil.pelanggaran + " dari " + batas +
          " tercatat. Pada pelanggaran ke-" + batas + " ujian dikunci.", true);
      }
    },
    onGalat: function (status, body) {
      if (prosesGalatHTTP(status, body, false)) {
        return;
      }
      var kode = body && body.error ? body.error.kode : "";
      if (status === 403 && kode === "sesi_tidak_aktif") {
        pelapor.kosongkan();
        muatSoal();
      }
    },
    onGagalJaringan: function () {
      setOffline(true);
    }
  });

  var layarPenuh = document.getElementById("layar-penuh");
  var TEKS_LAYAR_PENUH = {
    minta: "Ujian dikerjakan dalam layar penuh. Keluar dari layar penuh atau pindah jendela dihitung pelanggaran.",
    tercatat: "Keluar dari layar penuh tercatat sebagai pelanggaran. Kembali ke layar penuh untuk melanjutkan."
  };

  function setTeks(id, teks) {
    document.getElementById(id).textContent = teks;
  }

  // AC-06 (G-088): gerbang layar penuh menyembunyikan soal; layar blokir lain menang.
  function tampilLayarPenuh(keadaan, sisa) {
    if (!layarPenuh || terkunci || diambilAlih || waktuHabis || selesai) {
      return;
    }
    var buka = keadaan !== "ok";
    var baru = buka && layarPenuh.hidden;
    akar.hidden = buka;
    layarPenuh.hidden = !buka;
    if (!buka) {
      return;
    }
    tutupPeta();
    if (dlgSelesai && dlgSelesai.open) {
      dlgSelesai.close();
    }
    setTeks("judul-layar-penuh", keadaan === "minta" ? "Masuk layar penuh" : "Kembali ke layar penuh");
    setTeks("teks-layar-penuh", keadaan === "keluar" ?
      "Kembali dalam " + sisa + " detik agar tidak dihitung pelanggaran." : TEKS_LAYAR_PENUH[keadaan]);
    if (baru) {
      document.getElementById("tombol-layar-penuh").focus();
    }
  }

  var pemicu = pratinjau ? window.CBT_PRATINJAU.pemicu : window.CBT_PEMICU_PELANGGARAN(pelapor.lapor, {
    layarPenuh: aplikasi ? null : tampilLayarPenuh,
    aktif: ujianAktif,
    beriTahu: function (pesan) {
      tampilToast(pesan);
    },
    kembali: function () {
      pelapor.kirimAntrean();
    }
  });

  function perbaruiStatusSimpan() {
    if (pratinjau) {
      elStatus.textContent = "Pratinjau";
      return;
    }
    var jml = antrean.jumlahAntre();
    var teks = "Tersimpan";
    var kelas = "lencana lencana-sukses";
    if (offline) {
      teks = "Tersimpan di perangkat";
      kelas = "lencana lencana-aksen";
    } else if (sedangKirim || jml) {
      teks = "Menyimpan";
      kelas = "lencana lencana-netral";
    }
    if (elStatus.textContent !== teks) elStatus.textContent = teks;
    elStatus.className = kelas;
  }

  function setOffline(statusOffline) {
    var tadinyaOffline = offline;
    offline = statusOffline;
    if (elPitaOffline) {
      elPitaOffline.hidden = !statusOffline;
    }
    if (!statusOffline) {
      backoffDetik = 0;
      if (timerBackoff) {
        clearTimeout(timerBackoff);
        timerBackoff = null;
      }
      if (elGalatSelesai) {
        elGalatSelesai.hidden = true;
      }
      if (tadinyaOffline) {
        pelapor.kirimAntrean();
      }
    }
    perbaruiStatusSimpan();
  }

  function jadwalkanBackoff(aksi) {
    if (diambilAlih || selesai) {
      return;
    }
    if (timerBackoff) {
      return;
    }
    backoffDetik = backoffDetik === 0 ? 2 : Math.min(30, backoffDetik * 2);
    var jedaMs = (backoffDetik + Math.random()) * 1000;
    timerBackoff = setTimeout(function () {
      timerBackoff = null;
      aksi();
    }, jedaMs);
  }

  function jadwalkanRetrySelesai() {
    if (diambilAlih || selesai || timerRetrySelesai) {
      return;
    }
    backoffSelesaiDetik = backoffSelesaiDetik === 0 ? 2 : Math.min(30, backoffSelesaiDetik * 2);
    var jedaMs = (backoffSelesaiDetik + Math.random()) * 1000;
    timerRetrySelesai = setTimeout(function () {
      timerRetrySelesai = null;
      selesaikanDenganAntre();
    }, jedaMs);
  }

  function setelTimer(sisaDetik) {
    sisaDetikDasar = Math.max(0, Number(sisaDetik) || 0);
    waktuDasarMs = performance.now();
    renderTimer();
  }

  function sisaSekarang() {
    if (!waktuDasarMs) {
      return sisaDetikDasar;
    }
    var lewat = Math.floor((performance.now() - waktuDasarMs) / 1000);
    return Math.max(0, sisaDetikDasar - Math.max(0, lewat));
  }

  function formatWaktu(detik) {
    var d = Math.max(0, Math.floor(detik));
    var jam = Math.floor(d / 3600);
    var menit = Math.floor((d % 3600) / 60);
    var sisa = d % 60;
    var mm = (menit < 10 ? "0" : "") + menit;
    var ss = (sisa < 10 ? "0" : "") + sisa;
    if (jam > 0) {
      return jam + ":" + mm + ":" + ss;
    }
    return mm + ":" + ss;
  }

  function renderTimer() {
    if (!elTimer) {
      return;
    }
    var sisa = sisaSekarang();
    elTimer.textContent = formatWaktu(sisa);
    elTimer.style.setProperty("--sisa", sisa / (akar.dataset.durasi * 60));
    if (sisa <= 300) {
      elTimer.setAttribute("data-kritis", "");
    } else {
      elTimer.removeAttribute("data-kritis");
    }

    if (elUmumWaktu) {
      if (sisa <= 300 && sisa > 60 && !umum5Menit) {
        umum5Menit = true;
        elUmumWaktu.textContent = "Sisa waktu 5 menit.";
      } else if (sisa <= 60 && sisa > 0 && !umum1Menit) {
        umum1Menit = true;
        elUmumWaktu.textContent = "Sisa waktu 1 menit.";
      }
    }

    if (soalList.length > 0 && sisa === 0 && !waktuHabis && !selesai && !diambilAlih && !terkunci) {
      tanganiWaktuHabis();
    }
  }

  function hentikanSemuaPolling() {
    if (timerDebounce) {
      clearTimeout(timerDebounce);
      timerDebounce = null;
    }
    if (timerBackoff) {
      clearTimeout(timerBackoff);
      timerBackoff = null;
    }
    if (timerRetrySelesai) {
      clearTimeout(timerRetrySelesai);
      timerRetrySelesai = null;
    }
    clearTimeout(timerMuat);
    timerMuat = null;
    if (intervalSinkron) {
      clearInterval(intervalSinkron);
      intervalSinkron = null;
    }
    if (intervalDetak) {
      clearInterval(intervalDetak);
      intervalDetak = null;
    }
    if (intervalTimer) {
      clearInterval(intervalTimer);
      intervalTimer = null;
    }
  }

  function tutupSemuaLayar() {
    if (layarPenuh) {
      layarPenuh.hidden = true;
      akar.hidden = false;
    }
    layarTerkunci.hidden = true;
    layarDiambilAlih.hidden = true;
    layarWaktuHabis.hidden = true;
    akar.removeAttribute("inert");
  }

  function bukaLayar(layarEl, judulId) {
    tutupSemuaLayar();
    tutupPeta();
    if (dlgSelesai && dlgSelesai.open) {
      dlgSelesai.close();
    }
    akar.setAttribute("inert", "");
    layarEl.hidden = false;
    var judul = document.getElementById(judulId);
    if (judul) {
      judul.focus();
    }
  }

  function tampilTerkunci() {
    if (terkunci) {
      return;
    }
    terkunci = true;
    pelapor.kosongkan();
    pemicu.reset();
    bukaLayar(layarTerkunci, "judul-terkunci");
  }

  function tampilDiambilAlih() {
    if (diambilAlih) {
      return;
    }
    diambilAlih = true;
    if (aplikasi) {
      window.CBTGoUjian.selesaiKunci();
    }
    pelapor.kosongkan();
    hentikanSemuaPolling();
    bukaLayar(layarDiambilAlih, "judul-diambil-alih");
  }

  function pindahKeTerkirim() {
    selesai = true;
    hentikanSemuaPolling();
    antrean.hapusSesi();
    hapusCacheSoal();
    pelapor.kosongkan();
    window.location.replace("/siswa/ujian/" + ujianId);
  }

  // Menjodohkan: centang pada baris terisi; pilihan kanan yang dipakai baris lain ditandai.
  function tandaiJodoh(w) {
    var ss = w.querySelectorAll("select"), pakai = {}, i, o;
    for (i = 0; i < ss.length; i++) pakai[ss[i].value] = (pakai[ss[i].value] || 0) + 1;
    for (i = 0; i < ss.length; i++) {
      ss[i].parentNode.toggleAttribute("data-terisi", !!ss[i].value);
      for (o = 1; o < ss[i].options.length; o++) {
        var op = ss[i].options[o], t = op.getAttribute("data-teks");
        op.textContent = pakai[op.value] - (ss[i].value === op.value) > 0 ? "\u2713 " + t + " (sudah dipakai)" : t;
      }
    }
  }

  function apakahTerjawab(soal) {
    if (soal.tipe === "essay_kertas") {
      return true;
    }
    var isi = jawabanLokal[soal.id];
    if (isi === null || isi === undefined || isi === "") {
      return false;
    }
    if (soal.tipe === "menjodohkan") {
      return typeof isi === "object" && Object.keys(isi).length >= ((soal.opsi || {}).kiri || [1]).length;
    }
    return true;
  }

  function urutanDariId(soalId) {
    for (var i = 0; i < soalList.length; i++) {
      if (Number(soalList[i].id) === Number(soalId)) {
        return soalList[i].urutan;
      }
    }
    return soalId;
  }

  function perbaruiNavigasi() {
    var tombol = elGridNomor.children;
    var segmen = elProgres.children;
    var jumlah = { dijawab: 0, ragu: 0, belum: 0, kertas: 0 };
    var labelStatus = {
      dijawab: "terjawab",
      ragu: "ragu-ragu",
      belum: "belum dijawab",
      kertas: "di kertas"
    };

    soalList.forEach(function (soal, i) {
      var status = "belum";
      if (antrean.apakahRagu(soal.id)) {
        status = "ragu";
      } else if (soal.tipe === "essay_kertas") {
        status = "kertas";
      } else if (apakahTerjawab(soal)) {
        status = "dijawab";
      }
      jumlah[status]++;
      tombol[i].dataset.st = status;
      tombol[i].setAttribute("aria-label", "Soal " + soal.urutan + ", " + labelStatus[status]);
      segmen[i].dataset.st = status;
      if (i === indexAktif) {
        tombol[i].setAttribute("aria-current", "step");
        segmen[i].dataset.aktif = "";
      } else {
        tombol[i].removeAttribute("aria-current");
        delete segmen[i].dataset.aktif;
      }
    });

    Array.prototype.forEach.call(elRingkasan.children, function (item) {
      var status = item.dataset.status;
      item.textContent = jumlah[status] + " " + (status === "belum" ? "belum" : labelStatus[status]);
      if (status === "kertas") item.hidden = jumlah.kertas === 0;
    });
  }

  var POLA_ARAB = /([\u0600-\u06FF\u0750-\u077F\u08A0-\u08FF\uFB50-\uFDFF\uFE70-\uFEFF]+(?:[\s\u060C\u061B\u061F\u0640\u0660-\u0669\u06F0-\u06F9]+[\u0600-\u06FF\u0750-\u077F\u08A0-\u08FF\uFB50-\uFDFF\uFE70-\uFEFF]+)*)/g;

  // perBaris: baris yang hanya berisi teks Arab menjadi blok rata kanan sendiri (soal dan pilihan).
  function isiTeksArab(el, teks, rtl, perBaris) {
    teks = teks || "";
    while (el.firstChild) {
      el.removeChild(el.firstChild);
    }
    POLA_ARAB.lastIndex = 0;
    var adaArab = POLA_ARAB.test(teks);
    // Hanya teks berhuruf Arab yang diperbesar (Amiri); teks Latin tetap normal.
    if (rtl && adaArab && !/[A-Za-z]/.test(teks)) {
      el.setAttribute("dir", "rtl");
      el.setAttribute("lang", "ar");
      el.classList.add("arab");
      el.textContent = teks;
      return;
    }
    el.setAttribute("dir", rtl && adaArab ? "rtl" : "ltr");
    el.removeAttribute("lang");
    el.classList.remove("arab");
    if (!adaArab) {
      el.textContent = teks;
      return;
    }
    if (!perBaris) {
      isiCampuran(el, teks);
      return;
    }
    var sebelumBlok = true;
    teks.split("\n").forEach(function (baris) {
      POLA_ARAB.lastIndex = 0;
      if (POLA_ARAB.test(baris) && !/[A-Za-z]/.test(baris)) {
        el.appendChild(buatSpanArab(baris.trim(), "arab arab-baris" + (el.hasChildNodes() ? " arab-jarak" : "")));
        sebelumBlok = true;
        return;
      }
      if (!sebelumBlok) el.appendChild(document.createTextNode("\n"));
      isiCampuran(el, baris);
      sebelumBlok = false;
    });
  }

  function buatSpanArab(teks, kelas) {
    var sp = document.createElement("span");
    sp.className = kelas;
    sp.setAttribute("dir", "rtl");
    sp.setAttribute("lang", "ar");
    sp.textContent = teks;
    return sp;
  }

  function isiCampuran(el, teks) {
    var bagian = teks.split(POLA_ARAB);
    for (var i = 0; i < bagian.length; i++) {
      if (!bagian[i]) {
        continue;
      }
      if (i % 2 === 1) {
        el.appendChild(buatSpanArab(bagian[i], "arab"));
      } else {
        el.appendChild(document.createTextNode(bagian[i]));
      }
    }
  }

  function renderSoal() {
    if (soalList.length === 0) {
      return;
    }
    var soal = soalList[indexAktif];
    var total = soalList.length;

    if (elPosisi) {
      elPosisi.textContent = "Soal " + (indexAktif + 1) + " dari " + total;
    }

    var sedangRagu = antrean.apakahRagu(soal.id);
    if (elTombolRagu) {
      elTombolRagu.setAttribute("aria-pressed", sedangRagu ? "true" : "false");
    }

    var adalahRTL = soal.arah_teks === "rtl";
    if (elPertanyaan) {
      isiTeksArab(elPertanyaan, soal.pertanyaan, adalahRTL, true);
    }

    if (elGambar) {
      while (elGambar.firstChild) {
        elGambar.removeChild(elGambar.firstChild);
      }
      if (POLA_GAMBAR.test(soal.gambar || "")) {
        var img = document.createElement("img");
        img.className = "gambar-soal";
        img.alt = "";
        img.src = "/media/soal/" + soal.gambar;
        img.addEventListener("error", function () {
          var pesan = document.createElement("p");
          pesan.className = "meta";
          pesan.textContent = "Gambar soal belum termuat.";
          img.replaceWith(pesan);
        });
        elGambar.appendChild(img);
        elGambar.hidden = false;
      } else {
        elGambar.hidden = true;
      }
    }

    while (elJawaban.firstChild) {
      elJawaban.removeChild(elJawaban.firstChild);
    }

    var nilai = jawabanLokal[soal.id];

    // Benar/salah memakai tampilan PG dengan dua opsi tetap tanpa huruf (GV-07 a).
    var bs = soal.tipe === "benar_salah";
    if (soal.tipe === "pg" || bs) {
      var fs = document.createElement("fieldset");
      var leg = document.createElement("legend");
      leg.className = "sr-only";
      leg.textContent = "Pilihan jawaban soal " + soal.urutan;
      fs.appendChild(leg);

      var ul = document.createElement("ul");
      ul.className = "opsi";
      var opsi = bs ? [{ id: "benar", teks: "Benar" }, { id: "salah", teks: "Salah" }] : Array.isArray(soal.opsi) ? soal.opsi : [];
      for (var i = 0; i < opsi.length; i++) {
        var o = opsi[i];
        var li = document.createElement("li");
        var inputId = "opsi-" + soal.id + "-" + o.id;

        var radio = document.createElement("input");
        radio.type = "radio";
        radio.name = "soal-" + soal.id;
        radio.id = inputId;
        radio.value = o.id;
        radio.checked = nilai === o.id;
        radio.addEventListener("change", (function (sId, val) {
          return function () {
            pilihJawaban(sId, val);
          };
        })(soal.id, o.id));

        var lbl = document.createElement("label");
        lbl.setAttribute("for", inputId);

        var spanKode = document.createElement("span");
        spanKode.className = soal.tanpa_huruf || bs ? "penanda tanpa-huruf" : "penanda";
        spanKode.textContent = soal.tanpa_huruf || bs ? "" : HURUF_PILIHAN.charAt(i);

        var spanTeks = document.createElement("span");
        isiTeksArab(spanTeks, o.teks, adalahRTL, true);
        if (!bs && POLA_GAMBAR.test(o.gambar || "")) {
          spanTeks.appendChild(buatGambarOpsi(o));
        }

        lbl.appendChild(spanKode);
        lbl.appendChild(spanTeks);
        li.appendChild(radio);
        li.appendChild(lbl);
        ul.appendChild(li);
      }
      fs.appendChild(ul);
      elJawaban.appendChild(fs);
    } else if (soal.tipe === "menjodohkan") {
      var wadahJodoh = document.createElement("div");
      wadahJodoh.className = "jodoh-daftar";
      var kiri = soal.opsi && Array.isArray(soal.opsi.kiri) ? soal.opsi.kiri : [];
      var kanan = soal.opsi && Array.isArray(soal.opsi.kanan) ? soal.opsi.kanan : [];
      var peta = nilai && typeof nilai === "object" ? nilai : {};

      for (var k = 0; k < kiri.length; k++) {
        var itemKiri = kiri[k];
        var baris = document.createElement("div");
        baris.className = "jodoh-baris";

        var selId = "jodoh-" + soal.id + "-" + itemKiri.id;
        var lblKiri = document.createElement("label");
        lblKiri.className = "jodoh-kiri";
        lblKiri.setAttribute("for", selId);
        isiTeksArab(lblKiri, itemKiri.teks, adalahRTL);

        var sel = document.createElement("select");
        sel.className = "input input-sentuh";
        sel.id = selId;
        var kananArab = false;

        var optKosong = document.createElement("option");
        optKosong.value = "";
        optKosong.textContent = "Pilih pasangan";
        sel.appendChild(optKosong);

        for (var n = 0; n < kanan.length; n++) {
          var itemKanan = kanan[n];
          var teksKanan = itemKanan.teks || "";
          POLA_ARAB.lastIndex = 0;
          if (!kananArab && POLA_ARAB.test(teksKanan)) {
            kananArab = true;
          }
          var opt = document.createElement("option");
          opt.value = itemKanan.id;
          opt.textContent = teksKanan;
          opt.setAttribute("data-teks", teksKanan);
          sel.appendChild(opt);
        }
        if (kananArab) {
          sel.classList.add("arab");
          sel.setAttribute("dir", "rtl");
        }

        sel.value = peta[itemKiri.id] || "";
        sel.addEventListener("change", (function (sObj, wDiv) {
          return function () {
            var selects = wDiv.querySelectorAll("select");
            var obj = {};
            var ada = false;
            var daftarKiri = sObj.opsi && Array.isArray(sObj.opsi.kiri) ? sObj.opsi.kiri : [];
            for (var idx = 0; idx < daftarKiri.length; idx++) {
              var v = selects[idx] ? selects[idx].value : "";
              if (v) {
                obj[daftarKiri[idx].id] = v;
                ada = true;
              }
            }
            tandaiJodoh(wDiv);
            pilihJawaban(sObj.id, ada ? obj : null);
          };
        })(soal, wadahJodoh));

        baris.appendChild(lblKiri);
        baris.appendChild(sel);
        wadahJodoh.appendChild(baris);
      }
      tandaiJodoh(wadahJodoh);
      elJawaban.appendChild(wadahJodoh);
    } else if (soal.tipe === "essay_kertas") {
      var pEssay = document.createElement("p");
      pEssay.className = "meta teks-essay-kertas";
      pEssay.textContent = "Jawab soal ini di lembar jawaban kertas.";
      elJawaban.appendChild(pEssay);
    } else if (soal.tipe === "essay_ketik") {
      // Essay diketik (GV-07 a): disimpan paling lambat 2 dtk sesudah ketikan pertama walau siswa
      // terus mengetik, dan segera saat kotak ditinggalkan, lewat antrean yang sama dengan tipe
      // lain. Batas = MaksJawabanEssay. Koreksi ejaan peramban dimatikan seperti lembar ujian.
      var ta = document.createElement("textarea"), sIdE = soal.id, tunda = null;
      ta.className = "textarea teks-essay-ketik";
      ta.maxLength = 5000;
      ta.rows = 8;
      ta.spellcheck = false;
      ta.setAttribute("autocomplete", "off");
      ta.setAttribute("autocorrect", "off");
      ta.value = typeof nilai === "string" ? nilai : "";
      ta.setAttribute("aria-label", "Jawaban soal " + soal.urutan);
      if (adalahRTL) {
        ta.dir = "rtl";
        ta.classList.add("arab");
      }
      var simpanEssay = function () {
        clearTimeout(tunda);
        tunda = null;
        if (selesai || diambilAlih) return;
        pilihJawaban(sIdE, ta.value.trim() ? ta.value : null);
      };
      ta.addEventListener("input", function () {
        if (!tunda) tunda = setTimeout(simpanEssay, 2000);
      });
      ta.addEventListener("change", simpanEssay);
      elJawaban.appendChild(ta);
    }

    var awal = indexAktif === 0;
    var akhir = indexAktif === total - 1;
    if (elTombolSebelum) elTombolSebelum.disabled = awal;
    if (elTombolSebelumLap) elTombolSebelumLap.disabled = awal;
    var teksLanjut = !akhir ? "Berikutnya" : pratinjau ? "Keluar" : "Kumpulkan";
    if (elTombolBerikut) elTombolBerikut.textContent = teksLanjut;
    if (elTombolBerikutLap) elTombolBerikutLap.textContent = teksLanjut;

    perbaruiNavigasi();
  }

  function bangunGridNomor() {
    elGridNomor.replaceChildren();
    elProgres.replaceChildren();
    soalList.forEach(function (soal, i) {
      var btn = document.createElement("button");
      btn.type = "button";
      btn.textContent = String(soal.urutan);
      btn.addEventListener("click", function () {
        indexAktif = i;
        renderSoal();
        tutupPeta();
      });
      elGridNomor.appendChild(btn);
      elProgres.appendChild(document.createElement("span"));
    });
  }

  function bukaPeta() {
    if (dlgPeta.open || elPanelNav.hidden || akar.hidden || akar.inert) return;
    dlgPeta.appendChild(elPanelNav);
    dlgPeta.showModal();
    elTutupPeta.focus();
  }

  function tutupPeta() {
    if (dlgPeta.open) {
      dlgPeta.close();
      elKolomUjian.appendChild(elPanelNav);
    }
  }

  dlgPeta.addEventListener("close", function () {
    if (!dlgPeta.open && elPanelNav.parentNode === dlgPeta) {
      elKolomUjian.appendChild(elPanelNav);
    }
  });
  dlgPeta.addEventListener("click", function (event) {
    if (event.target === dlgPeta) tutupPeta();
  });
  elBukaPeta.addEventListener("click", bukaPeta);
  elProgres.addEventListener("click", bukaPeta);
  elTutupPeta.addEventListener("click", tutupPeta);

  function pilihJawaban(soalId, isi) {
    jawabanLokal[soalId] = isi;
    antrean.ubahJawaban(soalId, isi);
    for (var i = 0; i < soalList.length; i++) {
      if (soalList[i].id === soalId) {
        soalList[i].jawaban = isi;
      }
    }
    simpanCacheSoal(sisaSekarang());
    perbaruiNavigasi();
    perbaruiStatusSimpan();
    if (timerDebounce) {
      clearTimeout(timerDebounce);
    }
    timerDebounce = setTimeout(function () {
      timerDebounce = null;
      sinkronSekarang();
    }, 1000);
  }

  function prosesStatusSesi(info) {
    if (!info) {
      return;
    }
    if (info.status === "selesai") {
      pindahKeTerkirim();
      return;
    }
    if (info.status === "keluar_paksa") {
      tampilTerkunci();
      return;
    }
    if (info.status === "sedang_ujian") {
      setelTimer(info.sisa_detik);
      if (terkunci) {
        terkunci = false;
        tutupSemuaLayar();
        muatSoal();
      }
    }
  }

  function prosesGalatHTTP(status, body, asalSinkron) {
    var kode = body && body.error ? body.error.kode : "";
    if (status === 401 && kode === "belum_masuk") {
      hentikanSemuaPolling();
      window.location.replace("/siswa/login");
      return true;
    }
    if (status === 409 && kode === "token_lama") {
      tampilDiambilAlih();
      return true;
    }
    if (status === 409 && kode === "sudah_selesai") {
      pindahKeTerkirim();
      return true;
    }
    if (status === 403 && kode === "waktu_habis") {
      tolakWaktu = true;
      tanganiWaktuHabis();
      return true;
    }
    if (status === 403 && kode === "sesi_tidak_aktif" && asalSinkron) {
      muatSoal();
      return true;
    }
    return false;
  }

  function kirimJSON(url, method, payload) {
    var opts = {
      method: method,
      credentials: "same-origin",
      headers: {}
    };
    if (payload !== undefined) {
      opts.headers["Content-Type"] = "application/json";
      opts.body = JSON.stringify(payload);
    }
    return fetch(url, opts).then(function (res) {
      if (res.status === 204) {
        return { ok: true, status: 204, body: null };
      }
      return res.text().then(function (txt) {
        var data = null;
        try {
          data = txt ? JSON.parse(txt) : null;
        } catch (_err) {
          data = null;
        }
        return { ok: res.ok, status: res.status, body: data };
      });
    });
  }

  // UI-09: salinan soal (tanpa kunci) untuk muat ulang saat server tak terjangkau.
  var kunciCacheSoal = "cbt:soal:" + sesiId;
  var umurCacheMaksMs = 12 * 3600 * 1000;

  function simpanCacheSoal(sisaDetik) {
    if (pratinjau) {
      return;
    }
    try {
      window.localStorage.setItem(kunciCacheSoal, JSON.stringify({ soal: soalList, sisa: sisaDetik, t: Date.now() }));
    } catch (_err) {}
  }

  function bacaCacheSoal() {
    try {
      var raw = window.localStorage.getItem(kunciCacheSoal);
      if (!raw) {
        return null;
      }
      var c = JSON.parse(raw);
      if (c && Array.isArray(c.soal) && c.soal.length > 0 && Date.now() - Number(c.t) < umurCacheMaksMs) {
        return c;
      }
    } catch (_err) {}
    return null;
  }

  function hapusCacheSoal() {
    try {
      window.localStorage.removeItem(kunciCacheSoal);
    } catch (_err) {}
  }

  function bersihkanCacheSesiLain() {
    try {
      var buang = [];
      for (var i = 0; i < window.localStorage.length; i++) {
        var k = window.localStorage.key(i);
        if (k && k.indexOf("cbt:soal:") === 0 && k !== kunciCacheSoal) {
          buang.push(k);
        }
      }
      buang.forEach(function (k) { window.localStorage.removeItem(k); });
    } catch (_err) {}
  }

  function terapkanSoal(daftar) {
    soalList = daftar;
    antrean.muatDariServer(soalList);
    for (var i = 0; i < soalList.length; i++) {
      jawabanLokal[soalList[i].id] = antrean.jawabanAktif(soalList[i]);
    }
    if (indexAktif >= soalList.length) {
      indexAktif = 0;
    }
    bangunGridNomor();
    renderSoal();
    elSkeleton.hidden = true;
    elKartuSoal.hidden = false;
    elPanelNav.hidden = false;
    elBarBawah.hidden = false;
    elProgres.hidden = false;
    perbaruiStatusSimpan();
    pelapor.kirimAntrean();
    pemicu.periksa();
  }

  // Waktu sisa perkiraan, minimal 1 detik: waktu habis tetap diputuskan server.
  function terapkanDariCache() {
    if (pratinjau || soalList.length > 0) {
      return false;
    }
    var c = bacaCacheSoal();
    if (!c) {
      return false;
    }
    var lewat = Math.floor((Date.now() - Number(c.t)) / 1000);
    setelTimer(Math.max(1, Number(c.sisa) - Math.max(0, lewat)));
    terapkanSoal(c.soal);
    return true;
  }

  function muatSoal() {
    if (diambilAlih || selesai) {
      return Promise.resolve();
    }
    return kirimJSON(urlSoal, "GET").then(function (res) {
      if (!res.ok) {
        if (prosesGalatHTTP(res.status, res.body, false)) {
          return;
        }
        if (res.status >= 500) {
          setOffline(true);
          terapkanDariCache();
          jadwalkanMuat();
        }
        return;
      }
      setOffline(false);
      muatDetik = 0;
      var data = res.body;
      if (!data) {
        return;
      }
      if (data.status === "selesai") {
        pindahKeTerkirim();
        return;
      }
      setelTimer(data.sisa_detik);
      if (data.status === "keluar_paksa") {
        tampilTerkunci();
        return;
      }
      if (terkunci) {
        terkunci = false;
        tutupSemuaLayar();
      }
      if (Array.isArray(data.soal)) {
        terapkanSoal(data.soal);
        simpanCacheSoal(data.sisa_detik);
      }
    }).catch(function () {
      setOffline(true);
      terapkanDariCache();
      jadwalkanMuat();
    });
  }

  // HO-359 #3: timer muat terpisah dari backoff sinkron agar tidak dibatalkan
  // saat detak/sinkron lain berhasil; diulang sampai soal termuat.
  function jadwalkanMuat() {
    if (timerMuat || diambilAlih || selesai) {
      return;
    }
    muatDetik = Math.min(30, muatDetik * 2 || 2);
    timerMuat = setTimeout(function () {
      timerMuat = null;
      muatSoal();
    }, (muatDetik + Math.random()) * 1000);
  }

  function sinkronSekarang() {
    if (pratinjau || diambilAlih || selesai || terkunci) {
      return Promise.resolve();
    }
    if (sedangKirim) {
      kirimLagi = true;
      return Promise.resolve();
    }
    sedangKirim = true;
    kirimLagi = false;
    perbaruiStatusSimpan();

    var batch = antrean.ambilBatch(100);
    return kirimJSON("/api/sesi/" + sesiId + "/jawaban", "POST", { item: batch }).then(function (res) {
      sedangKirim = false;
      if (!res.ok) {
        if (prosesGalatHTTP(res.status, res.body, true)) {
          perbaruiStatusSimpan();
          return;
        }
        if (res.status >= 500) {
          setOffline(true);
          jadwalkanBackoff(sinkronSekarang);
        }
        perbaruiStatusSimpan();
        return;
      }
      setOffline(false);
      var data = res.body;
      if (data) {
        var tidakSah = antrean.terimaAck(data.ack || []);
        for (var i = 0; i < tidakSah.length; i++) {
          tampilToast("Jawaban soal " + urutanDariId(tidakSah[i]) + " tidak tersimpan. Pilih ulang jawabanmu.");
        }
        prosesStatusSesi(data.sesi);
      }
      perbaruiStatusSimpan();
      if ((antrean.jumlahAntre() > 0 || kirimLagi) && !diambilAlih && !selesai && !terkunci) {
        return sinkronSekarang();
      }
    }).catch(function () {
      sedangKirim = false;
      setOffline(true);
      if (dlgSelesai && dlgSelesai.open && elGalatSelesai) {
        elGalatSelesai.hidden = false;
      }
      jadwalkanBackoff(sinkronSekarang);
    });
  }

  // Pengumuman yang sedang tampil diminta ulang tiap polling (mulai dari sejak) supaya yang
  // ditarik pengawas ikut hilang (G-137). Server memberi paling banyak 20 per panggilan, jadi
  // yang tampil dibatasi 10 agar pengumuman baru selalu muat.
  var MAKS_PENGUMUMAN_TAMPIL = 10;
  var sejak = 0;
  var pengumumanTerakhir = 0;
  var pengumuman = document.createElement("p");
  pengumuman.role = "status";
  pengumuman.className = "pita-offline";
  pengumuman.hidden = true;
  elPitaOffline.after(pengumuman);

  async function muatPengumuman() {
    if (diambilAlih || selesai || offline) return;
    var hasil = await kirimJSON("/api/sesi/" + sesiId + "/pengumuman?sejak=" + sejak, "GET").catch(() => null);
    if (!hasil?.ok || !Array.isArray(hasil.body) || diambilAlih || selesai) return;
    var baru = hasil.body.filter(item => item.id > pengumumanTerakhir);
    var tampil = hasil.body;
    if (baru.length) {
      sejak = pengumumanTerakhir;
      pengumumanTerakhir = baru.at(-1).id;
      tampil = baru;
      if (baru.length > MAKS_PENGUMUMAN_TAMPIL) {
        sejak = baru.at(-MAKS_PENGUMUMAN_TAMPIL - 1).id;
        tampil = baru.slice(-MAKS_PENGUMUMAN_TAMPIL);
      }
    }
    var teks = tampil.map(item => item.pesan).join(" · ");
    if (pengumuman.textContent !== teks) pengumuman.textContent = teks;
    pengumuman.hidden = !teks;
  }

  function kirimDetak() {
    if (diambilAlih || selesai || terkunci || waktuHabis) {
      return;
    }
    kirimJSON("/api/sesi/" + sesiId + "/detak", "POST").then(function (res) {
      if (!res.ok) {
        if (!prosesGalatHTTP(res.status, res.body, false) && res.status >= 500) {
          setOffline(true);
        }
        return;
      }
      setOffline(false);
    }).catch(function () {
      setOffline(true);
    });
  }

  function kirimSelesai() {
    return kirimJSON("/api/sesi/" + sesiId + "/selesai" + (waktuHabis ? "?otomatis=1" : ""), "POST").then(function (res) {
      if (res.ok && res.body && res.body.status === "sedang_ujian") {
        // HO-359 #1: pengawas menambah waktu, server belum mengakhiri sesi.
        waktuHabis = menungguSelesai = tolakWaktu = false;
        tutupSemuaLayar();
        setelTimer(res.body.sisa_detik);
        mulaiPolling();
        return;
      }
      if (res.ok || (res.status === 409 && res.body && res.body.error && res.body.error.kode === "sudah_selesai")) {
        pindahKeTerkirim();
        return;
      }
      if (res.status === 403 && res.body && res.body.error && res.body.error.kode === "sesi_tidak_aktif") {
        muatSoal().then(function () {
          if (!diambilAlih && !selesai) {
            jadwalkanRetrySelesai();
          }
        });
        return;
      }
      if (prosesGalatHTTP(res.status, res.body, false)) {
        return;
      }
      if (res.status >= 500) {
        setOffline(true);
        jadwalkanRetrySelesai();
      }
    }).catch(function () {
      setOffline(true);
      if (dlgSelesai && dlgSelesai.open && elGalatSelesai) {
        elGalatSelesai.hidden = false;
      }
      jadwalkanRetrySelesai();
    });
  }

  function selesaikanDenganAntre() {
    if (diambilAlih || selesai) {
      return;
    }
    menungguSelesai = true;
    if (terkunci) {
      muatSoal().then(function () {
        if (!diambilAlih && !selesai) {
          jadwalkanRetrySelesai();
        }
      });
      return;
    }
    if (antrean.jumlahAntre() > 0 && !tolakWaktu) {
      sinkronSekarang().then(function () {
        if (diambilAlih || selesai) {
          return;
        }
        if ((antrean.jumlahAntre() === 0 || tolakWaktu) && !offline && !terkunci) {
          kirimSelesai();
        } else {
          jadwalkanRetrySelesai();
        }
      });
      return;
    }
    kirimSelesai();
  }

  function tanganiWaktuHabis() {
    if (waktuHabis || selesai || diambilAlih) {
      return;
    }
    waktuHabis = true;
    hentikanSemuaPolling();
    bukaLayar(layarWaktuHabis, "judul-waktu-habis");
    selesaikanDenganAntre();
  }

  if (layarPenuh) {
    document.getElementById("tombol-layar-penuh").addEventListener("click", function () {
      pemicu.masukLayarPenuh().catch(function () {
        setTeks("teks-layar-penuh", "Browser menolak layar penuh. Coba lagi atau panggil pengawas.");
      });
    });
  }

  if (elTombolRagu) {
    elTombolRagu.addEventListener("click", function () {
      if (soalList.length === 0) {
        return;
      }
      var soal = soalList[indexAktif];
      var raguBaru = antrean.toggleRagu(soal.id);
      elTombolRagu.setAttribute("aria-pressed", raguBaru ? "true" : "false");
      perbaruiNavigasi();
    });
  }

  function keSebelum() {
    if (indexAktif > 0) {
      indexAktif--;
      renderSoal();
    }
  }

  function keBerikut() {
    if (indexAktif < soalList.length - 1) {
      indexAktif++;
      renderSoal();
    } else if (soalList.length > 0) {
      elTombolSelesai.click(); // dialog konfirmasi yang sama, berisi jumlah soal belum dijawab
    }
  }

  if (elTombolSebelum) elTombolSebelum.addEventListener("click", keSebelum);
  if (elTombolBerikut) elTombolBerikut.addEventListener("click", keBerikut);
  if (elTombolSebelumLap) elTombolSebelumLap.addEventListener("click", keSebelum);
  if (elTombolBerikutLap) elTombolBerikutLap.addEventListener("click", keBerikut);

  if (elTombolSelesai && dlgSelesai) {
    elTombolSelesai.addEventListener("click", function () {
      if (pratinjau) {
        window.location.href = akar.dataset.urlKeluar || "/";
        return;
      }
      var belum = 0;
      var ragu = 0;
      var adaKertas = soalList.some(function (soal) { return soal.tipe === "essay_kertas"; });
      var sebutan = adaKertas ? " soal di aplikasi" : " soal";
      soalList.forEach(function (soal) {
        if (soal.tipe !== "essay_kertas" && !apakahTerjawab(soal)) belum++;
        if (antrean.apakahRagu(soal.id)) ragu++;
      });
      var peringatan = [];
      if (belum) peringatan.push(belum + sebutan + " belum dijawab");
      if (ragu) peringatan.push(ragu + " soal masih ragu-ragu");
      elTeksBelum.textContent = peringatan.length ? peringatan.join(" dan ") + "." : "Semua" + sebutan + " sudah dijawab.";
      tutupPeta();
      if (elGalatSelesai) {
        elGalatSelesai.hidden = !offline;
      }
      elKonfirmasiSelesai.disabled = false;
      elKonfirmasiSelesai.textContent = "Selesai dan kumpulkan";
      elBatalSelesai.disabled = false;
      dlgSelesai.showModal();
    });
  }

  if (elBatalSelesai && dlgSelesai) {
    elBatalSelesai.addEventListener("click", function () {
      dlgSelesai.close();
    });
  }

  if (elKonfirmasiSelesai) {
    elKonfirmasiSelesai.addEventListener("click", function () {
      elKonfirmasiSelesai.disabled = true;
      elKonfirmasiSelesai.textContent = "Mengirim jawaban";
      elBatalSelesai.disabled = true;
      selesaikanDenganAntre();
    });
  }

  // EB-02 (G-124): tombol kembali di APK membuka dialog PIN keluar. PIN benar mengunci sesi
  // di server; sesi yang sudah tidak aktif/selesai boleh langsung ditinggalkan.
  var dlgKeluar = document.getElementById("dlg-keluar");
  var mengirimKeluar = false;

  function galatKeluar(teks) {
    var el = document.getElementById("galat-keluar");
    el.textContent = teks;
    el.hidden = !teks;
  }

  function tinggalkanUjian() {
    selesai = true;
    hentikanSemuaPolling();
    pelapor.kosongkan();
    window.CBTGoUjian.selesaiKunci();
    window.location.replace("/siswa");
  }

  if (aplikasi && dlgKeluar) {
    var elPinKeluar = document.getElementById("pin-keluar");
    var elKonfirmasiKeluar = document.getElementById("konfirmasi-keluar");
    window.CBTGoUjianMintaKeluar = function () {
      if (dlgKeluar.open || selesai || diambilAlih) {
        return;
      }
      tutupPeta();
      if (dlgSelesai && dlgSelesai.open) {
        dlgSelesai.close();
      }
      elPinKeluar.value = "";
      galatKeluar("");
      dlgKeluar.showModal();
      elPinKeluar.focus();
    };
    document.getElementById("batal-keluar").addEventListener("click", function () {
      dlgKeluar.close();
    });
    document.getElementById("form-keluar").addEventListener("submit", function (e) {
      e.preventDefault();
      if (mengirimKeluar) {
        return;
      }
      var pin = elPinKeluar.value.trim();
      if (!/^[0-9]{6}$/.test(pin)) {
        galatKeluar("PIN keluar terdiri dari 6 angka.");
        elPinKeluar.focus();
        return;
      }
      mengirimKeluar = true;
      elKonfirmasiKeluar.disabled = true;
      galatKeluar("");
      kirimJSON("/api/sesi/" + sesiId + "/keluar-aplikasi", "POST", { pin: pin }).then(function (res) {
        var kode = res.body && res.body.error ? res.body.error.kode : "";
        if (res.ok || (res.status === 403 && kode === "sesi_tidak_aktif") || (res.status === 409 && kode === "sudah_selesai")) {
          tinggalkanUjian();
          return;
        }
        if (res.status === 429) {
          galatKeluar("Terlalu banyak PIN salah. Tunggu 5 menit, lalu minta pengawas mencoba lagi.");
        } else if (res.status === 403) {
          galatKeluar("PIN salah. Minta pengawas mengetik ulang PIN keluar dari halaman monitor.");
        } else {
          galatKeluar("PIN belum bisa diperiksa. Pastikan HP tersambung ke Wi-Fi sekolah, lalu coba lagi.");
        }
        elPinKeluar.value = "";
        elPinKeluar.focus();
      }).catch(function () {
        galatKeluar("PIN belum bisa diperiksa. Pastikan HP tersambung ke Wi-Fi sekolah, lalu coba lagi.");
      }).then(function () {
        mengirimKeluar = false;
        elKonfirmasiKeluar.disabled = false;
      });
    });
  }

  if (aplikasi) {
    window.CBTGoUjianLapor = pemicu.laporAplikasi;
    window.CBTGoUjianJeda = pemicu.jedaAplikasi;
    window.CBTGoUjian.mulaiKunci();
  }

  bersihkanCacheSesiLain();
  if (pratinjau) {
    if (elTimer) {
      elTimer.textContent = "Pratinjau";
    }
    muatSoal();
    return;
  }
  muatSoal();
  mulaiPolling();

  function mulaiPolling() {
    hentikanSemuaPolling();
    intervalTimer = setInterval(renderTimer, 1000);
    intervalSinkron = setInterval(function () {
      if (diambilAlih || selesai || waktuHabis || menungguSelesai) {
        return;
      }
      if (terkunci) {
        muatSoal();
      } else if (!offline) {
        sinkronSekarang();
      }
    }, jedaSinkronMs);
    intervalDetak = setInterval(function () {
      kirimDetak();
      muatPengumuman();
    }, jedaDetakMs);
  }
})();
