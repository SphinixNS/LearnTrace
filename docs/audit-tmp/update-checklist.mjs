import fs from 'node:fs';

const file = '../AUDIT_CONTEXT.md';
const status = {
  'F-AUTH-01': 'PASS', 'F-AUTH-02': 'PASS', 'F-AUTH-03': 'PASS', 'F-AUTH-04': 'PASS', 'F-AUTH-05': 'PASS',
  'F-ADM-U01': 'PASS', 'F-ADM-U02': 'PASS', 'F-ADM-U03': 'PASS', 'F-ADM-U04': 'PASS', 'F-ADM-U05': 'PASS',
  'F-ADM-U06': 'PASS', 'F-ADM-U07': 'PASS', 'F-ADM-U08': 'PASS', 'F-ADM-U09': 'NOT_TESTED', 'F-ADM-U10': 'PASS', 'F-ADM-U11': 'PASS',
  'F-ADM-C01': 'PASS', 'F-ADM-C02': 'PASS', 'F-ADM-C03': 'PASS', 'F-ADM-C04': 'PASS', 'F-ADM-C05': 'PASS',
  'F-ADM-C06': 'PASS', 'F-ADM-C07': 'PASS', 'F-ADM-C08': 'PASS',
  'F-ADM-S01': 'PASS', 'F-ADM-S02': 'PASS', 'F-ADM-S03': 'PASS', 'F-ADM-S04': 'PASS', 'F-ADM-S05': 'PASS',
  'F-ADM-S06': 'PASS', 'F-ADM-S07': 'PASS', 'F-ADM-S08': 'PASS', 'F-ADM-S09': 'PASS',
  'F-ADM-SET01': 'PASS', 'F-ADM-SET02': 'FAIL', 'F-ADM-SET03': 'PASS',
  'F-ADM-A01': 'PASS', 'F-ADM-D01': 'PASS',
  'F-TCH-D01': 'PASS', 'F-TCH-C01': 'PASS', 'F-TCH-C02': 'PASS',
  'F-TCH-A01': 'PASS', 'F-TCH-A02': 'PASS', 'F-TCH-A03': 'PASS', 'F-TCH-A04': 'PASS', 'F-TCH-A05': 'PASS',
  'F-TCH-A06': 'PASS', 'F-TCH-A07': 'PASS', 'F-TCH-A08': 'PASS', 'F-TCH-A09': 'BLOCKED',
  'F-TCH-M01': 'PASS', 'F-TCH-M02': 'PASS', 'F-TCH-M03': 'PASS', 'F-TCH-M04': 'PASS',
  'F-TCH-G01': 'PASS', 'F-TCH-G02': 'PASS', 'F-TCH-G03': 'PASS',
  'F-TCH-E01': 'PASS',
  'F-TCH-SIM01': 'PASS', 'F-TCH-SIM02': 'PASS', 'F-TCH-SIM03': 'PASS', 'F-TCH-SIM04': 'PASS', 'F-TCH-SIM05': 'PASS',
  'F-TCH-SUM01': 'PASS', 'F-TCH-SUM02': 'PASS', 'F-TCH-SUM03': 'PASS', 'F-TCH-SUM04': 'PASS',
  'F-TCH-REF01': 'PASS', 'F-TCH-REF02': 'PASS', 'F-TCH-REF03': 'BLOCKED',
  'F-TCH-SUG01': 'BLOCKED', 'F-TCH-SUG02': 'NOT_TESTED', 'F-TCH-SUG03': 'NOT_TESTED',
  'F-TCH-EXP01': 'BLOCKED', 'F-TCH-EXP02': 'PASS', 'F-TCH-EXP03': 'NOT_TESTED',
  'F-TCH-MIS01': 'BLOCKED', 'F-TCH-MIS02': 'PASS', 'F-TCH-MIS03': 'NOT_TESTED',
  'F-STU-D01': 'PASS', 'F-STU-A01': 'PASS', 'F-STU-A02': 'PASS', 'F-STU-A03': 'PASS', 'F-STU-A04': 'PASS',
  'F-STU-A05': 'PASS', 'F-STU-W01': 'PASS', 'F-STU-W02': 'PASS', 'F-STU-W03': 'PASS', 'F-STU-W04': 'PASS',
  'X-LEG-01': 'PASS', 'X-LEG-02': 'PASS', 'X-LEG-03': 'PASS', 'X-LEG-04': 'PASS',
  'F-AN-01': 'PASS', 'F-AN-02': 'PASS', 'F-AN-03': 'PASS', 'F-AN-04': 'PASS',
  'F-AN-05': 'PASS', 'F-AN-06': 'PASS', 'F-AN-07': 'PASS', 'F-AN-08': 'PASS',
  'F-SEED-01': 'PASS', 'F-SEED-02': 'PASS', 'F-SEED-03': 'PASS', 'F-SEED-04': 'PASS',
  'F-FE-01': 'PASS', 'F-FE-02': 'PASS', 'F-FE-03': 'PASS', 'F-FE-04': 'PASS', 'F-FE-05': 'PASS',
  'F-FE-06': 'NOT_TESTED', 'F-FE-07': 'NOT_TESTED', 'F-FE-08': 'PASS', 'F-FE-09': 'PASS',
  'F-FE-10': 'PASS', 'F-FE-11': 'NOT_TESTED', 'F-FE-12': 'PASS', 'F-FE-13': 'PASS', 'F-FE-14': 'PASS',
  'F-FE-15': 'PASS', 'F-FE-16': 'PASS', 'F-FE-17': 'PASS', 'F-FE-18': 'PASS', 'F-FE-20': 'PASS',
  'F-FE-21': 'PASS', 'F-FE-23': 'PASS', 'F-FE-24': 'PASS', 'F-FE-25': 'PASS', 'F-FE-26': 'PASS',
  'F-FE-27': 'PASS', 'F-FE-28': 'PASS', 'F-FE-29': 'PASS',
};
const notes = {
  'F-ADM-U09': 'Belum diuji perubahan mapel yang berhasil: pratinjau guru seed can_change=false karena tidak ada guru pengganti.',
  'F-ADM-SET02': 'FAIL: konfigurasi AI tidak bisa dikosongkan/dinonaktifkan; lihat BUG-005.',
  'F-TCH-A09': 'BLOCKED: provider AI nyata tidak dipanggil. Publish tetap sukses dan referensi tercatat failed saat provider tak terjangkau.',
  'F-TCH-SIM04': 'Cache terbaca pada respons; invalidasi saat jawaban berubah tidak dapat diuji karena jawaban terkunci setelah submit.',
  'F-TCH-SUM01': 'PASS untuk fallback templat; panggilan model AI nyata BLOCKED (provider tidak tersedia).',
  'F-TCH-REF02': 'PASS: tanpa provider, respons 200 dengan status failed per model.',
  'F-TCH-REF03': 'BLOCKED: pembuatan referensi oleh model AI nyata tidak dijalankan.',
  'F-TCH-SUG01': 'BLOCKED: AI nyata tidak dipanggil; jalur gagal terkontrol 502 AI_UNAVAILABLE diverifikasi.',
  'F-TCH-EXP01': 'BLOCKED: AI nyata tidak dipanggil; jalur gagal terkontrol 502 dan CONTENT_EMPTY diverifikasi.',
  'F-TCH-MIS01': 'BLOCKED: AI nyata tidak dipanggil; 409 TOO_FEW_ANSWERS dan 502 AI_UNAVAILABLE diverifikasi.',
  'F-FE-02': 'Gate redirect dan API ganti password diuji; submit form di browser tidak diklik.',
  'F-FE-06': 'Halaman baca-saja terkirim tidak dibuka di browser.',
  'F-FE-07': 'Halaman baca-saja ditutup tidak dibuka di browser.',
  'F-FE-11': 'Halaman sukses submit tidak dibuka di browser.',
  'F-FE-27': 'PASS dengan catatan BUG-006 pada label ambang tempel.',
  'F-AUTH-01': 'Pass; rate limit login tidak ada (lihat BUG-008).',
  'F-STU-W01': 'Workspace tetap 200 setelah submit (dipakai sebagai baca-saja).',
  'F-TCH-A03': 'Draft dengan tenggat lampau boleh dibuat; publish menolak DEADLINE_IN_PAST.',
  'F-TCH-G03': 'Diuji lewat go test ./internal/grading (exact, alt keyword, kapitalisasi/whitespace, kosong).',
  'F-AN-01': 'Diuji lewat go test ./internal/analytics dan respons detail submission.',
  'F-SEED-01': 'Seed dijalankan dua kali pada DB audit; blok demo dilewati pada run kedua.',
};

const lines = fs.readFileSync(file, 'utf8').split(/\r?\n/);
const counts = {};
let changed = 0;
const out = lines.map(line => {
  if (!line.startsWith('| F-') && !line.startsWith('| X-')) return line;
  const cells = line.split('|');
  const id = (cells[1] || '').trim();
  const st = status[id];
  if (!st) return line;
  counts[st] = (counts[st] || 0) + 1;
  let statusIdx = -1;
  for (let i = 0; i < cells.length; i++) {
    if (cells[i].trim() === '`UNVERIFIED`') { statusIdx = i; break; }
  }
  if (statusIdx === -1) return line;
  cells[statusIdx] = ' `' + st + '` ';
  const note = notes[id];
  if (note && cells.length >= 3) {
    const catIdx = cells.length - 2;
    const existing = cells[catIdx].trim();
    cells[catIdx] = ' ' + (existing ? existing + ' ' : '') + note + ' ';
  }
  changed++;
  return cells.join('|');
});
fs.writeFileSync(file, out.join('\n'));
console.log('rows updated:', changed, 'counts:', counts);
