// Tipe bersama untuk seluruh halaman hasil slicing design LearnTrace.
export type Role = 'student' | 'teacher' | 'admin'

export type Status =
  | 'Belum Mulai'
  | 'Sedang Dikerjakan'
  | 'Sudah Submit'
  | 'Sudah Dinilai'
  | 'Ditutup'

export type QuestionKind = 'Essay' | 'Kode' | 'Query' | 'Jawaban Singkat'

export type IndicatorLevel = 'Rendah' | 'Sedang' | 'Tinggi'

export type Tone =
  | 'neutral'
  | 'blue'
  | 'green'
  | 'purple'
  | 'amber'
  | 'pink'
