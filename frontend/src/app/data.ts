import type { QuestionKind, Role, Status } from './types'

// Data contoh (hardcode) yang dipakai seluruh halaman slicing design.
export const assignmentTitle =
  'Kuis Tertulis 1: Algoritma dan Basis Data'

export const indicatorNote =
  'Dibuat otomatis dari log. Bukan bukti kesalahan akademik. Keputusan ada pada guru.'

export const questions: {
  kind: QuestionKind
  prompt: string
  weight: number
  language?: string
}[] = [
  {
    kind: 'Essay',
    prompt:
      'Jelaskan perbedaan array dan linked list serta kapan masing-masing lebih tepat dipakai.',
    weight: 30,
  },
  {
    kind: 'Kode',
    language: 'Python',
    prompt:
      'Tulis fungsi yang mengembalikan jumlah bilangan genap dalam sebuah list.',
    weight: 30,
  },
  {
    kind: 'Query',
    language: 'SQL',
    prompt:
      'Tampilkan nama siswa dan rata-rata nilai tiap siswa dari tabel nilai, urut dari tertinggi.',
    weight: 25,
  },
  {
    kind: 'Jawaban Singkat',
    prompt: 'Apa kompleksitas waktu pencarian biner?',
    weight: 15,
  },
]

export const starterAnswers = [
  'Array menyimpan elemen secara berurutan di memori sehingga akses berdasarkan indeks cepat. Linked list menyimpan elemen sebagai node yang saling terhubung, sehingga penambahan atau penghapusan elemen lebih fleksibel. Array tepat untuk data berukuran relatif tetap dan sering diakses lewat indeks, sedangkan linked list tepat ketika ukuran data sering berubah.',
  'def hitung_genap(angka):\n    return sum(1 for nilai in angka if nilai % 2 == 0)',
  'SELECT s.nama, AVG(n.nilai) AS rata_rata\nFROM siswa s\nJOIN nilai n ON n.siswa_id = s.id\nGROUP BY s.id, s.nama\nORDER BY rata_rata DESC;',
  '',
]

export const tasks: {
  id: number
  submissionId: number
  title: string
  subject: string
  status: Status
  deadline: string
  questions: number
}[] = [
  {
    id: 1,
    submissionId: 1,
    title: assignmentTitle,
    subject: 'Kelas A · Pemrograman Dasar',
    status: 'Sudah Submit',
    deadline: '14 Mei, 23:59',
    questions: 4,
  },
  {
    id: 2,
    submissionId: 2,
    title: 'Latihan Struktur Kontrol dan Perulangan',
    subject: 'Kelas A · Pemrograman Dasar',
    status: 'Sedang Dikerjakan',
    deadline: '19 Mei, 20:00',
    questions: 4,
  },
  {
    id: 3,
    submissionId: 3,
    title: 'Kuis Dasar Pemodelan Data',
    subject: 'Kelas A · Basis Data',
    status: 'Sudah Dinilai',
    deadline: '8 Mei, 23:59',
    questions: 4,
  },
  {
    id: 4,
    submissionId: 4,
    title: 'Latihan Pseudocode Dasar',
    subject: 'Kelas A · Pemrograman Dasar',
    status: 'Ditutup',
    deadline: '5 Mei, 20:00',
    questions: 3,
  },
]

export const demoAccounts: {
  role: Role
  name: string
  email: string
  password: string
  firstLogin?: boolean
}[] = [
  {
    role: 'admin',
    name: 'Admin LearnTrace',
    email: 'admin@learntrace.demo',
    password: 'Admin123',
  },
  {
    role: 'teacher',
    name: 'Dr. Budi Santoso',
    email: 'budi@learntrace.demo',
    password: 'Guru1234',
  },
  {
    role: 'teacher',
    name: 'Rina Wulandari',
    email: 'rina@learntrace.demo',
    password: 'GuruBaru1',
    firstLogin: true,
  },
  {
    role: 'student',
    name: 'Andi Pratama',
    email: 'andi@learntrace.demo',
    password: 'Siswa123',
    firstLogin: true,
  },
]

export const auditRows: string[][] = [
  [
    '12 Mei 14:32:08',
    'Admin LearnTrace · Admin',
    'Buat akun',
    'Siswa · Citra Lestari',
    'akun',
  ],
  [
    '12 Mei 14:21:44',
    'Dr. Budi Santoso · Guru',
    'Login berhasil',
    'Web · 10.20.1.8',
    'login',
  ],
  [
    '12 Mei 13:55:02',
    'Admin LearnTrace · Admin',
    'Tautkan mapel',
    'Pemrograman Dasar · Kelas B',
    'mapel',
  ],
  [
    '12 Mei 11:18:37',
    'Admin LearnTrace · Admin',
    'Pindahkan siswa',
    'Maya Ananda ke Kelas A',
    'kelas',
  ],
  [
    '12 Mei 10:06:11',
    'Admin LearnTrace · Admin',
    'Reset password',
    'Siti Rahmawati',
    'akun',
  ],
  [
    '12 Mei 09:42:19',
    'Tidak dikenal · budi.tidakdikenal@learntrace.demo',
    'Login gagal',
    'Web · 10.20.1.99 · Chrome / Windows',
    'login',
  ],
  [
    '11 Mei 16:20:04',
    'Admin LearnTrace · Admin',
    'Ubah pengaturan',
    'Ambang default indikator',
    'pengaturan',
  ],
  ['11 Mei 13:02:55', 'Admin LearnTrace · Admin', 'Buat kelas', 'Kelas B', 'kelas'],
]

export type AdminUser = {
  name: string
  email: string
  role: 'Guru' | 'Siswa'
  classOrSubject: string
  status: 'Aktif' | 'Nonaktif'
}

export const initialUsers: AdminUser[] = [
  {
    name: 'Dr. Budi Santoso',
    email: 'budi@learntrace.demo',
    role: 'Guru',
    classOrSubject: 'Pemrograman Dasar',
    status: 'Aktif',
  },
  {
    name: 'Siti Rahmawati',
    email: 'siti.rahmawati@learntrace.demo',
    role: 'Guru',
    classOrSubject: 'Basis Data',
    status: 'Aktif',
  },
  {
    name: 'Andi Pratama',
    email: 'andi@learntrace.demo',
    role: 'Siswa',
    classOrSubject: 'Kelas A',
    status: 'Aktif',
  },
  {
    name: 'Maya Ananda',
    email: 'maya@learntrace.demo',
    role: 'Siswa',
    classOrSubject: 'Kelas A',
    status: 'Aktif',
  },
  {
    name: 'Rizky Maulana',
    email: 'rizky@learntrace.demo',
    role: 'Siswa',
    classOrSubject: 'Belum ada kelas',
    status: 'Nonaktif',
  },
]

export type ReplayEvent = {
  t: number
  type: 'type' | 'delete' | 'paste' | 'blur' | 'focus'
  pos: number
  text: string
  label: string
}

export const essayPaste =
  'Linked list menyimpan elemen sebagai node yang saling terhubung, sehingga penambahan dan penghapusan lebih fleksibel.'

export const essayReplay: ReplayEvent[] = [
  { t: 8, type: 'type', pos: 0, text: 'Array menyimpan elemen ', label: 'Mengetik 22 karakter' },
  {
    t: 35,
    type: 'type',
    pos: 999,
    text: 'secara berurutan di memori. ',
    label: 'Mengetik 28 karakter',
  },
  {
    t: 61,
    type: 'type',
    pos: 999,
    text: 'Akses indeksnya cepat, tetapp',
    label: 'Mengetik 28 karakter',
  },
  { t: 82, type: 'delete', pos: 999, text: 'p', label: 'Menghapus 1 karakter' },
  {
    t: 91,
    type: 'type',
    pos: 999,
    text: 'i ukurannya kurang fleksibel. ',
    label: 'Mengetik setelah koreksi',
  },
  { t: 134, type: 'blur', pos: 0, text: '', label: 'Tab disembunyikan' },
  { t: 167, type: 'focus', pos: 0, text: '', label: 'Kembali ke halaman tugas' },
  {
    t: 185,
    type: 'paste',
    pos: 999,
    text: essayPaste,
    label: `Menempel ${essayPaste.length} karakter`,
  },
]

export const codePaste =
  'def hitung_genap(angka):\n    return sum(1 for nilai in angka if nilai % 2 == 0)'

export const codeReplay: ReplayEvent[] = [
  {
    t: 18,
    type: 'type',
    pos: 0,
    text: '# menghitung nilai genap\n',
    label: 'Mengetik komentar',
  },
  {
    t: 55,
    type: 'delete',
    pos: 999,
    text: '# menghitung nilai genap\n',
    label: 'Menghapus komentar',
  },
  {
    t: 62,
    type: 'blur',
    pos: 0,
    text: '',
    label: 'Tab disembunyikan selama 2 menit 10 detik',
  },
  { t: 190, type: 'focus', pos: 0, text: '', label: 'Kembali ke halaman tugas' },
  {
    t: 192,
    type: 'paste',
    pos: 0,
    text: codePaste,
    label: `Menempel ${codePaste.length} karakter`,
  },
  { t: 205, type: 'type', pos: 999, text: '\n', label: 'Mengetik 1 karakter' },
  {
    t: 214,
    type: 'paste',
    pos: 999,
    text: '# hasil berupa bilangan bulat',
    label: 'Menempel 29 karakter',
  },
]

export function replayText(events: ReplayEvent[], time: number) {
  let value = ''
  events
    .filter((event) => event.t <= time)
    .forEach((event) => {
      const position = Math.min(event.pos, value.length)
      if (event.type === 'type' || event.type === 'paste') {
        value = value.slice(0, position) + event.text + value.slice(position)
      } else if (event.type === 'delete') {
        value =
          value.slice(0, Math.max(0, position - event.text.length)) +
          value.slice(position)
      }
    })
  return value
}

export function downloadCsv(filename: string, content: string) {
  const url = URL.createObjectURL(
    new Blob([content], { type: 'text/csv;charset=utf-8' }),
  )
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  URL.revokeObjectURL(url)
}
