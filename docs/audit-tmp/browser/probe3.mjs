import { chromium } from 'playwright';
const UI = 'http://localhost:5173';
const browser = await chromium.launch();
const page = await (await browser.newContext({ viewport: { width: 1440, height: 1200 } })).newPage();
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
  await page.waitForTimeout(1500);
}
async function show(name, path) {
  errs.length = 0;
  await page.goto(UI + path, { waitUntil: 'domcontentloaded' });
  await page.waitForTimeout(2500);
  const text = await page.locator('body').innerText();
  console.log(`\n### ${name} ${path} url=${new URL(page.url()).pathname} textlen=${text.length}`);
  console.log(text.replace(/\n+/g, ' / ').slice(0, 1800));
  console.log('ERRS:', errs.join(' | ').slice(0, 400) || 'none');
  await page.screenshot({ path: `shot-${name}.png`, fullPage: true });
}
await loginUI('admin@learntrace.test', 'Admin123!');
await show('settings', '/admin/pengaturan-sistem');

await loginUI('guru@learntrace.test', 'Guru123!');
await show('review', '/guru/review/11');
await show('monitoring', '/guru/monitoring/16');

await loginUI('siswa@learntrace.test', 'Siswa123!');
await show('workspace', '/siswa/workspace/16');
await browser.close();
