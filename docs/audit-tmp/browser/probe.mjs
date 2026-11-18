import { chromium } from 'playwright';
const UI = 'http://localhost:5173';
const browser = await chromium.launch();
const page = await (await browser.newContext({ viewport: { width: 1440, height: 1000 } })).newPage();
const errs = [];
page.on('console', m => { if (m.type() === 'error') errs.push(m.text()); });
page.on('pageerror', e => errs.push('PAGEERROR ' + e.message));
page.on('response', r => { if (r.url().includes('/api/') && r.status() >= 400) errs.push(`HTTP ${r.status()} ${r.url()}`); });

async function loginUI(email, pw) {
  await page.goto(UI + '/login', { waitUntil: 'domcontentloaded' });
  await page.evaluate(() => window.localStorage.clear());
  await page.goto(UI + '/login', { waitUntil: 'domcontentloaded' });
  await page.fill('input[type=email]', email);
  await page.fill('input[type=password]', pw);
  await page.click('button[type=submit]');
  await page.waitForTimeout(1800);
  console.log('login ->', new URL(page.url()).pathname);
}

async function show(name, path) {
  errs.length = 0;
  await page.goto(UI + path, { waitUntil: 'domcontentloaded' });
  await page.waitForTimeout(2000);
  const main = await page.locator('main').innerText().catch(() => '(no main)');
  console.log(`\n### ${name} ${path} url=${new URL(page.url()).pathname}`);
  console.log('MAIN:', JSON.stringify(main).slice(0, 900));
  console.log('BODYLEN:', (await page.locator('body').innerText()).length);
  console.log('ERRS:', errs.join(' | ').slice(0, 500) || 'none');
}

await loginUI('admin@learntrace.test', 'Admin123!');
await show('admin mapel', '/admin/mapel');
await show('admin profil', '/admin/profil');
await show('admin dashboard', '/admin/dashboard');

await loginUI('guru@learntrace.test', 'Guru123!');
await show('guru kelas', '/guru/kelas');
await show('guru dashboard', '/guru/dashboard');
await show('guru monitoring 10', '/guru/monitoring/10');

await loginUI('siswa@learntrace.test', 'Siswa123!');
await show('siswa tugas', '/siswa/tugas');
await browser.close();
