// Audit UI-11h. Pakai: node scripts/audit-ui/audit.mjs <baseURL> <folderKeluaran>
// Butuh Playwright global (playwright-core) dan Chrome sistem. Tanpa dependensi repo.
import { createRequire } from 'node:module';
import { execSync } from 'node:child_process';
import fs from 'node:fs';
const root = execSync('npm root -g').toString().trim();
const req = createRequire(root + '/');
let chromium;
for (const m of ['playwright-core', 'playwright', '@playwright/cli/node_modules/playwright-core']) { try { ({ chromium } = req(m)); break; } catch { /* coba berikutnya */ } }
if (!chromium) throw new Error('playwright-core global tidak ditemukan');
const base = process.argv[2] || 'http://localhost:8792', out = process.argv[3] || 'audit-out';
fs.mkdirSync(out, { recursive: true });
const b = await chromium.launch({ executablePath: process.env.CHROME || '/usr/bin/google-chrome' });
const laporan = [];
const catat = (rute, vp, tema, jenis, rincian) => laporan.push({ rute, vp, tema, jenis, rincian });

async function masuk(user, sandi) {
  const ctx = await b.newContext();
  const p = await ctx.newPage();
  await p.goto(base + '/login');
  await p.fill('#username', user); await p.fill('#sandi', sandi);
  await p.click('button[type=submit]'); await p.waitForLoadState('networkidle');
  return { ctx, p };
}

function periksaDOM() {
  const hasil = { nama: [], sentuh: [], kontras: [] };
  const lum = (c) => { const f = (v) => { v /= 255; return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4; }; return 0.2126 * f(c[0]) + 0.7152 * f(c[1]) + 0.0722 * f(c[2]); };
  const kanvas = document.createElement('canvas').getContext('2d', { willReadFrequently: true });
  const warna = (s) => { kanvas.clearRect(0, 0, 1, 1); kanvas.fillStyle = '#000'; kanvas.fillStyle = s; kanvas.fillRect(0, 0, 1, 1); const d = kanvas.getImageData(0, 0, 1, 1).data; return { r: [d[0], d[1], d[2]], a: d[3] / 255 }; };
  const latar = (el) => { let x = el; while (x) { const c = warna(getComputedStyle(x).backgroundColor); if (c && c.a > 0.95) return c.r; x = x.parentElement; } return [255, 255, 255]; };
  const terlihat = (e) => { const r = e.getBoundingClientRect(); const s = getComputedStyle(e); return r.width > 0 && r.height > 0 && s.visibility !== 'hidden' && s.display !== 'none'; };
  document.querySelectorAll('a[href],button,input:not([type=hidden]),select,textarea').forEach((e) => {
    if (!terlihat(e) || e.closest('dialog:not([open])')) return;
    const nama = (e.getAttribute('aria-label') || e.innerText || e.textContent || '').trim() || (e.labels && e.labels[0] && e.labels[0].textContent.trim()) || e.getAttribute('title') || e.getAttribute('aria-labelledby');
    if (!nama) hasil.nama.push(e.tagName + '.' + e.className);
    const r = e.getBoundingClientRect();
    if (!e.classList.contains('sr-only') && !e.classList.contains('lompat-konten') && (r.height < 44 || r.width < 44) && e.tagName !== 'INPUT') hasil.sentuh.push(e.tagName + '.' + e.className + ' ' + Math.round(r.width) + 'x' + Math.round(r.height));
  });
  const w = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  const lihat = new Set();
  while (w.nextNode()) {
    const t = w.currentNode; if (!t.textContent.trim()) continue;
    const e = t.parentElement; if (!e || lihat.has(e) || !terlihat(e) || e.closest('dialog:not([open]),script,style,.sr-only')) continue;
    lihat.add(e);
    const s = getComputedStyle(e); const fg = warna(s.color); if (!fg) continue;
    const bg = latar(e); const a = fg.a; const f = fg.r.map((v, i) => v * a + bg[i] * (1 - a));
    const l1 = lum(f), l2 = lum(bg); const rasio = (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
    const besar = parseFloat(s.fontSize) >= 24 || (parseFloat(s.fontSize) >= 18.66 && +s.fontWeight >= 700);
    if (rasio < (besar ? 3 : 4.5) && !e.matches(':disabled,[aria-disabled=true]')) hasil.kontras.push(e.tagName + '.' + e.className + ' ' + rasio.toFixed(2) + ' "' + t.textContent.trim().slice(0, 30) + '"');
  }
  return hasil;
}

async function jelajah({ ctx, p }, peran, rute) {
  const log = [];
  p.on('console', (m) => { if (['error', 'warning'].includes(m.type())) log.push(m.type() + ': ' + m.text()); });
  p.on('response', (r) => { if (r.status() >= 400) log.push(r.status() + ' ' + r.url()); });
  for (const tema of ['terang', 'gelap']) for (const w of [360, 1280]) {
    await p.setViewportSize({ width: w, height: 800 });
    for (const [nama, u] of rute) {
      log.length = 0;
      await p.goto(base + u); await p.waitForLoadState('networkidle');
      await p.evaluate((t) => { document.documentElement.dataset.tema = t; }, tema); await p.waitForTimeout(150);
      if (await p.evaluate(() => document.documentElement.scrollWidth > innerWidth)) catat(u, w, tema, 'SCROLL-X', '');
      if (log.length) catat(u, w, tema, 'KONSOL/HTTP', log.join(' | '));
      const h = await p.evaluate(periksaDOM);
      if (h.nama.length) catat(u, w, tema, 'NAMA', h.nama.slice(0, 5).join('; '));
      if (w === 360 && h.sentuh.length) catat(u, w, tema, 'SENTUH<44', h.sentuh.length + ': ' + h.sentuh.slice(0, 4).join('; '));
      if (h.kontras.length) catat(u, w, tema, 'KONTRAS', h.kontras.length + ': ' + h.kontras.slice(0, 4).join('; '));
      await p.screenshot({ path: `${out}/${peran}-${nama}-${w}-${tema}.png` });
    }
  }
}

const admin = await masuk('fixture-admin', 'FixtureAdmin123!');
await admin.p.goto(base + '/admin/ujian');
const idUjian = await admin.p.$$eval('a[href^="/admin/ujian/"]', (a) => a.map((x) => x.getAttribute('href')).find((h) => /^\/admin\/ujian\/\d+$/.test(h)));
const ruteAdmin = [['beranda', '/admin'], ['pemantauan', '/admin/pemantauan'], ['pelanggaran', '/admin/pelanggaran'], ['log', '/admin/log'], ['kelas', '/admin/kelas'], ['siswa', '/admin/siswa'], ['guru', '/admin/guru'], ['mapel', '/admin/mapel'], ['kartu', '/admin/siswa/kartu'], ['ujian', '/admin/ujian'], ['hub', idUjian], ['soal', idUjian + '/soal'], ['monitor', idUjian + '/monitor'], ['essay', idUjian + '/nilai-essay'], ['impor', idUjian + '/nilai-essay/impor'], ['rekap', idUjian + '/rekap'], ['hasil', '/admin/hasil'], ['pengaturan', '/admin/pengaturan']];
await jelajah(admin, 'admin', ruteAdmin);

// Keyboard: skip-link -> tombol aksi tabel pertama, dialog Enter/Esc, fokus kembali.
const p = admin.p; await p.setViewportSize({ width: 1280, height: 800 }); await p.goto(base + '/admin/mapel');
let ok = false; for (let i = 0; i < 60; i++) { await p.keyboard.press('Tab'); if (await p.evaluate(() => document.activeElement.matches('td button[data-buka-dialog], td button[data-muat-dialog]'))) { ok = true; break; } }
catat('/admin/mapel', 1280, '-', ok ? 'KEYBOARD-OK tab sampai aksi tabel' : 'KEYBOARD-GAGAL tab tidak mencapai aksi tabel', '');
if (ok) { const t0 = Date.now(); await p.keyboard.press('Enter'); await p.waitForSelector('dialog[open]', { timeout: 2000 }).catch(() => {}); const buka = await p.evaluate(() => !!document.querySelector('dialog[open]')); catat('/admin/mapel', 1280, '-', buka ? 'DIALOG-OK ' + (Date.now() - t0) + 'ms' : 'DIALOG-GAGAL', ''); await p.keyboard.press('Escape'); await p.waitForTimeout(200); catat('/admin/mapel', 1280, '-', (await p.evaluate(() => document.activeElement.matches('td button'))) ? 'FOKUS-KEMBALI-OK' : 'FOKUS-KEMBALI-GAGAL', ''); }

// Performa: muat pertama vs kedua /admin/siswa (aset statis dari jaringan).
const c2 = await b.newContext(); const q = await c2.newPage(); const aset = [];
await q.goto(base + '/login'); await q.fill('#username', 'fixture-admin'); await q.fill('#sandi', 'FixtureAdmin123!'); await q.click('button[type=submit]'); await q.waitForLoadState('networkidle');
for (const n of [1, 2]) { aset.length = 0; await q.goto(base + '/admin/siswa'); await q.waitForLoadState('networkidle');
  const r = await q.evaluate(() => { const e = performance.getEntriesByType('resource').filter((x) => x.name.includes('/static/')); return { total: e.length, jaringan: e.filter((x) => x.transferSize > 0).length, byte: e.reduce((a, x) => a + x.transferSize, 0) }; });
  catat('/admin/siswa', '-', '-', 'PERF muat ke-' + n, r.total + ' aset statis, ' + r.jaringan + ' lewat jaringan, ' + r.byte + ' byte'); }

const guru = await masuk('fixture-guru-demo', 'FixtureGuru123!');
await guru.p.goto(base + '/guru/ujian');
const idG = await guru.p.$$eval('a[href^="/guru/ujian/"]', (a) => a.map((x) => x.getAttribute('href')).find((h) => /^\/guru\/ujian\/\d+$/.test(h)));
const ruteGuru = [['beranda', '/guru'], ['ujian', '/guru/ujian']].concat(idG ? [['hub', idG], ['soal', idG + '/soal'], ['monitor', idG + '/monitor'], ['rekap', idG + '/rekap']] : []);
await jelajah(guru, 'guru', ruteGuru);
await b.close();
fs.writeFileSync(out + '/laporan.json', JSON.stringify(laporan, null, 1));
const ringkas = {}; for (const l of laporan) ringkas[l.jenis] = (ringkas[l.jenis] || 0) + 1;
console.log(JSON.stringify(ringkas, null, 1));
for (const l of laporan.slice(0, 80)) console.log(l.rute, l.vp, l.tema, l.jenis, l.rincian.slice(0, 200));
