// Audit API LearnTrace — 2026-11-17
// Target: server audit lokal http://127.0.0.1:8090, DB learntrace_audit_20261117
// Hanya membaca/menulis data di DB disposable ini.

const BASE = 'http://127.0.0.1:8090/api/v1';
const out = [];
let pass = 0, fail = 0;
const ids = {};

function rec(status, name, detail) {
  out.push(`${status} | ${name} | ${detail}`);
  if (status === 'PASS') pass++; else fail++;
  console.log(`${status} | ${name} | ${detail}`);
}

function expect(name, res, allowed, extraCheck) {
  const st = res.status;
  const okStatus = allowed.includes(st);
  let extra = true, extraMsg = '';
  if (okStatus && extraCheck) {
    try {
      const r = extraCheck(res);
      if (r && typeof r === 'object') { extra = r.ok; extraMsg = r.msg || ''; }
      else if (r === false) extra = false;
    } catch (e) { extra = false; extraMsg = 'extra check error: ' + e.message; }
  }
  const msg = (res.body && res.body.error) ? res.body.error : (res.body && res.body.message) || String(res.text || '').slice(0, 80);
  rec(okStatus && extra ? 'PASS' : 'FAIL', name, `status=${st} allowed=${allowed.join('/')}${extraMsg ? ' ' + extraMsg : ''} :: ${String(msg).slice(0, 120)}`);
  return res;
}

async function api(method, path, opt = {}) {
  const headers = {};
  if (opt.token) headers.Authorization = 'Bearer ' + opt.token;
  let body;
  if (opt.json !== undefined) { headers['Content-Type'] = 'application/json'; body = JSON.stringify(opt.json); }
  if (opt.form) body = opt.form;
  const res = await fetch(BASE + path, { method, headers, body });
  const text = await res.text();
  let b = null;
  try { b = JSON.parse(text); } catch {}
  return { status: res.status, body: b, text, headers: res.headers };
}

async function login(email, password) {
  const r = await api('POST', '/auth/login', { json: { email, password } });
  return { r, token: r.body?.data?.token, user: r.body?.data?.user };
}

const P = {
  admin: 'Admin123!', teacher: 'Guru123!', student: 'Siswa123!',
};

async function main() {
  // ---------- F-AUTH ----------
  const adminL = await login('admin@learntrace.test', P.admin);
  expect('F-AUTH-01 login admin valid', adminL.r, [200], r => !!r.body?.data?.token);
  ids.admin = adminL.token; ids.adminUser = adminL.user;

  const guruL = await login('guru@learntrace.test', P.teacher);
  expect('F-AUTH-01 login guru valid', guruL.r, [200], r => !!r.body?.data?.token);
  ids.teacher = guruL.token; ids.teacherUser = guruL.user;

  const guru2L = await login('guru2@learntrace.test', P.teacher);
  expect('F-AUTH-01 login guru2 valid', guru2L.r, [200]);
  ids.teacher2 = guru2L.token; ids.teacher2User = guru2L.user;

  const siswaL = await login('siswa@learntrace.test', P.student);
  expect('F-AUTH-01 login siswa valid', siswaL.r, [200]);
  ids.student = siswaL.token; ids.studentUser = siswaL.user;

  ids.students = [];
  for (let i = 2; i <= 5; i++) {
    const l = await login(`siswa${i}@learntrace.test`, P.student);
    ids.students.push({ token: l.token, user: l.user });
  }
  expect('F-AUTH-01 login siswa2-5 valid', { status: ids.students.every(s => s.token) ? 200 : 500, body: {} }, [200]);

  expect('F-AUTH-01 login password salah', await api('POST', '/auth/login', { json: { email: 'admin@learntrace.test', password: 'salah-sekali' } }), [401]);
  expect('F-AUTH-01 login email tidak terdaftar', await api('POST', '/auth/login', { json: { email: 'nobody@x.test', password: 'whatever1' } }), [401]);
  expect('F-AUTH-01 login body kosong', await api('POST', '/auth/login', { json: {} }), [400]);
  expect('F-AUTH-01 login email format invalid', await api('POST', '/auth/login', { json: { email: 'bukan-email', password: 'x' } }), [400]);

  expect('F-AUTH-02 me tanpa token', await api('GET', '/auth/me'), [401]);
  expect('F-AUTH-02 me token sampah', await api('GET', '/auth/me', { token: 'abc.def.ghi' }), [401]);
  expect('F-AUTH-02 me token valid', await api('GET', '/auth/me', { token: ids.admin }), [200], r => r.body?.data?.user?.role === 'admin' || r.body?.data?.role === 'admin');

  // admin helper
  const admin = (m, p, o = {}) => api(m, p, { ...o, token: ids.admin });
  const guru = (m, p, o = {}) => api(m, p, { ...o, token: ids.teacher });
  const guru2 = (m, p, o = {}) => api(m, p, { ...o, token: ids.teacher2 });
  const siswa = (m, p, o = {}) => api(m, p, { ...o, token: ids.student });

  // ---------- Role denial ----------
  expect('Otorisasi siswa -> admin/users', await siswa('GET', '/admin/users'), [403]);
  expect('Otorisasi siswa -> teacher/assignments', await siswa('GET', '/teacher/assignments'), [403]);
  expect('Otorisasi guru -> admin/users', await guru('GET', '/admin/users'), [403]);
  expect('Otorisasi guru -> student/dashboard', await guru('GET', '/student/dashboard'), [403]);
  expect('Otorisasi admin -> teacher/assignments', await admin('GET', '/teacher/assignments'), [403]);
  expect('Otorisasi admin -> student/dashboard', await admin('GET', '/student/dashboard'), [403]);
  expect('Otorisasi tanpa token -> admin/users', await api('GET', '/admin/users'), [401]);

  // ---------- F-ADM-U ----------
  const opts = expect('F-ADM-U01 user-options', await admin('GET', '/admin/user-options'), [200], r => Array.isArray(r.body?.data?.classes) && Array.isArray(r.body?.data?.subjects));
  if (opts.body?.data) { ids.classes = opts.body.data.classes; ids.subjects = opts.body.data.subjects; }

  const users = expect('F-ADM-U02 daftar pengguna', await admin('GET', '/admin/users?page=1&limit=5'), [200], r => Array.isArray(r.body?.data?.items));
  if (users.body?.data?.items) ids.userList = users.body.data.items;
  expect('F-ADM-U02 filter role', await admin('GET', '/admin/users?role=teacher'), [200], r => (r.body?.data?.items || []).every(u => u.role === 'teacher'));
  expect('F-ADM-U02 page invalid', await admin('GET', '/admin/users?page=abc'), [400]);
  expect('F-ADM-U02 limit tidak wajar', await admin('GET', '/admin/users?limit=100000'), [200, 400]);

  const uid = ids.teacherUser.id;
  expect('F-ADM-U03 detail pengguna', await admin('GET', `/admin/users/${uid}`), [200], r => r.body?.data?.id === uid);
  expect('F-ADM-U03 detail tidak ada', await admin('GET', '/admin/users/999999'), [404]);
  expect('F-ADM-U03 detail id invalid', await admin('GET', '/admin/users/abc'), [400]);

  const stamp = Date.now();
  ids.tmpEmail = `audit${stamp}@learntrace.test`;
  const classID = ids.classes?.[0]?.id;
  ids.classID = classID;
  const created = expect('F-ADM-U04 tambah pengguna siswa', await admin('POST', '/admin/users', {
    json: { name: 'Audit Siswa', email: ids.tmpEmail, password: 'Audit123!', role: 'student', class_id: classID },
  }), [201], r => r.body?.data?.id > 0);
  ids.tmpUserId = created.body?.data?.id;
  ids.tmpStudentProfileID = created.body?.data?.student_id;
  rec(ids.tmpStudentProfileID ? 'PASS' : 'FAIL', 'F-ADM-U04 respons memuat student_id', `student_id=${ids.tmpStudentProfileID}`);
  expect('F-ADM-U04 email duplikat', await admin('POST', '/admin/users', {
    json: { name: 'Dup', email: ids.tmpEmail, password: 'Audit123!', role: 'student', class_id: classID },
  }), [409]);
  expect('F-ADM-U04 role tidak diizinkan (admin)', await admin('POST', '/admin/users', {
    json: { name: 'Bad', email: `bad${stamp}@x.test`, password: 'Audit123!', role: 'admin' },
  }), [400]);
  expect('F-ADM-U04 password pendek', await admin('POST', '/admin/users', {
    json: { name: 'Bad', email: `short${stamp}@x.test`, password: '123', role: 'student', class_id: classID },
  }), [400]);
  expect('F-ADM-U04 siswa tanpa kelas', await admin('POST', '/admin/users', {
    json: { name: 'NoClass', email: `noclass${stamp}@x.test`, password: 'Audit123!', role: 'student' },
  }), [400]);

  expect('F-ADM-U05 ubah pengguna', await admin('PUT', `/admin/users/${ids.tmpUserId}`, {
    json: { name: 'Audit Siswa Ubah', email: ids.tmpEmail, class_id: classID },
  }), [200], r => r.body?.data?.name === 'Audit Siswa Ubah');
  expect('F-ADM-U05 ubah email ke milik orang lain', await admin('PUT', `/admin/users/${ids.tmpUserId}`, {
    json: { name: 'Audit', email: 'admin@learntrace.test', class_id: classID },
  }), [409]);
  expect('F-ADM-U05 ubah id tidak ada', await admin('PUT', '/admin/users/999999', { json: { name: 'X', email: `x${stamp}@x.test` } }), [404]);

  expect('F-ADM-U06 nonaktifkan pengguna', await admin('PATCH', `/admin/users/${ids.tmpUserId}/status`, { json: { is_active: false } }), [200]);
  expect('F-AUTH-01 login akun nonaktif', (await login(ids.tmpEmail, 'Audit123!')).r, [401, 403]);
  expect('F-ADM-U06 aktifkan kembali', await admin('PATCH', `/admin/users/${ids.tmpUserId}/status`, { json: { is_active: true } }), [200]);
  expect('F-ADM-U06 status body kosong', await admin('PATCH', `/admin/users/${ids.tmpUserId}/status`, { json: {} }), [400]);

  // reset password + revokasi token (F-AUTH-04)
  const tmpLogin = await login(ids.tmpEmail, 'Audit123!');
  expect('F-AUTH-01 login akun baru', tmpLogin.r, [200]);
  const reset = expect('F-ADM-U07 reset password', await admin('POST', `/admin/users/${ids.tmpUserId}/reset-password`), [200], r => typeof r.body?.data?.temporary_password === 'string');
  ids.tmpTempPw = reset.body?.data?.temporary_password;
  expect('F-AUTH-04 token lama gugur setelah reset', await api('GET', '/auth/me', { token: tmpLogin.token }), [401]);
  expect('F-ADM-U07 login password lama gagal', (await login(ids.tmpEmail, 'Audit123!')).r, [401]);
  if (ids.tmpTempPw) {
    const relog = await login(ids.tmpEmail, ids.tmpTempPw);
    expect('F-ADM-U07 login password sementara', relog.r, [200]);
    ids.tmpToken = relog.token;
  }

  // subject-change (endpoint tanpa UI)
  expect('F-ADM-U08 pratinjau ganti mapel guru', await admin('GET', `/admin/users/${ids.teacherUser.id}/subject-change`), [200]);
  expect('F-ADM-U08 pratinjau untuk siswa', await admin('GET', `/admin/users/${ids.tmpUserId}/subject-change`), [400, 404, 409]);
  expect('F-ADM-U08 pratinjau id tidak ada', await admin('GET', '/admin/users/999999/subject-change'), [404]);
  expect('F-ADM-U09 ganti mapel subject_id kosong', await admin('POST', `/admin/users/${ids.teacherUser.id}/subject-change`, { json: {} }), [400, 409]);

  // import CSV users
  const csv = `name,email,role,class,subject\nAudit CSV,auditcsv${stamp}@learntrace.test,student,${ids.classes?.[0]?.name || 'Kelas A'},\n`;
  let fd = new FormData();
  fd.append('file', new Blob([csv], { type: 'text/csv' }), 'users.csv');
  const imp = expect('F-ADM-U10 impor akun CSV valid', await admin('POST', '/admin/users/import', { form: fd }), [200], r => r.body?.data?.created_count === 1);
  if (imp.body?.data?.temporary_passwords?.[0]) ids.csvUserPw = imp.body.data.temporary_passwords[0];

  fd = new FormData();
  fd.append('file', new Blob(['name,email\nX,x@y.test\n'], { type: 'text/csv' }), 'bad.csv');
  expect('F-ADM-U10 impor CSV header salah', await admin('POST', '/admin/users/import', { form: fd }), [400]);
  fd = new FormData();
  fd.append('file', new Blob(['name,email,role,class,subject\n'], { type: 'text/csv' }), 'empty.csv');
  expect('F-ADM-U10 impor CSV hanya header', await admin('POST', '/admin/users/import', { form: fd }), [400]);
  expect('F-ADM-U10 impor tanpa file', await admin('POST', '/admin/users/import', {}), [400]);

  expect('F-ADM-U11 audit log memuat aksi user', await admin('GET', '/admin/audit-logs?limit=50'), [200], r => JSON.stringify(r.body?.data || {}).includes('user'));

  // ---------- F-ADM-C ----------
  const cls = expect('F-ADM-C01 daftar kelas', await admin('GET', '/admin/classes'), [200], r => Array.isArray(r.body?.data?.items));
  expect('F-ADM-C02 tambah kelas', await admin('POST', '/admin/classes', { json: { name: `Kelas Audit ${stamp}` } }), [201]);
  expect('F-ADM-C02 nama kelas kosong', await admin('POST', '/admin/classes', { json: { name: '' } }), [400]);
  expect('F-ADM-C02 nama kelas duplikat', await admin('POST', '/admin/classes', { json: { name: ids.classes?.[0]?.name } }), [409]);

  const newCls = await admin('POST', '/admin/classes', { json: { name: `Kelas Audit2 ${stamp}` } });
  ids.auditClassID = newCls.body?.data?.id;
  expect('F-ADM-C03 detail kelas', await admin('GET', `/admin/classes/${ids.auditClassID}`), [200]);
  expect('F-ADM-C03 detail kelas tidak ada', await admin('GET', '/admin/classes/999999'), [404]);
  expect('F-ADM-C04 ubah kelas', await admin('PUT', `/admin/classes/${ids.auditClassID}`, { json: { name: `Kelas Audit2b ${stamp}` } }), [200]);
  expect('F-ADM-C06 tambah siswa ke kelas', await admin('POST', `/admin/classes/${ids.auditClassID}/students`, { json: { student_id: ids.tmpStudentProfileID, move: true } }), [200, 201]);
  expect('F-ADM-C06 tambah siswa duplikat', await admin('POST', `/admin/classes/${ids.auditClassID}/students`, { json: { student_id: ids.tmpStudentProfileID, move: true } }), [400, 409]);
  expect('F-ADM-C06 tambah siswa tidak ada', await admin('POST', `/admin/classes/${ids.auditClassID}/students`, { json: { student_id: 999999 } }), [400, 404]);
  expect('F-ADM-C07 lepas siswa', await admin('DELETE', `/admin/classes/${ids.auditClassID}/students/${ids.tmpStudentProfileID}`), [200, 204]);
  expect('F-ADM-C07 lepas siswa tidak terdaftar', await admin('DELETE', `/admin/classes/${ids.auditClassID}/students/${ids.tmpStudentProfileID}`), [404]);

  const scsv = `email\n${ids.tmpEmail}\n`;
  fd = new FormData();
  fd.append('file', new Blob([scsv], { type: 'text/csv' }), 'students.csv');
  expect('F-ADM-C08 impor siswa CSV', await admin('POST', `/admin/classes/${ids.auditClassID}/students/import`, { form: fd }), [200], r => r.body?.data?.added_count === 1);
  expect('F-ADM-C08 impor kelas tidak ada', await admin('POST', '/admin/classes/999999/students/import', { form: fd }), [404]);

  await admin('POST', `/admin/classes/${ids.auditClassID}/students`, { json: { student_id: ids.tmpStudentProfileID } });
  expect('F-ADM-C05 hapus kelas berisi siswa', await admin('DELETE', `/admin/classes/${ids.auditClassID}`), [409]);
  await admin('DELETE', `/admin/classes/${ids.auditClassID}/students/${ids.tmpStudentProfileID}`);
  expect('F-ADM-C05 hapus kelas kosong', await admin('DELETE', `/admin/classes/${ids.auditClassID}`), [200, 204]);

  // ---------- F-ADM-S ----------
  expect('F-ADM-S01 daftar mapel', await admin('GET', '/admin/subjects'), [200]);
  const subjName = `Mapel Audit ${stamp}`;
  const subj = expect('F-ADM-S02 tambah mapel', await admin('POST', '/admin/subjects', { json: { name: subjName } }), [201]);
  ids.auditSubjectID = subj.body?.data?.id;
  expect('F-ADM-S02 mapel duplikat', await admin('POST', '/admin/subjects', { json: { name: subjName } }), [409]);
  expect('F-ADM-S02 mapel kosong', await admin('POST', '/admin/subjects', { json: { name: '' } }), [400]);
  expect('F-ADM-S03 detail mapel', await admin('GET', `/admin/subjects/${ids.auditSubjectID}`), [200]);
  expect('F-ADM-S03 detail mapel tidak ada', await admin('GET', '/admin/subjects/999999'), [404]);
  expect('F-ADM-S04 ubah mapel', await admin('PUT', `/admin/subjects/${ids.auditSubjectID}`, { json: { name: subjName + 'b' } }), [200]);
  const teachOpts = expect('F-ADM-S06 pilihan guru', await admin('GET', '/admin/teachers/options'), [200], r => Array.isArray(r.body?.data?.teachers));
  ids.teacherID = teachOpts.body?.data?.teachers?.[0]?.id;
  expect('F-ADM-S07 daftar class-subjects', await admin('GET', '/admin/class-subjects'), [200]);
  // Guru 1 mengampu mapel 1; kelas baru supaya tautan belum ada.
  const linkCls = await admin('POST', '/admin/classes', { json: { name: `Kelas Tautan ${stamp}` } });
  ids.linkClassID = linkCls.body?.data?.id;
  const cs = expect('F-ADM-S08 tautkan kelas-mapel-guru', await admin('POST', '/admin/class-subjects', { json: { class_id: ids.linkClassID, subject_id: 1, teacher_id: ids.teacherID } }), [200, 201]);
  ids.auditClassSubjectID = cs.body?.data?.id;
  expect('F-ADM-S08 tautan duplikat', await admin('POST', '/admin/class-subjects', { json: { class_id: ids.linkClassID, subject_id: 1, teacher_id: ids.teacherID } }), [409]);
  expect('F-ADM-S08 tautan FK invalid', await admin('POST', '/admin/class-subjects', { json: { class_id: 999999, subject_id: 999999, teacher_id: 999999 } }), [400, 404]);
  expect('F-ADM-S08 tautan guru-mapel tidak cocok', await admin('POST', '/admin/class-subjects', { json: { class_id: ids.linkClassID, subject_id: 2, teacher_id: ids.teacherID } }), [400, 409]);
  expect('F-ADM-S09 hapus tautan', await admin('DELETE', `/admin/class-subjects/${ids.auditClassSubjectID}`), [200, 204]);
  expect('F-ADM-S05 hapus mapel', await admin('DELETE', `/admin/subjects/${ids.auditSubjectID}`), [200, 204]);

  // ---------- F-ADM-SET / A / D ----------
  const set = expect('F-ADM-SET01 baca pengaturan', await admin('GET', '/admin/settings'), [200]);
  const settingsText = JSON.stringify(set.body?.data || {});
  rec(/api_key|apikey/i.test(settingsText) && /sk-[A-Za-z0-9]/.test(settingsText) ? 'FAIL' : 'PASS', 'F-ADM-SET01 API key tidak bocor mentah', 'response fields=' + Object.keys(set.body?.data || {}).join(','));
  expect('F-ADM-SET02 simpan URL invalid', await admin('PUT', '/admin/settings', {
    json: { ai_base_url: 'bukan-url', ai_api_key: '', ai_models: ['a', 'b', 'c', 'd', 'e'], similarity_high: 90, similarity_medium: 80, paste_high: 70, paste_medium: 30 },
  }), [400]);
  expect('F-ADM-SET02 simpan model kurang dari 5', await admin('PUT', '/admin/settings', {
    json: { ai_base_url: 'https://example.test/v1', ai_api_key: '', ai_models: ['a'], similarity_high: 90, similarity_medium: 80, paste_high: 70, paste_medium: 30 },
  }), [400]);
  expect('F-ADM-SET02 simpan similarity di luar rentang', await admin('PUT', '/admin/settings', {
    json: { ai_base_url: 'https://example.test/v1', ai_api_key: '', ai_models: ['a', 'b', 'c', 'd', 'e'], similarity_high: 120, similarity_medium: 80, paste_high: 70, paste_medium: 30 },
  }), [400]);
  expect('F-ADM-SET02 simpan pengaturan valid', await admin('PUT', '/admin/settings', {
    json: { ai_base_url: 'https://example.test/v1', ai_api_key: '', ai_models: ['m1', 'm2', 'm3', 'm4', 'm5'], similarity_high: 90, similarity_medium: 80, paste_high: 70, paste_medium: 30 },
  }), [200]);
  expect('F-ADM-SET03 uji koneksi tanpa API key', await admin('POST', '/admin/settings/test-connection'), [400]);
  expect('F-ADM-A01 daftar log audit', await admin('GET', '/admin/audit-logs?page=1&limit=20'), [200], r => Array.isArray(r.body?.data?.items));
  expect('F-ADM-A01 log audit page invalid', await admin('GET', '/admin/audit-logs?page=-1'), [400]);
  expect('F-ADM-D01 dashboard admin', await admin('GET', '/admin/dashboard'), [200]);

  // reset settings kembali tanpa koneksi agar AI tetap "belum dikonfigurasi"
  await admin('PUT', '/admin/settings', {
    json: { ai_base_url: '', ai_api_key: '', ai_models: [], similarity_high: 90, similarity_medium: 80, paste_high: 70, paste_medium: 30 },
  });

  // ---------- F-TCH-D / C ----------
  const tdash = expect('F-TCH-D01 dashboard guru', await guru('GET', '/teacher/dashboard'), [200]);
  const tclasses = expect('F-TCH-C01 daftar kelas guru', await guru('GET', '/teacher/classes'), [200], r => Array.isArray(r.body?.data?.items));
  ids.teacherClasses = tclasses.body?.data?.items;
  const ownClassID = ids.teacherClasses?.[0]?.id;
  ids.ownClassID = ownClassID;
  expect('F-TCH-C02 detail kelas sendiri', await guru('GET', `/teacher/classes/${ownClassID}`), [200]);
  expect('F-TCH-C02 detail kelas guru lain', await guru2('GET', `/teacher/classes/${ownClassID}`), [403, 404]);
  expect('F-TCH-C02 detail kelas tidak ada', await guru('GET', '/teacher/classes/999999'), [404]);

  // ---------- F-TCH-A ----------
  expect('F-TCH-A01 default form tugas', await guru('GET', '/teacher/assignments/defaults'), [200]);
  const alist = expect('F-TCH-A02 daftar tugas guru', await guru('GET', '/teacher/assignments'), [200], r => Array.isArray(r.body?.data?.items));
  const ownAssignments = alist.body?.data?.items || [];
  expect('F-TCH-A02 filter status invalid', await guru('GET', '/teacher/assignments?status=ngawur'), [200, 400]);
  expect('F-TCH-A02 filter class_id invalid', await guru('GET', '/teacher/assignments?class_id=abc'), [400]);

  const future = new Date(Date.now() + 7 * 864e5).toISOString();
  const baseQ = [
    { order_no: 1, type: 'essay', prompt: 'Jelaskan variabel.', weight: 25 },
    { order_no: 2, type: 'code', prompt: 'Tulis fungsi tambah.', language: 'python', weight: 25 },
    { order_no: 3, type: 'query', prompt: 'Tulis SELECT semua baris.', language: 'sql', weight: 25 },
    { order_no: 4, type: 'short', prompt: 'Sebutkan tipe data angka bulat.', answer_key: 'integer', alt_keywords: ['int'], weight: 25 },
  ];
  const assignBody = (over = {}) => ({
    class_id: ids.ownClassID, title: `Tugas Audit ${stamp}`, instructions: 'Audit', due_at: future,
    time_limit_minutes: 60, paste_high: 70, paste_medium: 30, questions: baseQ, ...over,
  });

  expect('F-TCH-A03 tipe soal invalid', await guru('POST', '/teacher/assignments', { json: assignBody({ title: 'Bad type', questions: [{ order_no: 1, type: 'ngawur', prompt: 'x', weight: 10 }] }) }), [400]);
  expect('F-TCH-A03 code tanpa language', await guru('POST', '/teacher/assignments', { json: assignBody({ title: 'Bad lang', questions: [{ order_no: 1, type: 'code', prompt: 'x', weight: 10 }] }) }), [400]);
  expect('F-TCH-A03 short tanpa answer_key', await guru('POST', '/teacher/assignments', { json: assignBody({ title: 'Bad key', questions: [{ order_no: 1, type: 'short', prompt: 'x', weight: 10 }] }) }), [400]);
  expect('F-TCH-A03 weight nol', await guru('POST', '/teacher/assignments', { json: assignBody({ title: 'Bad weight', questions: [{ order_no: 1, type: 'essay', prompt: 'x', weight: 0 }] }) }), [400]);
  expect('F-TCH-A03 order_no duplikat', await guru('POST', '/teacher/assignments', { json: assignBody({ title: 'Dup order', questions: [
    { order_no: 1, type: 'essay', prompt: 'a', weight: 10 }, { order_no: 1, type: 'essay', prompt: 'b', weight: 10 }] }) }), [400]);
  expect('F-TCH-A03 soal kosong', await guru('POST', '/teacher/assignments', { json: assignBody({ title: 'No q', questions: [] }) }), [400]);
  const pastDraft = await guru('POST', '/teacher/assignments', { json: assignBody({ title: `Past ${stamp}`, due_at: '2020-01-01T00:00:00Z' }) });
  expect('F-TCH-A03 draft deadline lampau dibuat', pastDraft, [201]);
  expect('F-TCH-A07 publish deadline lampau ditolak', await guru('POST', `/teacher/assignments/${pastDraft.body?.data?.id}/publish`), [400]);
  expect('F-TCH-A03 kelas bukan milik guru', await guru('POST', '/teacher/assignments', { json: assignBody({ class_id: 999999, title: 'Other class' }) }), [403, 404]);
  const createdAssign = expect('F-TCH-A03 buat tugas 4 tipe', await guru('POST', '/teacher/assignments', { json: assignBody() }), [201]);
  ids.assignmentID = createdAssign.body?.data?.id;
  ids.assignment = createdAssign.body?.data;

  expect('F-TCH-A04 detail tugas sendiri', await guru('GET', `/teacher/assignments/${ids.assignmentID}`), [200]);
  expect('F-TCH-A04 detail tugas guru lain', await guru2('GET', `/teacher/assignments/${ids.assignmentID}`), [403, 404]);
  expect('F-TCH-A04 detail tugas tidak ada', await guru('GET', '/teacher/assignments/999999'), [404]);
  expect('F-TCH-A05 ubah tugas', await guru('PUT', `/teacher/assignments/${ids.assignmentID}`, { json: assignBody({ title: `Tugas Audit Ubah ${stamp}` }) }), [200]);
  expect('F-TCH-A05 ubah oleh guru lain', await guru2('PUT', `/teacher/assignments/${ids.assignmentID}`, { json: assignBody() }), [403, 404]);

  // ---------- F-TCH publish/close ----------
  expect('F-TCH-A07 publish tugas', await guru('POST', `/teacher/assignments/${ids.assignmentID}/publish`), [200]);
  expect('F-TCH-A07 publish ulang', await guru('POST', `/teacher/assignments/${ids.assignmentID}/publish`), [400]);
  expect('F-TCH-A07 publish oleh guru lain', await guru2('POST', `/teacher/assignments/${ids.assignmentID}/publish`), [403, 404]);

  // ---------- F-STU ----------
  expect('F-STU-D01 dashboard siswa', await siswa('GET', '/student/dashboard'), [200]);
  const slist = expect('F-STU-A01 daftar tugas siswa', await siswa('GET', '/student/assignments'), [200], r => Array.isArray(r.body?.data?.items));
  const sItems = slist.body?.data?.items || [];
  const visible = sItems.find(x => x.id === ids.assignmentID);
  rec(visible ? 'PASS' : 'FAIL', 'F-STU-A01 tugas published terlihat siswa', `assignment=${ids.assignmentID} visible=${!!visible}`);
  const sdetail = expect('F-STU-A02 detail tugas', await siswa('GET', `/student/assignments/${ids.assignmentID}`), [200], r => !JSON.stringify(r.body?.data || {}).includes('answer_key'));
  expect('F-STU-A02 detail tugas tidak ada', await siswa('GET', '/student/assignments/999999'), [404]);
  const g2classes = await guru2('GET', '/teacher/classes');
  const g2classID = g2classes.body?.data?.items?.[0]?.id;
  const g2assign = await guru2('POST', '/teacher/assignments', { json: {
    class_id: g2classID, title: `Tugas Kelas B ${stamp}`, due_at: future, paste_high: 70, paste_medium: 30,
    questions: [{ order_no: 1, type: 'essay', prompt: 'Soal kelas B.', weight: 100 }],
  } });
  const otherAssignmentID = g2assign.body?.data?.id;
  expect('F-STU-A02 detail tugas kelas lain', await siswa('GET', `/student/assignments/${otherAssignmentID}`), [403, 404]);

  expect('F-STU-A03 start tanpa consent', await siswa('POST', `/student/assignments/${ids.assignmentID}/start`, { json: { consent: false } }), [400, 403]);
  const started = expect('F-STU-A03 start dengan consent', await siswa('POST', `/student/assignments/${ids.assignmentID}/start`, { json: { consent: true } }), [200, 201]);
  ids.submissionID = started.body?.data?.submission_id;
  ids.startedQuestions = started.body?.data?.questions || [];
  const started2 = await siswa('POST', `/student/assignments/${ids.assignmentID}/start`, { json: { consent: true } });
  rec(started2.body?.data?.submission_id === ids.submissionID ? 'PASS' : 'FAIL', 'F-STU-A03 start ulang memakai submission sama', `first=${ids.submissionID} second=${started2.body?.data?.submission_id} status=${started2.status}`);

  const ws = expect('F-STU-W01 workspace', await siswa('GET', `/student/submissions/${ids.submissionID}/workspace`), [200], r => Array.isArray(r.body?.data?.questions));
  expect('F-STU-W01 workspace submission orang lain', await api('GET', `/student/submissions/${ids.submissionID}/workspace`, { token: ids.students[0].token }), [403, 404]);
  expect('F-STU-W02 detail submission sendiri', await siswa('GET', `/student/submissions/${ids.submissionID}`), [200]);
  expect('F-STU-W02 detail submission orang lain', await api('GET', `/student/submissions/${ids.submissionID}`, { token: ids.students[0].token }), [403, 404]);

  const answers = ws.body?.data?.questions || [];
  ids.answerIDs = answers.map(a => a.answer_id);
  if (answers[0]) {
    expect('F-STU-W03 autosave jawaban', await siswa('PUT', `/student/answers/${answers[0].answer_id}`, { json: { content: 'Jawaban audit essay.' } }), [200]);
    expect('F-STU-W03 autosave tanpa field content', await siswa('PUT', `/student/answers/${answers[0].answer_id}`, { json: {} }), [400]);
    expect('F-STU-W03 autosave jawaban kosong diperbolehkan', await siswa('PUT', `/student/answers/${answers[0].answer_id}`, { json: { content: '' } }), [200]);
    expect('F-STU-W03 autosave jawaban siswa lain', await api('PUT', `/student/answers/${answers[0].answer_id}`, { token: ids.students[0].token, json: { content: 'x' } }), [403, 404]);
    expect('F-STU-W03 autosave answer id tidak ada', await siswa('PUT', '/student/answers/999999', { json: { content: 'x' } }), [403, 404]);
  }

  // events
  const ev = (events) => siswa('POST', `/student/submissions/${ids.submissionID}/events`, { json: { events } });
  expect('F-STU-W04 events batch kosong', await ev([]), [400]);
  expect('F-STU-W04 events 201 item', await ev(Array.from({ length: 201 }, (_, i) => ({ seq: i + 1, type: 'type', client_offset_ms: i, payload: {} }))), [400, 413]);
  expect('F-STU-W04 events seq duplikat', await ev([{ seq: 1, type: 'type', client_offset_ms: 1 }, { seq: 1, type: 'type', client_offset_ms: 2 }]), [400, 409]);
  expect('F-STU-W04 events tipe invalid', await ev([{ seq: 1, type: 'ngawur', client_offset_ms: 1 }]), [400]);
  expect('F-STU-W04 events offset negatif', await ev([{ seq: 1, type: 'type', client_offset_ms: -1 }]), [400]);
  expect('F-STU-W04 events payload >64KB', await ev([{ seq: 1, type: 'type', client_offset_ms: 1, payload: { text: 'x'.repeat(70000) } }]), [400, 413]);
  expect('F-STU-W04 events payload bukan objek', await ev([{ seq: 1, type: 'type', client_offset_ms: 1, payload: [1, 2, 3] }]), [400]);
  const evOK = expect('F-STU-W04 events batch valid', await ev([
    { seq: 1, type: 'session_start', client_offset_ms: 0, payload: {} },
    { seq: 2, type: 'type', answer_id: answers[0]?.answer_id, client_offset_ms: 500, payload: { chars: 5 } },
    { seq: 3, type: 'paste', answer_id: answers[0]?.answer_id, client_offset_ms: 900, payload: { text_length: 10 } },
  ]), [200, 201]);
  const dup = await ev([{ seq: 1, type: 'type', client_offset_ms: 1, payload: {} }]);
  rec(dup.status === 200 && dup.body?.data?.skipped === 1 ? 'PASS' : 'FAIL', 'F-STU-W04 events retry seq duplikat idempoten', `status=${dup.status} accepted=${dup.body?.data?.accepted} skipped=${dup.body?.data?.skipped}`);
  await ev([{ seq: 10, type: 'type', client_offset_ms: 10, payload: {} }]);
  expect('F-STU-W04 events seq melompat mundur', await ev([{ seq: 5, type: 'type', client_offset_ms: 5, payload: {} }]), [400, 409]);
  expect('F-STU-W04 events submission orang lain', await api('POST', `/student/submissions/${ids.submissionID}/events`, { token: ids.students[0].token, json: { events: [{ seq: 1, type: 'type', client_offset_ms: 1, payload: {} }] } }), [403, 404]);

  // ---------- F-TCH-M / G / E ----------
  const subs = expect('F-TCH-M01 daftar pengerjaan', await guru('GET', `/teacher/assignments/${ids.assignmentID}/submissions`), [200], r => Array.isArray(r.body?.data?.items));
  expect('F-TCH-M01 daftar pengerjaan guru lain', await guru2('GET', `/teacher/assignments/${ids.assignmentID}/submissions`), [403, 404]);
  expect('F-TCH-M01 filter status invalid', await guru('GET', `/teacher/assignments/${ids.assignmentID}/submissions?status=ngawur`), [400]);
  expect('F-TCH-M02 detail pengerjaan', await guru('GET', `/teacher/submissions/${ids.submissionID}`), [200]);
  expect('F-TCH-M02 detail pengerjaan guru lain', await guru2('GET', `/teacher/submissions/${ids.submissionID}`), [403, 404]);
  expect('F-TCH-M03 replay', await guru('GET', `/teacher/submissions/${ids.submissionID}/replay`), [200]);
  expect('F-TCH-M04 timeline', await guru('GET', `/teacher/submissions/${ids.submissionID}/timeline`), [200]);
  expect('F-TCH-M04 timeline guru lain', await guru2('GET', `/teacher/submissions/${ids.submissionID}/timeline`), [403, 404]);

  // submit dulu sebelum grading
  const beforeSubmit = await guru('PUT', `/teacher/submissions/${ids.submissionID}/grade`, { json: { answers: [{ answer_id: answers[0]?.answer_id, score: 10 }] } });
  expect('F-TCH-G01 nilai sebelum submit ditolak', beforeSubmit, [409]);
  const sub = expect('F-STU-A04 submit pengerjaan', await siswa('POST', `/student/submissions/${ids.submissionID}/submit`), [200]);
  expect('F-STU-A04 submit ulang', await siswa('POST', `/student/submissions/${ids.submissionID}/submit`), [409]);
  expect('F-STU-A04 submit submission orang lain', await api('POST', `/student/submissions/${ids.submissionID}/submit`, { token: ids.students[0].token }), [403, 404]);
  const res = expect('F-STU-A05 hasil pengerjaan', await siswa('GET', `/student/submissions/${ids.submissionID}/result`), [200], r => Array.isArray(r.body?.data?.answers));
  expect('F-STU-A05 hasil siswa lain', await api('GET', `/student/submissions/${ids.submissionID}/result`, { token: ids.students[0].token }), [403, 404]);
  expect('F-STU-W03 autosave setelah submit ditolak', await siswa('PUT', `/student/answers/${answers[0]?.answer_id}`, { json: { content: 'setelah submit' } }), [400, 403, 409]);
  expect('F-STU-A03 start tugas yang sudah disubmit', await siswa('POST', `/student/assignments/${ids.assignmentID}/start`, { json: { consent: true } }), [400, 409]);
  expect('F-STU-W01 workspace setelah submit (baca-saja)', await siswa('GET', `/student/submissions/${ids.submissionID}/workspace`), [200, 400, 403, 409]);

  const ag = await guru('POST', `/teacher/submissions/${ids.submissionID}/auto-grade`);
  expect('F-TCH-G02 auto-grade setelah submit', ag, [200]);

  const gradeBad = await guru('PUT', `/teacher/submissions/${ids.submissionID}/grade`, { json: { answers: [{ answer_id: answers[0]?.answer_id, score: 999 }] } });
  expect('F-TCH-G01 skor melebihi bobot', gradeBad, [400]);
  expect('F-TCH-G01 skor negatif', await guru('PUT', `/teacher/submissions/${ids.submissionID}/grade`, { json: { answers: [{ answer_id: answers[0]?.answer_id, score: -1 }] } }), [400]);
  expect('F-TCH-G01 answers kosong', await guru('PUT', `/teacher/submissions/${ids.submissionID}/grade`, { json: { answers: [] } }), [400]);
  expect('F-TCH-G01 answer duplikat', await guru('PUT', `/teacher/submissions/${ids.submissionID}/grade`, { json: { answers: [
    { answer_id: answers[0]?.answer_id, score: 5 }, { answer_id: answers[0]?.answer_id, score: 6 }] } }), [400]);
  expect('F-TCH-G01 answer bukan milik submission', await guru('PUT', `/teacher/submissions/${ids.submissionID}/grade`, { json: { answers: [{ answer_id: 999999, score: 5 }] } }), [400]);
  expect('F-TCH-G01 nilai guru lain', await guru2('PUT', `/teacher/submissions/${ids.submissionID}/grade`, { json: { answers: [{ answer_id: answers[0]?.answer_id, score: 5 }] } }), [403, 404]);
  const gradeOK = await guru('PUT', `/teacher/submissions/${ids.submissionID}/grade`, { json: { answers: answers.map((a, i) => ({ answer_id: a.answer_id, score: i === 0 ? 20 : 0 })), general_feedback: 'Audit feedback' } });
  expect('F-TCH-G01 nilai manual valid', gradeOK, [200]);
  expect('F-TCH-G01 nilai ulang setelah dinilai', await guru('PUT', `/teacher/submissions/${ids.submissionID}/grade`, { json: { answers: [{ answer_id: answers[0]?.answer_id, score: 10 }] } }), [200, 409]);

  const csvRes = await guru('GET', `/teacher/assignments/${ids.assignmentID}/export.csv`);
  rec(csvRes.status === 200 && /text\/csv/.test(csvRes.headers.get('content-type') || '') ? 'PASS' : 'FAIL', 'F-TCH-E01 ekspor CSV', `status=${csvRes.status} ct=${csvRes.headers.get('content-type')} bytes=${csvRes.text.length}`);
  expect('F-TCH-E01 ekspor tugas guru lain', await guru2('GET', `/teacher/assignments/${ids.assignmentID}/export.csv`), [403, 404]);

  // similarity
  expect('F-TCH-SIM01 daftar kemiripan', await guru('GET', `/teacher/assignments/${ids.assignmentID}/similarities`), [200]);
  expect('F-TCH-SIM01 kemiripan guru lain', await guru2('GET', `/teacher/assignments/${ids.assignmentID}/similarities`), [403, 404]);

  // ---------- AI features ----------
  // AI belum dikonfigurasi -> harus gagal terkontrol, bukan 500
  const ansID = answers[0]?.answer_id;
  expect('F-TCH-REF01 daftar referensi AI', await guru('GET', `/teacher/assignments/${ids.assignmentID}/ai-references`), [200]);
  expect('F-TCH-REF02 regenerasi tanpa AI terkonfigurasi', await guru('POST', `/teacher/questions/${answers[0]?.question_id}/ai-references`), [400, 404]);
  expect('F-TCH-REF02 soal tidak ada', await guru('POST', '/teacher/questions/999999/ai-references'), [400, 404]);
  expect('F-TCH-SUG01 saran nilai tanpa AI terkonfigurasi', await guru('POST', `/teacher/submissions/${ids.submissionID}/ai-suggestion`), [400]);
  expect('F-TCH-SUG01 saran nilai submission guru lain', await guru2('POST', `/teacher/submissions/${ids.submissionID}/ai-suggestion`), [400, 403, 404]);
  if (ansID) {
    const summ = await guru('POST', `/teacher/answers/${ansID}/summary`);
    expect('F-TCH-SUM01 ringkasan proses (fallback)', summ, [200, 201]);
    expect('F-TCH-SUM02 baca ringkasan', await guru('GET', `/teacher/answers/${ansID}/summary`), [200, 404]);
    expect('F-TCH-SUM02 ringkasan answer tidak ada', await guru('GET', '/teacher/answers/999999/summary'), [404]);
    expect('F-TCH-EXP01 penjelasan AI jawaban essay (tipe tak didukung)', await guru('POST', `/teacher/answers/${ansID}/ai-explanation`), [400]);
    const codeAns = answers.find(a => a.type === 'code');
    if (codeAns) {
      expect('F-TCH-EXP01 penjelasan jawaban kode kosong', await guru('POST', `/teacher/answers/${codeAns.answer_id}/ai-explanation`), [400]);
    }
    expect('F-TCH-EXP01 penjelasan answer tidak ada', await guru('POST', '/teacher/answers/999999/ai-explanation'), [404]);
    expect('F-TCH-MIS01 miskonsepsi soal short (jawaban kurang)', await guru('POST', `/teacher/assignments/${ids.assignmentID}/questions/${answers[0]?.question_id}/misconception-summary`), [400, 404, 409]);
  }

  // close assignment + efek ke siswa
  expect('F-TCH-A08 tutup tugas', await guru('POST', `/teacher/assignments/${ids.assignmentID}/close`), [200]);
  expect('F-TCH-A08 tutup ulang', await guru('POST', `/teacher/assignments/${ids.assignmentID}/close`), [400]);
  expect('F-TCH-A08 tutup oleh guru lain', await guru2('POST', `/teacher/assignments/${ids.assignmentID}/close`), [403, 404]);
  expect('F-STU-A03 start tugas closed', await api('POST', `/student/assignments/${ids.assignmentID}/start`, { token: ids.students[1].token, json: { consent: true } }), [400, 403, 409]);

  // delete assignment (yang belum punya submission) + guru lain
  const del = await guru('POST', '/teacher/assignments', { json: assignBody({ title: `Tugas Hapus ${stamp}` }) });
  const delID = del.body?.data?.id;
  expect('F-TCH-A06 hapus oleh guru lain', await guru2('DELETE', `/teacher/assignments/${delID}`), [403, 404]);
  expect('F-TCH-A06 hapus tugas', await guru('DELETE', `/teacher/assignments/${delID}`), [200]);
  expect('F-TCH-A06 hapus tugas dengan submission', await guru('DELETE', `/teacher/assignments/${ids.assignmentID}`), [400, 403, 409]);

  // ---------- change password ----------
  expect('F-AUTH-03 ganti password lama salah', await api('POST', '/auth/change-password', { token: ids.tmpToken, json: { old_password: 'salah', new_password: 'Baru12345!', new_password_confirmation: 'Baru12345!' } }), [400, 401]);
  expect('F-AUTH-03 ganti password baru terlalu pendek', await api('POST', '/auth/change-password', { token: ids.tmpToken, json: { old_password: ids.tmpTempPw, new_password: '123', new_password_confirmation: '123' } }), [400]);
  expect('F-AUTH-03 konfirmasi tidak cocok', await api('POST', '/auth/change-password', { token: ids.tmpToken, json: { old_password: ids.tmpTempPw, new_password: 'Baru12345!', new_password_confirmation: 'Lain12345!' } }), [400]);
  const chg = await api('POST', '/auth/change-password', { token: ids.tmpToken, json: { old_password: ids.tmpTempPw, new_password: 'Baru12345!', new_password_confirmation: 'Baru12345!' } });
  expect('F-AUTH-03 ganti password valid', chg, [200]);
  expect('F-AUTH-04 token lama gugur setelah ganti password', await api('GET', '/auth/me', { token: ids.tmpToken }), [401]);
  expect('F-AUTH-03 login dengan password baru', (await login(ids.tmpEmail, 'Baru12345!')).r, [200]);

  // legacy protected routes
  expect('X-LEG-01 protected/profile', await api('GET', '/protected/profile', { token: ids.admin }), [200]);
  expect('X-LEG-02 protected/admin/dashboard sebagai admin', await admin('GET', '/protected/admin/dashboard'), [200]);
  expect('X-LEG-03 protected/teacher/dashboard sebagai admin', await admin('GET', '/protected/teacher/dashboard'), [403]);
  expect('X-LEG-04 protected/student/dashboard sebagai siswa', await siswa('GET', '/protected/student/dashboard'), [200]);

  console.log(`\n=== RINGKASAN: PASS=${pass} FAIL=${fail} TOTAL=${pass + fail} ===`);
}

main().catch(e => { console.error('FATAL', e); process.exit(1); });
