const BASE = 'http://127.0.0.1:8090/api/v1';
let pass = 0, fail = 0;
function rec(ok, n, d) { console.log(`${ok ? 'PASS' : 'FAIL'} | ${n} | ${d}`); ok ? pass++ : fail++; }
async function api(m, p, opt = {}) {
  const headers = {};
  if (opt.token) headers.Authorization = 'Bearer ' + opt.token;
  let body;
  if (opt.json !== undefined) { headers['Content-Type'] = 'application/json'; body = JSON.stringify(opt.json); }
  const res = await fetch(BASE + p, { method: m, headers, body });
  const text = await res.text();
  let b = null; try { b = JSON.parse(text); } catch {}
  return { status: res.status, body: b, text };
}
const login = async (e, p) => (await api('POST', '/auth/login', { json: { email: e, password: p } })).body?.data?.token;
const stamp = Date.now();

const guru = await login('guru@learntrace.test', 'Guru123!');
const s1 = await login('siswa@learntrace.test', 'Siswa123!');
const s2 = await login('siswa2@learntrace.test', 'Siswa123!');
const cls = (await api('GET', '/teacher/classes', { token: guru })).body?.data?.items?.[0]?.id;
const future = new Date(Date.now() + 3 * 864e5).toISOString();
const mk = await api('POST', '/teacher/assignments', { token: guru, json: {
  class_id: cls, title: `AI ${stamp}`, due_at: future,
  questions: [
    { order_no: 1, type: 'code', prompt: 'Tulis fungsi python yang mengembalikan 1.', language: 'python', weight: 50 },
    { order_no: 2, type: 'essay', prompt: 'Jelaskan fungsi.', weight: 50 },
  ],
} });
const aid = mk.body?.data?.id;
await api('POST', `/teacher/assignments/${aid}/publish`, { token: guru });
const detail = await api('GET', `/teacher/assignments/${aid}`, { token: guru });
const qs = detail.body?.data?.questions || [];

async function submitStudent(token, code, essay) {
  const st = await api('POST', `/student/assignments/${aid}/start`, { token, json: { consent: true } });
  const sid = st.body?.data?.submission_id;
  if (!sid) throw new Error(`start gagal status=${st.status} body=${st.text.slice(0, 200)}`);
  const ws = (await api('GET', `/student/submissions/${sid}/workspace`, { token })).body?.data?.questions || [];
  await api('PUT', `/student/answers/${ws[0].answer_id}`, { token, json: { content: code } });
  await api('PUT', `/student/answers/${ws[1].answer_id}`, { token, json: { content: essay } });
  await api('POST', `/student/submissions/${sid}/events`, { token, json: { events: [
    { seq: 1, type: 'session_start', client_offset_ms: 0, payload: {} },
    { seq: 2, type: 'paste', answer_id: ws[0].answer_id, client_offset_ms: 500, payload: { text_length: code.length, text: code } },
    { seq: 3, type: 'paste', answer_id: ws[1].answer_id, client_offset_ms: 900, payload: { text_length: essay.length, text: essay } },
  ] } });
  const sub = await api('POST', `/student/submissions/${sid}/submit`, { token });
  return { sid, ws, sub };
}
const code = 'def satu():\n    return 1\n';
const essay = 'Fungsi ini mengembalikan angka satu ketika dipanggil oleh program.';
const a = await submitStudent(s1, code, essay);
const b = await submitStudent(s2, code, essay);
rec(a.sub.status === 200 && b.sub.status === 200, 'AI setup dua submission', `s1=${a.sub.status} s2=${b.sub.status}`);
async function createStudent(tag) {
  const admin = await login('admin@learntrace.test', 'Admin123!');
  const email = `aimis${tag}${stamp}@learntrace.test`;
  const created = await api('POST', '/admin/users', { token: admin, json: { name: `AI Mis ${tag}`, email, password: 'Audit123!', role: 'student', class_id: cls } });
  return { email, token: await login(email, 'Audit123!'), status: created.status };
}
const u3 = await createStudent('a');
const u4 = await createStudent('b');
const u5 = await createStudent('c');
const c = await submitStudent(u3.token, code, essay);
const d = await submitStudent(u4.token, code, essay);
const e = await submitStudent(u5.token, '', 'Jawaban kosong kode.');
rec(c.sub.status === 200 && d.sub.status === 200 && e.sub.status === 200, 'AI setup total lima submission', `users=${u3.status}/${u4.status}/${u5.status} subs=${c.sub.status}/${d.sub.status}/${e.sub.status}`);
const emptyCodeExplain = await api('POST', `/teacher/answers/${e.ws[0].answer_id}/ai-explanation`, { token: guru });
rec(emptyCodeExplain.status === 400 && emptyCodeExplain.body?.error === 'CONTENT_EMPTY', 'AI explanation menolak jawaban kosong', `status=${emptyCodeExplain.status} error=${emptyCodeExplain.body?.error}`);

const codeAnswerID = a.ws[0].answer_id;
const essayAnswerID = a.ws[1].answer_id;

// explanation must be controlled when provider unreachable
const exp = await api('POST', `/teacher/answers/${codeAnswerID}/ai-explanation`, { token: guru });
rec([400, 502].includes(exp.status) && ['AI_NOT_CONFIGURED', 'AI_UNAVAILABLE', 'AI_TIMEOUT'].includes(exp.body?.error), 'AI explanation gagal terkontrol', `status=${exp.status} error=${exp.body?.error}`);
rec(exp.status !== 500, 'AI explanation bukan 500', `status=${exp.status}`);

// summary fallback (no provider) harus 200 dengan narasi
const sum = await api('POST', `/teacher/answers/${essayAnswerID}/summary`, { token: guru });
const sumData = sum.body?.data || {};
const sumText = JSON.stringify(sumData);
rec([200, 201].includes(sum.status), 'AI summary fallback tersedia', `status=${sum.status} provider=${sumData.provider || sumData.source || '?'}`);
rec(sumText.length > 100 && /tempel|paste|aktivitas|proses/i.test(sumText), 'AI summary fallback memuat narasi proses', `len=${sumText.length} text=${sumText.slice(0, 400)}`);
const sumGet = await api('GET', `/teacher/answers/${essayAnswerID}/summary`, { token: guru });
rec(sumGet.status === 200, 'AI summary dapat dibaca ulang', `status=${sumGet.status}`);

// suggestion must be controlled
const sug = await api('POST', `/teacher/submissions/${a.sid}/ai-suggestion`, { token: guru });
rec([400, 502].includes(sug.status) && ['AI_NOT_CONFIGURED', 'AI_UNAVAILABLE', 'AI_TIMEOUT'].includes(sug.body?.error), 'AI suggestion gagal terkontrol', `status=${sug.status} error=${sug.body?.error}`);
rec(sug.status !== 500, 'AI suggestion bukan 500', `status=${sug.status}`);

// references list: publish may have attempted generation; must not 500
const refs = await api('GET', `/teacher/assignments/${aid}/ai-references`, { token: guru });
rec(refs.status === 200, 'AI reference list tetap dapat dibaca', `status=${refs.status} count=${(refs.body?.data?.items || []).length}`);
const regen = await api('POST', `/teacher/questions/${qs[0]?.id}/ai-references`, { token: guru });
const regenOK = regen.status === 200 ? (regen.body?.data?.references || []).every(r => r.status === 'failed') : [400, 502].includes(regen.status);
rec(regenOK, 'AI reference regenerate gagal terkontrol', `status=${regen.status} error=${regen.body?.error} statuses=${JSON.stringify((regen.body?.data?.references || []).map(r => r.status))}`);

// misconception: enough answers (2) but provider absent
const mis = await api('POST', `/teacher/assignments/${aid}/questions/${qs[1]?.id}/misconception-summary`, { token: guru });
rec([400, 409, 502].includes(mis.status), 'AI misconception gagal terkontrol', `status=${mis.status} error=${mis.body?.error}`);
rec(mis.status !== 500, 'AI misconception bukan 500', `status=${mis.status}`);

// short question not supported for misconception
const shortQ = (detail.body?.data?.questions || []).find(q => q.type === 'short');
if (shortQ) {
  const misShort = await api('POST', `/teacher/assignments/${aid}/questions/${shortQ.id}/misconception-summary`, { token: guru });
  rec(misShort.status === 400, 'AI misconception menolak tipe short', `status=${misShort.status}`);
}

console.log(`\n=== RINGKASAN AI: PASS=${pass} FAIL=${fail} TOTAL=${pass + fail} ===`);
