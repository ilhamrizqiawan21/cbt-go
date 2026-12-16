// Jalankan dari portal fixture --demo di Playwright CLI:
// playwright-cli run-code "$(cat scripts/audit-ui/navigasi.js)"
async page => {
  const cek = (benar, pesan) => { if (!benar) throw new Error(pesan); };
  const fokus = selector => page.evaluate(s => document.activeElement.matches(s), selector);
  const menu = page.locator('.tombol-menu');
  const cari = page.locator('.cari-menu input');
  const tautan = page.locator('.sidebar-nav a:visible');

  await page.reload();
  await page.keyboard.press('Tab');
  cek(await fokus('.lompat-konten'), 'Tautan lompat harus bisa dijangkau dengan Tab');
  await page.keyboard.press('Enter');
  await page.keyboard.press('Tab');
  cek(await fokus('.jalur-utama'), 'Tautan lompat harus mengarah ke pilihan peran');
  await page.click('.jalur:last-child');
  await page.fill('#username', 'fixture-admin');
  await page.fill('#sandi', 'FixtureAdmin123!');
  await page.click('button[type=submit]');

  for (const width of [360, 1280]) {
    await page.setViewportSize({ width, height: 780 });
    if (width === 360 || await menu.getAttribute('aria-expanded') === 'false') await menu.click();
    await cari.fill('tidak-ada-menu-ini');
    cek(await tautan.count() === 0 && await page.locator('.hasil-menu').isVisible(), 'Hasil kosong');
    await cari.fill(' SiSwA ');
    cek(await tautan.count() === 1 && await tautan.getAttribute('href') === '/admin/siswa', 'Filter menu siswa');
    await page.keyboard.press('Escape');
    cek(await tautan.count() > 1 && await fokus('.cari-menu input'), 'Pulihkan daftar menu');
    if (width === 360) {
      await page.keyboard.press('Escape');
      cek(await fokus('.tombol-menu'), 'Kembalikan fokus setelah menutup menu');
    }
  }
}
