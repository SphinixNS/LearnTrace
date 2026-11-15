import { useEffect, useState, type FormEvent } from 'react'
import { useParams } from 'react-router-dom'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { BackLink } from '../../components/app/links'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { ErrorState, LoadingState, ResourceState } from '../../components/app/states'
import { ApiError, api, errorMessage } from '../../lib/api'
import { downloadCsv } from '../../lib/csv'
import { endpoints } from '../../lib/endpoints'
import { parseRecordId } from '../../app/paths'
import type {
  AdminClassDetail,
  AdminClassSubjectLink,
  ImportClassStudentsResult,
  ImportFailedRow,
  AdminSubjectOption,
  AdminTeacherOptions,
  AdminUserListItem,
  ClassMember,
  Paginated,
} from '../../lib/types'
import { useResource } from '../../lib/useResource'

type ModalKind =
  | null
  | 'student'
  | 'import-students'
  | 'subject'
  | 'rename'
  | 'detach'
  | 'remove-student'
  | 'delete-class'

function studentErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.code) {
      case 'STUDENT_ALREADY_IN_THIS_CLASS':
        return 'Siswa sudah terdaftar di kelas ini.'
      case 'STUDENT_NOT_IN_THIS_CLASS':
        return 'Siswa sudah tidak terdaftar di kelas ini.'
      case 'STUDENT_ALREADY_HAS_CLASS':
        return 'Siswa sudah memiliki kelas lain.'
      case 'STUDENT_NOT_FOUND':
        return 'Siswa tidak ditemukan. Muat ulang daftar siswa.'
      case 'CLASS_NOT_FOUND':
        return 'Kelas tidak ditemukan. Muat ulang halaman ini.'
      case 'VALIDATION_ERROR':
        return error.message || 'Periksa kembali pilihan siswa.'
      default:
        return error.message
    }
  }

  return errorMessage(error)
}

function classErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.code) {
      case 'CLASS_NAME_ALREADY_USED':
        return 'Nama kelas sudah dipakai. Gunakan nama lain.'
      case 'CLASS_NOT_FOUND':
        return 'Kelas tidak ditemukan. Muat ulang halaman ini.'
      case 'CLASS_NOT_EMPTY':
        return 'Kelas tidak dapat dihapus karena masih memiliki siswa atau tugas.'
      case 'VALIDATION_ERROR':
        return error.message || 'Periksa kembali nama kelas.'
      default:
        return error.message
    }
  }

  return errorMessage(error)
}

function classSubjectErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.code) {
      case 'CLASS_SUBJECT_ALREADY_EXISTS':
        return 'Mapel ini sudah ditautkan ke kelas. Pilih mapel lain.'
      case 'TEACHER_SUBJECT_MISMATCH':
        return 'Guru yang dipilih bukan pemegang mapel tersebut.'
      case 'TEACHER_NOT_FOUND':
        return 'Guru tidak ditemukan. Muat ulang pilihan guru.'
      case 'SUBJECT_NOT_FOUND':
        return 'Mapel tidak ditemukan. Muat ulang pilihan mapel.'
      case 'CLASS_NOT_FOUND':
        return 'Kelas tidak ditemukan. Muat ulang halaman ini.'
      case 'CLASS_SUBJECT_IN_USE':
        return 'Mapel tidak dapat dilepas karena sudah memiliki tugas.'
      case 'CLASS_SUBJECT_NOT_FOUND':
        return 'Tautan mapel sudah tidak ada. Muat ulang daftar mapel.'
      case 'VALIDATION_ERROR':
        return error.message || 'Periksa kembali pilihan mapel dan guru.'
      default:
        return error.message
    }
  }

  return errorMessage(error)
}

function importFailureLabel(row: ImportFailedRow): string {
  const reasons: Record<string, string> = {
    ROW_EMAIL_INVALID: 'Format email tidak valid.',
    ROW_STUDENT_ALREADY_HAS_CLASS: 'Siswa sudah terdaftar di kelas lain.',
    ROW_STUDENT_NOT_FOUND: 'Akun siswa tidak ditemukan.',
  }
  return reasons[row.reason] ?? row.reason
}

function importStudentsErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    const messages: Record<string, string> = {
      FILE_MISSING: 'Pilih berkas CSV terlebih dahulu.',
      EMPTY_FILE: 'Berkas kosong atau hanya berisi header.',
      HEADER_INVALID: 'Header CSV tidak cocok dengan template.',
      ROWS_TOO_MANY: 'Berkas CSV maksimal berisi 500 baris data.',
      FILE_TOO_LARGE: 'Ukuran berkas CSV maksimal 2 MB.',
      CLASS_NOT_FOUND: 'Kelas tidak ditemukan. Muat ulang halaman ini.',
    }
    return messages[error.code] ?? error.message
  }
  return errorMessage(error)
}

function ImportStudentsModal({
  classId,
  onClose,
  onImported,
}: {
  classId: number
  onClose: () => void
  onImported: (result: ImportClassStudentsResult) => void
}) {
  const [file, setFile] = useState<File | null>(null)
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const submit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!file) {
      setError('Pilih berkas CSV terlebih dahulu.')
      return
    }
    if (file.size > 2 * 1024 * 1024) {
      setError('Ukuran berkas CSV maksimal 2 MB.')
      return
    }

    const formData = new FormData()
    formData.append('file', file)
    setSubmitting(true)
    setError('')
    try {
      const result = await api.post<ImportClassStudentsResult>(
        endpoints.admin.classStudentImport(classId),
        formData,
      )
      onImported(result)
    } catch (requestError) {
      setError(importStudentsErrorMessage(requestError))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Modal onClose={submitting ? undefined : onClose} variant="admin">
      <header className="mb-[18px] flex items-start justify-between">
        <div>
          <h2 className="m-0 font-heading text-[18px]">Impor siswa (CSV)</h2>
          <p className="mb-0 mt-1 text-[9px] text-muted">
            Maksimal 500 baris dan 2 MB. Isi kolom email dengan akun siswa yang
            sudah ada; siswa yang masih terdaftar di kelas lain akan dilaporkan
            gagal.
          </p>
        </div>
        <button
          aria-label="Tutup"
          className="border-0 bg-transparent disabled:opacity-45"
          disabled={submitting}
          onClick={onClose}
          type="button"
        >
          <Icon name="close" />
        </button>
      </header>
      <form onSubmit={(event) => void submit(event)}>
        <label className="mb-2 block text-[9px] font-bold" htmlFor="class-student-import-file">
          Berkas CSV
        </label>
        <input
          accept=".csv,text/csv"
          className="block w-full rounded-lg border border-line p-3 text-[10px]"
          disabled={submitting}
          id="class-student-import-file"
          onChange={(event) => {
            setFile(event.target.files?.[0] ?? null)
            setError('')
          }}
          type="file"
        />
        {error ? (
          <div
            className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
            role="alert"
          >
            {error}
          </div>
        ) : null}
        <div className="mt-5 flex flex-wrap justify-between gap-2">
          <Button
            disabled={submitting}
            onClick={() =>
              downloadCsv('contoh-impor-siswa-kelas.csv', [
                ['email'],
                ['siswa@example.com'],
              ])
            }
            type="button"
            variant="secondary"
          >
            Unduh contoh CSV
          </Button>
          <div className="flex gap-2">
            <Button
              disabled={submitting}
              onClick={onClose}
              type="button"
              variant="ghost"
            >
              Batal
            </Button>
            <Button disabled={submitting} type="submit">
              {submitting ? 'Mengimpor...' : 'Kirim'}
            </Button>
          </div>
        </div>
      </form>
    </Modal>
  )
}

function ClassImportResultModal({
  result,
  onClose,
}: {
  result: ImportClassStudentsResult
  onClose: () => void
}) {
  return (
    <Modal onClose={onClose} variant="admin">
      <header className="mb-4 flex items-start justify-between">
        <div>
          <h2 className="m-0 font-heading text-[18px]">Hasil impor siswa</h2>
          <p className="mb-0 mt-1 text-[10px] text-muted">
            {result.added_count} siswa ditambahkan · {result.failed_rows.length}{' '}
            baris gagal
          </p>
        </div>
        <button
          aria-label="Tutup laporan impor"
          className="border-0 bg-transparent"
          onClick={onClose}
          type="button"
        >
          <Icon name="close" />
        </button>
      </header>
      {result.failed_rows.length ? (
        <div className="max-h-64 overflow-auto rounded-lg border border-line">
          <table>
            <thead>
              <tr>
                <th>Baris</th>
                <th>Email</th>
                <th>Alasan</th>
              </tr>
            </thead>
            <tbody>
              {result.failed_rows.map((row, index) => (
                <tr key={`${row.row}-${row.email}-${index}`}>
                  <td>{row.row}</td>
                  <td>{row.email || '-'}</td>
                  <td>{importFailureLabel(row)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : null}
      <Button className="mt-5 w-full" onClick={onClose}>
        Selesai
      </Button>
    </Modal>
  )
}

function AddStudentModal({
  classId,
  classRoomName,
  onClose,
  onSaved,
}: {
  classId: number
  classRoomName: string
  onClose: () => void
  onSaved: (studentName: string, moved: boolean) => void
}) {
  const students = useResource<Paginated<AdminUserListItem>>(
    `${endpoints.admin.users}?role=student&status=active&limit=100`,
  )
  const [studentId, setStudentId] = useState('')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [conflict, setConflict] = useState<AdminUserListItem | null>(null)

  const selectedStudent =
    students.status === 'ready'
      ? (students.data.items.find((item) => String(item.id) === studentId) ??
        null)
      : null

  const save = async (move: boolean) => {
    if (!selectedStudent) {
      setError('Pilih siswa terlebih dahulu.')
      return
    }

    if (selectedStudent.student_id == null) {
      setError('Data profil siswa tidak lengkap. Muat ulang daftar siswa.')
      return
    }

    setSubmitting(true)
    setError('')

    try {
      await api.post(endpoints.admin.classStudents(classId), {
        student_id: selectedStudent.student_id,
        move,
      })
      onSaved(selectedStudent.name, move)
    } catch (requestError) {
      if (
        !move &&
        requestError instanceof ApiError &&
        requestError.code === 'STUDENT_ALREADY_HAS_CLASS'
      ) {
        setConflict(selectedStudent)
      } else {
        setError(studentErrorMessage(requestError))
      }
    } finally {
      setSubmitting(false)
    }
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()

    if (!selectedStudent) {
      setError('Pilih siswa terlebih dahulu.')
      return
    }

    // Siswa sudah punya kelas lain: minta konfirmasi dulu, baru kirim move: true.
    if (selectedStudent.class_id && selectedStudent.class_id !== classId) {
      setError('')
      setConflict(selectedStudent)
      return
    }

    void save(false)
  }

  return (
    <Modal onClose={submitting ? undefined : onClose} variant="compact">
      <header className="mb-[18px] flex items-start justify-between">
        <h2 className="m-0 font-heading text-[18px]">
          {conflict
            ? `Pindahkan dari ${conflict.class_name ?? 'kelas lain'} ke kelas ini?`
            : 'Tambah Siswa'}
        </h2>
        <button
          className="border-0 bg-transparent disabled:cursor-not-allowed disabled:opacity-45"
          disabled={submitting}
          onClick={onClose}
          type="button"
        >
          <Icon name="close" />
        </button>
      </header>

      {conflict ? (
        <>
          <p className="m-0 text-[10px] leading-[1.5] text-muted">
            <b>{conflict.name}</b> sudah terdaftar di{' '}
            <b>{conflict.class_name ?? 'kelas lain'}</b>. Jika dipindahkan, siswa
            akan keluar dari kelas lama dan masuk ke {classRoomName}. Riwayat
            nilai tetap tersimpan.
          </p>
          {error ? (
            <div
              className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
              role="alert"
            >
              {error}
            </div>
          ) : null}
          <div className="mt-5 flex justify-end gap-2">
            <Button
              disabled={submitting}
              onClick={() => setConflict(null)}
              variant="secondary"
            >
              Batal
            </Button>
            <Button disabled={submitting} onClick={() => void save(true)}>
              {submitting ? 'Memindahkan...' : 'Pindahkan'}
            </Button>
          </div>
        </>
      ) : students.status !== 'ready' ? (
        students.status === 'loading' ? (
          <LoadingState>Memuat daftar siswa...</LoadingState>
        ) : (
          <ErrorState
            action={
              <div className="flex gap-2">
                <Button onClick={students.retry} variant="secondary">
                  Coba lagi
                </Button>
                <Button onClick={onClose} variant="ghost">
                  Tutup
                </Button>
              </div>
            }
            title="Daftar siswa gagal dimuat."
          >
            {students.status === 'error'
              ? students.error
              : 'Belum ada siswa aktif yang bisa ditambahkan.'}
          </ErrorState>
        )
      ) : (
        <form noValidate onSubmit={handleSubmit}>
          <label className="block text-[10px] font-bold">
            Pilih siswa
            <select
              className="mt-[6px] block w-full rounded-lg border border-line p-[10px] text-[10px]"
              onChange={(event) => {
                setStudentId(event.target.value)
                setError('')
              }}
              value={studentId}
            >
              <option value="">Pilih siswa</option>
              {students.data.items.map((student) => (
                <option
                  disabled={
                    student.class_id === classId || student.student_id == null
                  }
                  key={student.id}
                  value={student.id}
                >
                  {student.name} · {student.class_name ?? 'Belum ada kelas'}
                  {student.class_id === classId ? ' (sudah di kelas ini)' : ''}
                  {student.student_id == null ? ' (profil tidak lengkap)' : ''}
                </option>
              ))}
            </select>
          </label>

          {students.data.items.length === 0 ? (
            <span className="mt-[5px] block text-[8px] text-muted">
              Belum ada siswa aktif. Tambahkan akun siswa dulu di halaman
              Pengguna.
            </span>
          ) : null}

          {error ? (
            <div
              className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
              role="alert"
            >
              {error}
            </div>
          ) : null}

          <div className="mt-5 flex justify-end gap-2">
            <Button disabled={submitting} onClick={onClose} variant="secondary">
              Batal
            </Button>
            <Button disabled={submitting || !selectedStudent} type="submit">
              {submitting ? 'Menyimpan...' : 'Tambah'}
            </Button>
          </div>
        </form>
      )}
    </Modal>
  )
}

function RenameClassModal({
  classId,
  currentName,
  onClose,
  onSaved,
}: {
  classId: number
  currentName: string
  onClose: () => void
  onSaved: (name: string) => void
}) {
  const [name, setName] = useState(currentName)
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const save = async () => {
    setError('')

    const trimmed = name.trim()
    if (!trimmed) {
      setError('Nama kelas wajib diisi.')
      return
    }
    if (trimmed.length > 120) {
      setError('Nama kelas maksimal 120 karakter.')
      return
    }

    setSubmitting(true)

    try {
      await api.put(endpoints.admin.class(classId), { name: trimmed })
      onSaved(trimmed)
    } catch (requestError) {
      setError(classErrorMessage(requestError))
    } finally {
      setSubmitting(false)
    }
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    void save()
  }

  return (
    <Modal onClose={submitting ? undefined : onClose} variant="compact">
      <header className="mb-[18px] flex items-start justify-between">
        <h2 className="m-0 font-heading text-[18px]">Ubah nama kelas</h2>
        <button
          className="border-0 bg-transparent disabled:cursor-not-allowed disabled:opacity-45"
          disabled={submitting}
          onClick={onClose}
          type="button"
        >
          <Icon name="close" />
        </button>
      </header>

      <form noValidate onSubmit={handleSubmit}>
        <label className="block text-[10px] font-bold">
          Nama kelas
          <input
            className="mt-[6px] block w-full rounded-lg border border-line p-[10px] text-[10px]"
            onChange={(event) => {
              setName(event.target.value)
              setError('')
            }}
            placeholder="Contoh: XII RPL 1"
            value={name}
          />
        </label>

        {error ? (
          <div
            className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
            role="alert"
          >
            {error}
          </div>
        ) : null}

        <div className="mt-5 flex justify-end gap-2">
          <Button disabled={submitting} onClick={onClose} variant="secondary">
            Batal
          </Button>
          <Button disabled={submitting} type="submit">
            {submitting ? 'Menyimpan...' : 'Simpan'}
          </Button>
        </div>
      </form>
    </Modal>
  )
}

function LinkSubjectModal({
  classId,
  linkedSubjectIds,
  onClose,
  onSaved,
}: {
  classId: number
  linkedSubjectIds: number[]
  onClose: () => void
  onSaved: (subjectName: string) => void
}) {
  const subjects = useResource<Paginated<AdminSubjectOption>>(
    `${endpoints.admin.subjects}?page=1&limit=100`,
  )
  const teachers = useResource<AdminTeacherOptions>(
    endpoints.admin.teachersOptions,
  )
  const [subjectId, setSubjectId] = useState('')
  const [teacherId, setTeacherId] = useState('')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const subjectItems =
    subjects.status === 'ready' ? subjects.data.items : []
  const teacherItems =
    teachers.status === 'ready' ? teachers.data.teachers : []
  const availableSubjects = subjectItems.filter(
    (subject) => !linkedSubjectIds.includes(subject.id),
  )
  const availableTeachers = teacherItems.filter(
    (teacher) => String(teacher.subject_id) === subjectId,
  )
  const selectedSubject =
    subjectItems.find((subject) => String(subject.id) === subjectId) ?? null
  const selectedTeacher =
    availableTeachers.find((teacher) => String(teacher.id) === teacherId) ??
    null
  const loading =
    subjects.status === 'loading' || teachers.status === 'loading'
  const failed =
    subjects.status === 'error' ||
    subjects.status === 'not_found' ||
    teachers.status === 'error' ||
    teachers.status === 'not_found'

  const retry = () => {
    subjects.retry()
    teachers.retry()
  }

  const save = async () => {
    setError('')

    if (!selectedSubject) {
      setError('Pilih mapel terlebih dahulu.')
      return
    }
    if (!selectedTeacher) {
      setError('Pilih guru pemegang mapel tersebut.')
      return
    }

    setSubmitting(true)

    try {
      await api.post(endpoints.admin.classSubjects, {
        class_id: classId,
        subject_id: selectedSubject.id,
        teacher_id: selectedTeacher.id,
      })
      onSaved(selectedSubject.name)
    } catch (requestError) {
      setError(classSubjectErrorMessage(requestError))
    } finally {
      setSubmitting(false)
    }
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    void save()
  }

  return (
    <Modal onClose={submitting ? undefined : onClose} variant="compact">
      <header className="mb-[18px] flex items-start justify-between">
        <h2 className="m-0 font-heading text-[18px]">Tambah Mapel ke Kelas</h2>
        <button
          className="border-0 bg-transparent disabled:cursor-not-allowed disabled:opacity-45"
          disabled={submitting}
          onClick={onClose}
          type="button"
        >
          <Icon name="close" />
        </button>
      </header>

      {loading ? (
        <LoadingState>Memuat pilihan mapel dan guru...</LoadingState>
      ) : failed ? (
        <ErrorState
          action={
            <div className="flex gap-2">
              <Button onClick={retry} variant="secondary">
                Coba lagi
              </Button>
              <Button onClick={onClose} variant="ghost">
                Tutup
              </Button>
            </div>
          }
          title="Pilihan mapel atau guru gagal dimuat."
        >
          {subjects.status === 'error'
            ? subjects.error
            : teachers.status === 'error'
              ? teachers.error
              : 'Pilihan mapel atau guru tidak ditemukan.'}
        </ErrorState>
      ) : (
        <form noValidate onSubmit={handleSubmit}>
          <label className="block text-[10px] font-bold">
            Mapel
            <select
              className="mt-[6px] block w-full rounded-lg border border-line p-[10px] text-[10px]"
              onChange={(event) => {
                setSubjectId(event.target.value)
                setTeacherId('')
                setError('')
              }}
              value={subjectId}
            >
              <option value="">Pilih mapel</option>
              {availableSubjects.map((subject) => (
                <option key={subject.id} value={subject.id}>
                  {subject.name}
                </option>
              ))}
            </select>
          </label>

          {availableSubjects.length === 0 ? (
            <span className="mt-[5px] block text-[8px] text-muted">
              Semua mapel sudah ditautkan ke kelas ini. Buat mapel baru di
              halaman Mapel bila perlu.
            </span>
          ) : null}

          <label className="mt-[13px] block text-[10px] font-bold">
            Guru
            <select
              className="mt-[6px] block w-full rounded-lg border border-line p-[10px] text-[10px] disabled:bg-[#f7f9f8] disabled:text-muted"
              disabled={!selectedSubject}
              onChange={(event) => {
                setTeacherId(event.target.value)
                setError('')
              }}
              value={teacherId}
            >
              <option value="">
                {selectedSubject ? 'Pilih guru' : 'Pilih mapel dulu'}
              </option>
              {availableTeachers.map((teacher) => (
                <option key={teacher.id} value={teacher.id}>
                  {teacher.name} · {teacher.class_count} kelas
                </option>
              ))}
            </select>
          </label>

          {selectedSubject && availableTeachers.length === 0 ? (
            <span className="mt-[5px] block text-[8px] text-muted">
              Belum ada guru yang memegang mapel ini. Tautkan guru ke mapel
              tersebut lebih dulu.
            </span>
          ) : null}

          {error ? (
            <div
              className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
              role="alert"
            >
              {error}
            </div>
          ) : null}

          <div className="mt-5 flex justify-end gap-2">
            <Button disabled={submitting} onClick={onClose} variant="secondary">
              Batal
            </Button>
            <Button
              disabled={submitting || !selectedSubject || !selectedTeacher}
              type="submit"
            >
              {submitting ? 'Menautkan...' : 'Tambahkan'}
            </Button>
          </div>
        </form>
      )}
    </Modal>
  )
}

function DetachSubjectModal({
  link,
  onClose,
  onDetached,
}: {
  link: AdminClassSubjectLink
  onClose: () => void
  onDetached: (subjectName: string) => void
}) {
  const [error, setError] = useState('')
  const [deleting, setDeleting] = useState(false)

  const detach = async () => {
    setDeleting(true)
    setError('')

    try {
      await api.delete(endpoints.admin.classSubject(link.id))
      onDetached(link.subject_name)
    } catch (requestError) {
      setError(classSubjectErrorMessage(requestError))
    } finally {
      setDeleting(false)
    }
  }

  return (
    <Modal onClose={deleting ? undefined : onClose} variant="compact">
      <div className="mb-4 flex h-[42px] w-[42px] items-center justify-center rounded-[9px] bg-brand-soft text-brand">
        <Icon name="info" />
      </div>
      <h2 className="mb-[6px] mt-0 font-heading text-[18px]">
        Lepas {link.subject_name} dari kelas?
      </h2>
      <p className="m-0 text-[10px] leading-[1.5] text-muted">
        Tautan mapel <b>{link.subject_name}</b> dengan guru{' '}
        <b>{link.teacher_name}</b> akan dihapus. Mapel yang sudah memiliki tugas
        tidak dapat dilepas.
      </p>

      {error ? (
        <div
          className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
          role="alert"
        >
          {error}
        </div>
      ) : null}

      <div className="mt-5 flex justify-end gap-2">
        <Button disabled={deleting} onClick={onClose} variant="secondary">
          Batal
        </Button>
        <Button
          disabled={deleting}
          onClick={() => void detach()}
          variant="danger"
        >
          {deleting ? 'Melepas...' : 'Lepas mapel'}
        </Button>
      </div>
    </Modal>
  )
}

function RemoveStudentModal({
  classId,
  student,
  onClose,
  onRemoved,
}: {
  classId: number
  student: ClassMember
  onClose: () => void
  onRemoved: (studentName: string) => void
}) {
  const [error, setError] = useState('')
  const [removing, setRemoving] = useState(false)

  const remove = async () => {
    setRemoving(true)
    setError('')

    try {
      await api.delete(endpoints.admin.classStudent(classId, student.id))
      onRemoved(student.name)
    } catch (requestError) {
      setError(studentErrorMessage(requestError))
    } finally {
      setRemoving(false)
    }
  }

  return (
    <Modal onClose={removing ? undefined : onClose} variant="compact">
      <div className="mb-4 flex h-[42px] w-[42px] items-center justify-center rounded-[9px] bg-[#fbf0f1] text-[#8b4f5c]">
        <Icon name="info" />
      </div>
      <h2 className="mb-[6px] mt-0 font-heading text-[18px]">
        Keluarkan {student.name} dari kelas?
      </h2>
      <p className="m-0 text-[10px] leading-[1.5] text-muted">
        Siswa akan keluar dari kelas ini tanpa kelas pengganti. Riwayat
        pengerjaan dan nilai tetap tersimpan.
      </p>

      {error ? (
        <div
          className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
          role="alert"
        >
          {error}
        </div>
      ) : null}

      <div className="mt-5 flex justify-end gap-2">
        <Button disabled={removing} onClick={onClose} variant="secondary">
          Batal
        </Button>
        <Button
          disabled={removing}
          onClick={() => void remove()}
          variant="danger"
        >
          {removing ? 'Mengeluarkan...' : 'Keluarkan siswa'}
        </Button>
      </div>
    </Modal>
  )
}

function DeleteClassModal({
  classId,
  classRoomName,
  studentCount,
  onClose,
  onDeleted,
}: {
  classId: number
  classRoomName: string
  studentCount: number
  onClose: () => void
  onDeleted: () => void
}) {
  const [error, setError] = useState('')
  const [deleting, setDeleting] = useState(false)

  const remove = async () => {
    setDeleting(true)
    setError('')

    try {
      await api.delete(endpoints.admin.class(classId))
      onDeleted()
    } catch (requestError) {
      setError(classErrorMessage(requestError))
    } finally {
      setDeleting(false)
    }
  }

  return (
    <Modal onClose={deleting ? undefined : onClose} variant="compact">
      <div className="mb-4 flex h-[42px] w-[42px] items-center justify-center rounded-[9px] bg-[#fbf0f1] text-[#8b4f5c]">
        <Icon name="info" />
      </div>
      <h2 className="mb-[6px] mt-0 font-heading text-[18px]">
        Hapus kelas {classRoomName}?
      </h2>
      <p className="m-0 text-[10px] leading-[1.5] text-muted">
        Kelas akan dihapus permanen. Kelas yang masih memiliki{' '}
        <b>{studentCount} siswa</b> atau tugas yang tertaut tidak dapat dihapus.
      </p>

      {error ? (
        <div
          className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
          role="alert"
        >
          {error}
        </div>
      ) : null}

      <div className="mt-5 flex justify-end gap-2">
        <Button disabled={deleting} onClick={onClose} variant="secondary">
          Batal
        </Button>
        <Button
          disabled={deleting}
          onClick={() => void remove()}
          variant="danger"
        >
          {deleting ? 'Menghapus...' : 'Hapus kelas'}
        </Button>
      </div>
    </Modal>
  )
}

export function AdminClassDetailPage() {
  const { classId } = useParams()
  const id = parseRecordId(classId)
  const go = useGo()
  const [tab, setTab] = useState<'students' | 'subjects'>('students')
  const [modal, setModal] = useState<ModalKind>(null)
  const [activeStudent, setActiveStudent] = useState<ClassMember | null>(null)
  const [activeLink, setActiveLink] = useState<AdminClassSubjectLink | null>(
    null,
  )
  const [notice, setNotice] = useState('')
  const [importResult, setImportResult] =
    useState<ImportClassStudentsResult | null>(null)
  const resource = useResource<AdminClassDetail>(
    id ? endpoints.admin.class(id) : null,
  )
  const classSubjects = useResource<Paginated<AdminClassSubjectLink>>(
    id
      ? `${endpoints.admin.classSubjects}?class_id=${id}&page=1&limit=100`
      : null,
  )
  const links =
    classSubjects.status === 'ready' ? classSubjects.data.items : []

  useEffect(() => {
    if (!notice) return
    const timer = window.setTimeout(() => setNotice(''), 3500)
    return () => window.clearTimeout(timer)
  }, [notice])

  if (resource.status !== 'ready') {
    return (
      <>
        <ResourceState emptyTitle="Detail kelas kosong" resource={resource} />
        {importResult ? (
          <ClassImportResultModal
            onClose={() => setImportResult(null)}
            result={importResult}
          />
        ) : null}
      </>
    )
  }

  const classroom = resource.data

  return (
    <Page>
      <BackLink onClick={() => go(paths.admin.classes)}>Kembali ke Kelas</BackLink>

      <PageHeader
        action={
          <div className="flex gap-2 max-[760px]:flex-wrap">
            <Button variant="secondary" onClick={() => setModal('rename')}>
              Ubah nama kelas
            </Button>
            <Button
              onClick={() => setModal('delete-class')}
              variant="danger"
            >
              Hapus kelas
            </Button>
          </div>
        }
        copy={`${classroom.students.length} siswa · ${classroom.subjects.length} mapel`}
        eyebrow="DETAIL KELAS"
        title={classroom.name}
      />

      {notice ? (
        <div
          className="mb-[13px] flex items-center gap-2 rounded-lg border border-[#c9e1d5] bg-brand-soft px-[12px] py-[10px] text-[9px] text-brand"
          role="status"
        >
          <Icon name="check" size={16} />
          {notice}
        </div>
      ) : null}

      {classroom.students.length > 0 ? (
        <div className="-mt-[18px] mb-5 text-right text-[8px] text-muted max-[760px]:mt-0 max-[760px]:text-left">
          Kelas yang masih memiliki siswa atau tugas tidak dapat dihapus.
        </div>
      ) : null}

      <div className="mb-[13px] flex gap-1 overflow-x-auto border-b border-line">
        <button
          className={
            tab === 'students'
              ? 'whitespace-nowrap rounded-[7px] border-0 bg-brand-soft px-[12px] py-[9px] text-[10px] font-bold text-brand'
              : 'whitespace-nowrap rounded-[7px] border-0 bg-transparent px-[12px] py-[9px] text-[10px] font-bold text-muted'
          }
          onClick={() => setTab('students')}
          type="button"
        >
          Siswa
        </button>
        <button
          className={
            tab === 'subjects'
              ? 'whitespace-nowrap rounded-[7px] border-0 bg-brand-soft px-[12px] py-[9px] text-[10px] font-bold text-brand'
              : 'whitespace-nowrap rounded-[7px] border-0 bg-transparent px-[12px] py-[9px] text-[10px] font-bold text-muted'
          }
          onClick={() => setTab('subjects')}
          type="button"
        >
          Mapel & Guru
        </button>
      </div>

      <button
        className="relative z-[2] ml-auto -mt-[50px] mb-[13px] flex items-center gap-[5px] rounded-[7px] border border-line bg-surface p-[8px_10px] text-[8px] font-bold text-brand"
        onClick={() => {
          resource.retry()
          classSubjects.retry()
        }}
        type="button"
      >
        <Icon name="arrow" size={14} /> Muat ulang tabel
      </button>

      {tab === 'students' ? (
        <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
          <div className="flex items-center justify-between p-5 max-[760px]:flex-col max-[760px]:items-stretch max-[760px]:gap-3">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                ANGGOTA KELAS
              </span>
              <h2 className="m-0 font-heading text-[17px]">
                {classroom.students.length} siswa
              </h2>
            </div>
            <div className="flex gap-2 max-[760px]:flex-wrap">
              <Button
                onClick={() => setModal('import-students')}
                variant="secondary"
              >
                Impor siswa (CSV)
              </Button>
              <Button onClick={() => setModal('student')}>
                <Icon name="plus" size={15} /> Tambah Siswa
              </Button>
            </div>
          </div>
          <div className="overflow-x-auto">
            <table>
              <thead>
                <tr>
                  <th>Nama</th>
                  <th>Email</th>
                  <th>Status</th>
                  <th>Aksi</th>
                </tr>
              </thead>
              <tbody>
                {classroom.students.length ? classroom.students.map((student) => (
                  <tr key={student.id}>
                    <td>
                      <b>{student.name}</b>
                    </td>
                    <td>{student.email}</td>
                    <td>
                      <Badge tone={student.is_active ? 'green' : 'neutral'}>
                        {student.is_active ? 'Aktif' : 'Nonaktif'}
                      </Badge>
                    </td>
                    <td>
                      <button
                        className="border-0 bg-transparent text-[9px] font-bold text-brand"
                        onClick={() => {
                          setActiveStudent(student)
                          setModal('remove-student')
                        }}
                        type="button"
                      >
                        Keluarkan dari kelas
                      </button>
                    </td>
                  </tr>
                )) : (
                  <tr>
                    <td className="py-8 text-center text-muted" colSpan={4}>
                      Belum ada siswa di kelas ini.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </section>
      ) : (
        <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
          <div className="flex items-center justify-between p-5 max-[760px]:flex-col max-[760px]:items-stretch max-[760px]:gap-3">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                MAPEL DI KELAS
              </span>
              <h2 className="m-0 font-heading text-[17px]">Penugasan guru</h2>
            </div>
            <Button onClick={() => setModal('subject')}>
              <Icon name="plus" size={15} /> Tambah Mapel ke Kelas
            </Button>
          </div>
          <div className="overflow-x-auto">
            {classSubjects.status === 'loading' ? (
              <div className="flex min-h-[180px] items-center justify-center p-6">
                <LoadingState className="max-w-[320px]">
                  Memuat daftar mapel...
                </LoadingState>
              </div>
            ) : classSubjects.status === 'error' ||
              classSubjects.status === 'not_found' ? (
              <div className="flex min-h-[180px] items-center justify-center p-6">
                <ErrorState
                  action={
                    <Button onClick={classSubjects.retry} variant="secondary">
                      Coba lagi
                    </Button>
                  }
                  className="w-full max-w-[320px]"
                  title="Daftar mapel gagal dimuat."
                >
                  {classSubjects.status === 'error'
                    ? classSubjects.error
                    : 'Daftar mapel tidak ditemukan.'}
                </ErrorState>
              </div>
            ) : links.length ? (
              <table>
                <thead>
                  <tr>
                    <th>Mapel</th>
                    <th>Guru</th>
                    <th>Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {links.map((link) => (
                    <tr key={link.id}>
                      <td>
                        <b>{link.subject_name}</b>
                      </td>
                      <td>{link.teacher_name}</td>
                      <td>
                        <button
                          className="whitespace-nowrap border-0 bg-transparent p-0 text-[8px] font-bold text-muted"
                          onClick={() => {
                            setActiveLink(link)
                            setModal('detach')
                          }}
                          type="button"
                        >
                          Lepas mapel
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            ) : (
              <div className="py-8 text-center text-muted">
                Belum ada mapel yang ditautkan ke kelas ini.
              </div>
            )}
          </div>
        </section>
      )}

      {modal === 'student' && (
        <AddStudentModal
          classId={classroom.id}
          classRoomName={classroom.name}
          onClose={() => setModal(null)}
          onSaved={(studentName, moved) => {
            setModal(null)
            resource.retry()
            setNotice(
              moved
                ? `${studentName} berhasil dipindahkan ke kelas ini.`
                : `${studentName} berhasil dimasukkan ke kelas ini.`,
            )
          }}
        />
      )}

      {modal === 'import-students' && (
        <ImportStudentsModal
          classId={classroom.id}
          onClose={() => setModal(null)}
          onImported={(result) => {
            setModal(null)
            setImportResult(result)
            resource.retry()
          }}
        />
      )}

      {importResult ? (
        <ClassImportResultModal
          onClose={() => setImportResult(null)}
          result={importResult}
        />
      ) : null}

      {modal === 'subject' && (
        <LinkSubjectModal
          classId={classroom.id}
          linkedSubjectIds={links.map((link) => link.subject_id)}
          onClose={() => setModal(null)}
          onSaved={(subjectName) => {
            setModal(null)
            resource.retry()
            classSubjects.retry()
            setNotice(`${subjectName} berhasil ditautkan ke kelas ini.`)
          }}
        />
      )}

      {modal === 'rename' && (
        <RenameClassModal
          classId={classroom.id}
          currentName={classroom.name}
          onClose={() => setModal(null)}
          onSaved={(name) => {
            setModal(null)
            resource.retry()
            setNotice(`Nama kelas berhasil diubah menjadi ${name}.`)
          }}
        />
      )}

      {modal === 'detach' && activeLink ? (
        <DetachSubjectModal
          link={activeLink}
          onClose={() => setModal(null)}
          onDetached={(subjectName) => {
            setModal(null)
            setActiveLink(null)
            resource.retry()
            classSubjects.retry()
            setNotice(`${subjectName} berhasil dilepas dari kelas ini.`)
          }}
        />
      ) : null}

      {modal === 'remove-student' && activeStudent ? (
        <RemoveStudentModal
          classId={classroom.id}
          student={activeStudent}
          onClose={() => setModal(null)}
          onRemoved={(studentName) => {
            setModal(null)
            setActiveStudent(null)
            resource.retry()
            setNotice(`${studentName} berhasil dikeluarkan dari kelas ini.`)
          }}
        />
      ) : null}

      {modal === 'delete-class' && (
        <DeleteClassModal
          classId={classroom.id}
          classRoomName={classroom.name}
          studentCount={classroom.students.length}
          onClose={() => setModal(null)}
          onDeleted={() => {
            setModal(null)
            go(paths.admin.classes)
          }}
        />
      )}
    </Page>
  )
}
