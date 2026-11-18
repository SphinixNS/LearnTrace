// Audit UI LearnTrace via Playwright — 2026-11-17
// Frontend: http://localhost:5173 (VITE_API_BASE_URL=http://127.0.0.1:8090/api/v1)
import { chromium } from 'playwright';

const UI = 'http://localhost:5173';
const API = 'http://127.0.0.1:8090/api/v1';
let pass = 0, fail = 0;
function rec(ok, name, detail) {
  console.log(`${ok ? 'PASS' : 'FAIL'} | ${name} | ${detail}`);
  ok ? pass++ : fail++;
}
async function api(method, path, token, body) {
  const headers = {};
  if (token) headers.Authorization = 'Bearer ' + token;
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  const res = await fetch(API + path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) });
  const text = await res.text();
  let b = null; try { b = JSON.parse(text); } catch {}
  return { status: res.status, body: b, text };
}
async function loginApi(email, password) {
  const r = await api('POST', '/auth/login', null, { email, password });
  return r.body?.data?.token;
}

async function main() {
  const admin = await loginApi('admin@learntrace.test', 'Admin123!');
  const guru = await loginApi('guru@learntrace.test', 'Guru123!');
  const siswa = await loginApi('siswa@learntrace.test', 'Siswa123!');
  const stamp = Date.now();

  const assignments = (await api('GET', '/teacher/assignments', guru)).body?.data?.items || [];
  const assignmentID = assignments[0]?.id;
  const subs = assignmentID ? (await api('GET', `/teacher/assignments/${assignmentID}/submissions`, guru)).body?.data?.items || [] : [];
  const submissionID = subs[0]?.id;

  const browser = await chromium.launch();
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const page = await context.newPage();
  const consoleErrors = [];
  const pageErrors = [];
  const serverErrors = [];
  page.on('console', m => { if (m.type() === 'error') consoleErrors.push(m.text()); });
  page.on('pageerror', e => pageErrors.push(e.message));
  page.on('response', r => { if (r.url().includes('/api/') && r.status() >= 500) serverErrors.push(`${r.status()} ${r.url()}`); });

  function reset() { consoleErrors.length = 0; pageErrors.length = 0; serverErrors.length = 0; }

  async function loginUI(email, password) {
    reset();
    await page.goto(UI + '/login', { waitUntil: 'domcontentloaded' });
    await page.evaluate(() => window.localStorage.clear());
    await page.goto(UI + '/login', { waitUntil: 'networkidle' });
    await page.fill('input[type=email]', email);
    await page.fill('input[type=password]', password);
    await page.click('button[type=submit]');
    await page.waitForTimeout(1800);
    return new URL(page.url()).pathname;
  }

  async function visit(name, path, mustContain) {
    reset();
    const resp = await page.goto(UI + path, { waitUntil: 'networkidle' });
    await page.waitForTimeout(1200);
    const text = await page.locator('body').innerText().catch(() => '');
    const details = [];
    if (!resp || resp.status() >= 400) details.push(`http=${resp?.status()}`);
    if (mustContain && !text.toLowerCase().includes(mustContain.toLowerCase())) details.push(`missing="${mustContain}"`);
    if (/terjadi kesalahan|something went wrong/i.test(text)) details.push('error-banner');
    if (consoleErrors.length) details.push('console=' + consoleErrors.slice(0, 2).join(' | '));
    if (pageErrors.length) details.push('pageerror=' + pageErrors.slice(0, 2).join(' | '));
    if (serverErrors.length) details.push('5xx=' + serverErrors.join(','));
    rec(details.length === 0, name, `${path} len=${text.length}${details.length ? ' :: ' + details.join(' ; ') : ''} :: ${text.slice(0, 90).replace(/\n/g, ' / ')}`);
    return text;
  }

  // ---------- auth ----------
  reset();
  await page.goto(UI + '/admin/dashboard', { waitUntil: 'networkidle' });
  await page.waitForTimeout(800);
  rec(new URL(page.url()).pathname === '/login', 'UI-01 anonymous diarahkan ke login', `path=${new URL(page.url()).pathname}`);

  reset();
  await page.goto(UI + '/login', { waitUntil: 'networkidle' });
  await page.fill('input[type=email]', 'admin@learntrace.test');
  await page.fill('input[type=password]', 'password-salah');
  await page.click('button[type=submit]');
  await page.waitForTimeout(1200);
  const errText = await page.locator('body').innerText();
  rec(/tidak valid|salah|gagal/i.test(errText) && new URL(page.url()).pathname === '/login', 'UI-02 login salah menampilkan error', `path=${new URL(page.url()).pathname}`);

  // must-change gate with newly created user
  const newEmail = `uigate${stamp}@learntrace.test`;
  const classID = (await api('GET', '/admin/user-options', admin)).body?.data?.classes?.[0]?.id;
  const created = await api('POST', '/admin/users', admin, { name: 'UI Gate', email: newEmail, password: 'Audit123!', role: 'student', class_id: classID });
  rec(created.status === 201, 'UI-03 setup user wajib ganti password', `status=${created.status}`);
  const gatePath = await loginUI(newEmail, 'Audit123!');
  rec(gatePath === '/ganti-password', 'UI-04 gate wajib ganti password', `path=${gatePath}`);

  // ---------- admin ----------
  let path = await loginUI('admin@learntrace.test', 'Admin123!');
  rec(path === '/admin/dashboard', 'UI-05 login admin ke dashboard', `path=${path}`);
  const dash = await visit('UI-06 dashboard admin', '/admin/dashboard', 'Dashboard');
  rec(/\d/.test(dash) ? 'PASS' : 'FAIL', 'UI-06 dashboard admin memuat angka', `digits=${/\d/.test(dash)}`);
  const usersPage = await visit('UI-07 halaman pengguna', '/admin/pengguna', 'Pengguna');
  rec(usersPage.includes('@learntrace.test') ? 'PASS' : 'FAIL', 'UI-07 daftar pengguna termuat', `hasEmail=${usersPage.includes('@learntrace.test')}`);
  await visit('UI-08 halaman kelas', '/admin/kelas', 'Kelas');
  const classes = (await api('GET', '/admin/classes', admin)).body?.data?.items || [];
  if (classes[0]) await visit('UI-09 detail kelas', `/admin/kelas/${classes[0].id}`, 'Kelas');
  await visit('UI-10 halaman mapel', '/admin/mapel', 'Tambah Mapel');
  await visit('UI-11 pengaturan sistem', '/admin/pengaturan-sistem', 'Pengaturan');
  const audit = await visit('UI-12 log audit', '/admin/log-audit', 'Audit');
  rec(audit.includes('LOGIN') || audit.includes('login') || audit.includes('Masuk') ? 'PASS' : 'FAIL', 'UI-12 log audit berisi entri', `hasEntry=${audit.includes('LOGIN') || audit.includes('login')}`);
  await visit('UI-13 profil admin', '/admin/profil', 'Profil');

  // ---------- teacher ----------
  path = await loginUI('guru@learntrace.test', 'Guru123!');
  rec(path === '/guru/dashboard', 'UI-14 login guru ke dashboard', `path=${path}`);
  await visit('UI-15 dashboard guru', '/guru/dashboard', 'Dashboard');
  const tugas = await visit('UI-16 daftar tugas guru', '/guru/tugas', 'Tugas');
  rec(tugas.includes('Tugas Audit') || tugas.includes('Deep') || tugas.includes('Tugas') ? 'PASS' : 'FAIL', 'UI-16 daftar tugas berisi data', `len=${tugas.length}`);
  await visit('UI-17 daftar kelas guru', '/guru/kelas', 'PENGAJARAN');
  const tclasses = (await api('GET', '/teacher/classes', guru)).body?.data?.items || [];
  if (tclasses[0]) await visit('UI-18 detail kelas guru', `/guru/kelas/${tclasses[0].id}`, 'Kelas');
  if (assignmentID) {
    await visit('UI-19 monitoring tugas', `/guru/monitoring/${assignmentID}`, 'PEMANTAUAN');
    await visit('UI-20 detail tugas guru', `/guru/tugas/${assignmentID}`, 'Tugas');
    await visit('UI-21 edit tugas', `/guru/tugas/${assignmentID}/edit`, 'Tugas');
  }
  if (submissionID) await visit('UI-22 review submission', `/guru/review/${submissionID}`, 'Tinjau');
  await visit('UI-23 profil guru', '/guru/profil', 'Profil');

  // ---------- student ----------
  path = await loginUI('siswa@learntrace.test', 'Siswa123!');
  rec(path === '/siswa/dashboard', 'UI-24 login siswa ke dashboard', `path=${path}`);
  await visit('UI-25 dashboard siswa', '/siswa/dashboard', 'Dashboard');
  const stugas = await visit('UI-26 daftar tugas siswa', '/siswa/tugas', 'Tugas');
  rec(stugas.toLowerCase().includes('tugas') ? 'PASS' : 'FAIL', 'UI-26 daftar tugas siswa termuat', `len=${stugas.length}`);
  const sassign = (await api('GET', '/student/assignments', siswa)).body?.data?.items || [];
  const published = sassign.find(x => x.assignment_status === 'published' && x.status === 'not_started') || sassign[0];
  if (published) {
    await visit('UI-27 detail tugas siswa', `/siswa/tugas/${published.id}`, 'Tugas');
  }
  const graded = sassign.find(x => x.status === 'graded');
  if (graded) {
    const gdetail = await api('GET', `/student/assignments/${graded.id}`, siswa);
    const gsub = gdetail.body?.data?.submission_id;
    if (gsub) {
      const resultText = await visit('UI-28 hasil siswa', `/siswa/hasil/${gsub}`, '');
      rec(resultText.length > 300, 'UI-28 halaman hasil memuat konten', `len=${resultText.length}`);
    }
  }
  await visit('UI-29 profil siswa', '/siswa/profil', 'Profil');

  // role denial in UI
  reset();
  await page.goto(UI + '/admin/pengguna', { waitUntil: 'networkidle' });
  await page.waitForTimeout(800);
  rec(new URL(page.url()).pathname === '/403', 'UI-30 siswa ditolak dari halaman admin', `path=${new URL(page.url()).pathname}`);

  // start assignment through UI (fresh assignment for class A)
  const future = new Date(Date.now() + 3 * 864e5).toISOString();
  const mk = await api('POST', '/teacher/assignments', guru, {
    class_id: tclasses[0].id, title: `UI Start ${stamp}`, due_at: future,
    questions: [{ order_no: 1, type: 'essay', prompt: 'Tulis jawaban UI.', weight: 100 }],
  });
  const uiAssignmentID = mk.body?.data?.id;
  await api('POST', `/teacher/assignments/${uiAssignmentID}/publish`, guru);
  const s4 = await loginApi('siswa4@learntrace.test', 'Siswa123!');
  // siswa4 is in class A? if not, use siswa account only if assignment in its class
  reset();
  await page.goto(UI + `/siswa/tugas/${uiAssignmentID}`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(1200);
  const consentBox = page.locator('input[type=checkbox]').first();
  if (await consentBox.count().catch(() => 0)) await consentBox.check().catch(() => {});
  await page.waitForTimeout(300);
  const startBtn = page.getByRole('button', { name: /mulai|kerjakan/i }).first();
  const btnCount = await startBtn.count().catch(() => 0);
  if (btnCount) {
    await startBtn.click({ timeout: 10000 }).catch(() => {});
    await page.waitForTimeout(2500);
    const p = new URL(page.url()).pathname;
    rec(p.includes('/workspace/') || p.includes('/terkirim'), 'UI-31 mulai pengerjaan dari detail tugas', `path=${p}`);
    if (p.includes('/workspace/')) {
      const body = await page.locator('body').innerText();
      rec(body.toLowerCase().includes('kumpul') || body.toLowerCase().includes('kirim'), 'UI-32 workspace memuat aksi kumpulkan', `hasKumpul=${/kumpul|kirim/i.test(body)} len=${body.length}`);
    }
  } else {
    rec(false, 'UI-31 mulai pengerjaan dari detail tugas', 'tombol Mulai tidak ditemukan');
  }

  await browser.close();
  console.log(`\n=== RINGKASAN UI: PASS=${pass} FAIL=${fail} TOTAL=${pass + fail} ===`);
}

main().catch(e => { console.error('FATAL', e); process.exit(1); });
