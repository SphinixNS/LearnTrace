// Skenario audit mendalam — 2026-11-17
const BASE = 'http://127.0.0.1:8090/api/v1';
let pass = 0, fail = 0;
function rec(s, n, d) { const v = s ? 'PASS' : 'FAIL'; console.log(`${v} | ${n} | ${d}`); v === 'PASS' ? pass++ : fail++; }
async function api(method, path, opt = {}) {
  const headers = {};
  if (opt.token) headers.Authorization = 'Bearer ' + opt.token;
  let body;
  if (opt.json !== undefined) { headers['Content-Type'] = 'application/json'; body = JSON.stringify(opt.json); }
  const res = await fetch(BASE + path, { method, headers, body });
  const text = await res.text();
  let b = null; try { b = JSON.parse(text); } catch {}
  return { status: res.status, body: b, text, headers: res.headers };
}
async function login(email, password) {
  const r = await api('POST', '/auth/login', { json: { email, password } });
  return r.body?.data?.token;
}
const stamp = Date.now();

async function main() {
  const admin = await login('admin@learntrace.test', 'Admin123!');
  const guru = await login('guru@learntrace.test', 'Guru123!');
  const guru2 = await login('guru2@learntrace.test', 'Guru123!');
  const s1 = await login('siswa@learntrace.test', 'Siswa123!');
  const s2 = await login('siswa2@learntrace.test', 'Siswa123!');
  const s3 = await login('siswa3@learntrace.test', 'Siswa123!');

  // assignment 1 short question, weight 100
  const cls = (await api('GET', '/teacher/classes', { token: guru })).body?.data?.items?.[0]?.id;
  const future = new Date(Date.now() + 3 * 864e5).toISOString();
  const mk = await api('POST', '/teacher/assignments', { token: guru, json: {
    class_id: cls, title: `Deep ${stamp}`, due_at: future, paste_high: 70, paste_medium: 30,
    questions: [
      { order_no: 1, type: 'short', prompt: 'Tipe angka bulat?', answer_key: 'integer', alt_keywords: ['int'], weight: 60 },
      { order_no: 2, type: 'essay', prompt: 'Jelaskan singkat.', weight: 40 },
    ],
  } });
  const aid = mk.body?.data?.id;
  rec(mk.status === 201 ? 'PASS' : 'FAIL', 'setup buat tugas', `status=${mk.status} id=${aid}`);
  const pub = await api('POST', `/teacher/assignments/${aid}/publish`, { token: guru });
  rec(pub.status === 200 ? 'PASS' : 'FAIL', 'setup publish', `status=${pub.status}`);

  async function runStudent(token, content1, content2) {
    const st = await api('POST', `/student/assignments/${aid}/start`, { token, json: { consent: true } });
    const sid = st.body?.data?.submission_id;
    const ws = await api('GET', `/student/submissions/${sid}/workspace`, { token });
    const qs = ws.body?.data?.questions || [];
    await api('PUT', `/student/answers/${qs[0].answer_id}`, { token, json: { content: content1 } });
    await api('PUT', `/student/answers/${qs[1].answer_id}`, { token, json: { content: content2 } });
    // events: paste identik + type + tab switch
    await api('POST', `/student/submissions/${sid}/events`, { token, json: { events: [
      { seq: 1, type: 'session_start', client_offset_ms: 0, payload: {} },
      { seq: 2, type: 'type', answer_id: qs[1].answer_id, client_offset_ms: 1000, payload: { chars: content2.length } },
      { seq: 3, type: 'paste', answer_id: qs[0].answer_id, client_offset_ms: 2000, payload: { text_length: content1.length, text: content1 } },
      { seq: 4, type: 'tab_hidden', client_offset_ms: 3000, payload: {} },
      { seq: 5, type: 'paste', answer_id: qs[1].answer_id, client_offset_ms: 3500, payload: { text_length: content2.length, text: content2 } },
    ] } });
    const sub = await api('POST', `/student/submissions/${sid}/submit`, { token });
    return { sid, sub };
  }

  // identical short + essay for similarity
  const essayText = 'Variabel menyimpan nilai yang bisa berubah selama program berjalan.';
  const a = await runStudent(s1, 'integer', essayText);
  const b = await runStudent(s2, 'integer', essayText);
  rec(a.sub.status === 200 && b.sub.status === 200 ? 'PASS' : 'FAIL', 'dua siswa submit', `s1=${a.sub.status} s2=${b.sub.status}`);

  // similarity: explicit question_id filter maybe optional
  const sim = await api('GET', `/teacher/assignments/${aid}/similarities`, { token: guru });
  const simText = JSON.stringify(sim.body?.data || {});
  rec(sim.status === 200, 'SIM daftar kemiripan', `status=${sim.status}`);
  const item = (sim.body?.data?.items || [])[0] || {};
  const simOK = item.score >= 0.99 && item.level === 'tinggi' && item.paste_identical === true && (item.matched_parts || []).length > 0;
  rec(simOK, 'SIM jawaban identik terdeteksi', `score=${item.score} level=${item.level} paste_identical=${item.paste_identical} matched=${(item.matched_parts || []).length} body=${simText.slice(0, 420)}`);
  const simGuest = await api('GET', `/teacher/assignments/${aid}/similarities`, { token: guru2 });
  rec([403, 404].includes(simGuest.status) ? 'PASS' : 'FAIL', 'SIM guru lain ditolak', `status=${simGuest.status}`);

  // auto-grade correctness (short answer "integer" exact)
  const ag = await api('POST', `/teacher/submissions/${a.sid}/auto-grade`, { token: guru });
  const agData = ag.body?.data || {};
  const shortScore = (agData.answers || []).find(x => x.score === 60);
  rec(ag.status === 200 && shortScore ? 'PASS' : 'FAIL', 'GRADE auto jawaban singkat exact', `status=${ag.status} updated=${agData.updated_count} scores=${JSON.stringify((agData.answers || []).map(x => x.score))}`);

  // metrics in submission detail
  const det = await api('GET', `/teacher/submissions/${a.sid}`, { token: guru });
  const detText = JSON.stringify(det.body?.data || {});
  rec(det.status === 200, 'METRIK detail submission', `status=${det.status} keys=${Object.keys(det.body?.data || {}).join(',')}`);
  const hasMetrics = /paste/i.test(detText) && /(cpm|chars_per_minute|typing)/i.test(detText);
  rec(hasMetrics ? 'PASS' : 'FAIL', 'METRIK memuat indikator proses', `paste+cpm=${hasMetrics} body=${detText.slice(0, 600)}`);

  // replay / timeline
  const rep = await api('GET', `/teacher/submissions/${a.sid}/replay`, { token: guru });
  rec(rep.status === 200 && JSON.stringify(rep.body?.data || {}).includes('paste') ? 'PASS' : 'FAIL', 'REPLAY memuat event', `status=${rep.status} body=${JSON.stringify(rep.body?.data || {}).slice(0, 300)}`);
  const tl = await api('GET', `/teacher/submissions/${a.sid}/timeline`, { token: guru });
  rec(tl.status === 200, 'TIMELINE', `status=${tl.status}`);

  // concurrency: double start for s3 on fresh assignment
  const mk2 = await api('POST', '/teacher/assignments', { token: guru, json: {
    class_id: cls, title: `Race ${stamp}`, due_at: future,
    questions: [{ order_no: 1, type: 'essay', prompt: 'Race.', weight: 100 }],
  } });
  const aid2 = mk2.body?.data?.id;
  await api('POST', `/teacher/assignments/${aid2}/publish`, { token: guru });
  const [r1, r2] = await Promise.all([
    api('POST', `/student/assignments/${aid2}/start`, { token: s3, json: { consent: true } }),
    api('POST', `/student/assignments/${aid2}/start`, { token: s3, json: { consent: true } }),
  ]);
  const raceOK = r1.status < 500 && r2.status < 500 && (r1.body?.data?.submission_id === r2.body?.data?.submission_id || [r1.status, r2.status].sort().join(',') === '200,409');
  rec(raceOK ? 'PASS' : 'FAIL', 'CONCURRENCY double start', `s1=${r1.status}/${r1.body?.data?.submission_id} s2=${r2.status}/${r2.body?.data?.submission_id}`);

  // concurrency double submit
  const sid3 = r1.body?.data?.submission_id || r2.body?.data?.submission_id;
  if (sid3) {
    const [x1, x2] = await Promise.all([
      api('POST', `/student/submissions/${sid3}/submit`, { token: s3 }),
      api('POST', `/student/submissions/${sid3}/submit`, { token: s3 }),
    ]);
    const ok = [x1.status, x2.status].filter(x => x === 200).length === 1 && [x1.status, x2.status].every(x => x < 500);
    rec(ok ? 'PASS' : 'FAIL', 'CONCURRENCY double submit', `statuses=${x1.status},${x2.status}`);
  }

  // CSV formula injection: student name starts with =
  const evilEmail = `evil${stamp}@learntrace.test`;
  const evil = await api('POST', '/admin/users', { token: admin, json: {
    name: '=HYPERLINK("http://evil.test")', email: evilEmail, password: 'Audit123!', role: 'student',
    class_id: cls,
  } });
  rec(evil.status === 201 ? 'PASS' : 'FAIL', 'setup user nama formula', `status=${evil.status}`);
  // student answers a fresh assignment then submit
  const mk3 = await api('POST', '/teacher/assignments', { token: guru, json: {
    class_id: cls, title: `CSV ${stamp}`, due_at: future,
    questions: [{ order_no: 1, type: 'essay', prompt: 'CSV.', weight: 100 }],
  } });
  const aid3 = mk3.body?.data?.id;
  await api('POST', `/teacher/assignments/${aid3}/publish`, { token: guru });
  const evilToken = await login(evilEmail, 'Audit123!');
  const es = await api('POST', `/student/assignments/${aid3}/start`, { token: evilToken, json: { consent: true } });
  const esid = es.body?.data?.submission_id;
  await api('POST', `/student/submissions/${esid}/submit`, { token: evilToken });
  const grade = await api('PUT', `/teacher/submissions/${esid}/grade`, { token: guru, json: { answers: [], general_feedback: '=SUM(1,2)' } });
  rec([200, 400].includes(grade.status) ? 'PASS' : 'FAIL', 'setup nilai feedback formula', `status=${grade.status}`);
  const csv = await api('GET', `/teacher/assignments/${aid3}/export.csv`, { token: guru });
  const line = csv.text.split(/\r?\n/).find(l => l.includes('HYPERLINK')) || '';
  const safe = line.includes("'=") || line.includes('"=') || !line.includes('=HYPERLINK');
  rec(csv.status === 200 && safe ? 'PASS' : 'FAIL', 'CSV formula injection dinetralkan', `status=${csv.status} line=${line.slice(0, 200)}`);

  // settings API key masking
  const put = await api('PUT', '/admin/settings', { token: admin, json: {
    ai_base_url: 'https://example.test/v1', ai_api_key: 'sk-audit-secret-12345',
    ai_models: ['m1', 'm2', 'm3', 'm4', 'm5'], similarity_high: 90, similarity_medium: 80, paste_high: 70, paste_medium: 30,
  } });
  rec(put.status === 200 ? 'PASS' : 'FAIL', 'setup simpan API key uji', `status=${put.status}`);
  const get = await api('GET', '/admin/settings', { token: admin });
  const gt = JSON.stringify(get.body?.data || {});
  const leaked = gt.includes('sk-audit-secret-12345');
  rec(!leaked && get.body?.data?.ai_api_key_set === true ? 'PASS' : 'FAIL', 'SETTINGS API key tersamar', `leaked=${leaked} masked=${get.body?.data?.ai_api_key_masked} set=${get.body?.data?.ai_api_key_set}`);
  await api('PUT', '/admin/settings', { token: admin, json: {
    ai_base_url: '', ai_api_key: '', ai_models: [], similarity_high: 90, similarity_medium: 80, paste_high: 70, paste_medium: 30,
  } });

  // audit login success/failed
  await login('admin@learntrace.test', 'salah-total');
  const logs = await api('GET', '/admin/audit-logs?limit=100', { token: admin });
  const lt = JSON.stringify(logs.body?.data || {});
  rec(lt.includes('LOGIN_FAILED') && lt.includes('LOGIN_SUCCESS') ? 'PASS' : 'FAIL', 'AUDIT login sukses/gagal tercatat', `hasSuccess=${lt.includes('LOGIN_SUCCESS')} hasFailed=${lt.includes('LOGIN_FAILED')}`);
  const hasSecret = lt.includes('salah-total') || lt.includes('Admin123!') || lt.includes('Siswa123!');
  rec(!hasSecret ? 'PASS' : 'FAIL', 'AUDIT tidak memuat password', `hasSecret=${hasSecret}`);

  // audit mutation records exist for class/subject
  const actions = ['CLASS_CREATED', 'SUBJECT_CREATED', 'SETTINGS_UPDATED', 'USER_PASSWORD_RESET'];
  rec(actions.every(a => lt.includes(a)) ? 'PASS' : 'FAIL', 'AUDIT aksi mutasi tercatat', `${actions.map(a => `${a}=${lt.includes(a)}`).join(' ')}`);

  // logout behavior: no server-side logout route
  const logoutRes = await api('POST', '/auth/logout', { token: admin });
  rec([404, 405].includes(logoutRes.status) ? 'PASS' : 'FAIL', 'AUTH tidak ada route logout server', `status=${logoutRes.status} (sesuai desain token lokal)`);

  console.log(`\n=== RINGKASAN DEEP: PASS=${pass} FAIL=${fail} TOTAL=${pass + fail} ===`);
}
main().catch(e => { console.error('FATAL', e); process.exit(1); });
