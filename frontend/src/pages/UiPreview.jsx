import { useState } from 'react'
import {
  AlertCircleIcon,
  AsyncBoundary,
  Badge,
  Button,
  Card,
  CardHeader,
  EmptyState,
  ErrorState,
  Input,
  LevelBadge,
  LoadingState,
  Modal,
  Skeleton,
  Spinner,
  StatCard,
  StatusBadge,
  Table,
  Textarea,
  useToast,
} from '../components/ui'

const statuses = [
  'Belum Mulai',
  'Sedang Dikerjakan',
  'Sudah Submit',
  'Sudah Dinilai',
  'Ditutup',
  'Draf',
  'Aktif',
  'Selesai',
]

const levels = ['Rendah', 'Sedang', 'Tinggi']

const tasks = [
  { id: 1, title: 'Menulis paragraf argumentatif', kelas: 'XI IPA 1', due: '28 Okt 2026', status: 'Sedang Dikerjakan' },
  { id: 2, title: 'Analisis teks eksposisi', kelas: 'XI IPA 2', due: '29 Okt 2026', status: 'Sudah Submit' },
  { id: 3, title: 'Ringkasan bab 4', kelas: 'XI IPS 1', due: '30 Okt 2026', status: 'Sudah Dinilai' },
  { id: 4, title: 'Latihan menulis surat', kelas: 'XI IPS 2', due: '31 Okt 2026', status: 'Belum Mulai' },
]

const taskColumns = [
  {
    key: 'title',
    header: 'Tugas',
    // ✅ DIPERBAIKI: row.title dibungkus kurung kurawal {row.title}
    render: (row) => <span className="font-semibold text-brand-dark">{row.title}</span>,
  },
  { key: 'kelas', header: 'Kelas' },
  { key: 'due', header: 'Tenggat' },
  {
    key: 'status',
    header: 'Status',
    render: (row) => <StatusBadge status={row.status} />,
  },
]

const modalCopy = {
  form: {
    title: 'Tambah tugas',
    description: 'Isi informasi dasar tugas. Kamu bisa melengkapinya nanti.',
  },
  confirm: {
    title: 'Kumpulkan tugas?',
    description: 'Periksa kembali jawaban sebelum mengumpulkan.',
  },
  warning: {
    title: 'Perubahan belum disimpan',
    description: 'Ada perubahan yang belum disimpan pada draf ini.',
  },
  failed: {
    title: 'Pengiriman gagal',
    description: 'Jawabanmu tetap tersimpan di perangkat ini.',
  },
}

function Section({ title, description, children }) {
  return (
    <section className="space-y-4">
      <div>
        <h2 className="font-heading text-h2 font-bold tracking-tight text-brand-dark">{title}</h2>
        {description ? <p className="mt-1 text-small text-muted">{description}</p> : null}
      </div>
      {children}
    </section>
  )
}

function PreviewCard({ title, description, action, children }) {
  return (
    <Card>
      <CardHeader title={title} description={description} action={action} />
      <div className="mt-5">{children}</div>
    </Card>
  )
}

export default function UiPreview() {
  const toast = useToast()
  const [tableMode, setTableMode] = useState('ok')
  const [asyncMode, setAsyncMode] = useState('content')
  const [modal, setModal] = useState(null)
  const [saving, setSaving] = useState(false)
  const [taskTitle, setTaskTitle] = useState('')
  const [titleError, setTitleError] = useState('')

  const openModal = (type, size) => {
    setTaskTitle('')
    setTitleError('')
    setSaving(false)
    setModal({ type, size })
  }

  const closeModal = () => {
    if (saving) return
    setModal(null)
    setTitleError('')
  }

  const saveTask = () => {
    if (!taskTitle.trim()) {
      setTitleError('Judul tugas wajib diisi.')
      return
    }

    setSaving(true)
    window.setTimeout(() => {
      setSaving(false)
      setModal(null)
      toast.success('Tugas disimpan', 'Tugas baru tersimpan sebagai draf.')
    }, 900)
  }

  const submitTask = () => {
    setModal(null)
    toast.info('Tugas dikumpulkan', 'Jawabanmu sudah tersimpan.')
  }

  const retrySubmit = () => {
    setSaving(true)
    window.setTimeout(() => {
      setSaving(false)
      setModal(null)
      toast.success('Tugas dikumpulkan', 'Jawabanmu sudah tersimpan.')
    }, 900)
  }

  const discardChanges = () => {
    setModal(null)
    toast.warning('Perubahan dibuang', 'Draf terakhir tetap tersimpan di server.')
  }

  const modalTitle = modalCopy[modal?.type]?.title ?? ''
  const modalDescription = modalCopy[modal?.type]?.description ?? ''

  let modalFooter = null
  let modalContent = null

  if (modal?.type === 'form') {
    modalFooter = (
      <>
        <Button variant="outline" onClick={closeModal} disabled={saving}>
          Batal
        </Button>
        <Button onClick={saveTask} loading={saving}>
          Simpan
        </Button>
      </>
    )
    modalContent = (
      <div className="space-y-4">
        <Input
          label="Judul tugas"
          value={taskTitle}
          onChange={(event) => {
            setTaskTitle(event.target.value)
            if (titleError) setTitleError('')
          }}
          hint="Gunakan nama yang jelas agar mudah ditemukan."
          error={titleError}
          required
        />
        <Textarea label="Instruksi" placeholder="Tulis instruksi singkat untuk siswa." />
        <Input label="Tenggat" type="date" />
      </div>
    )
  } else if (modal?.type === 'confirm') {
    modalFooter = (
      <>
        <Button variant="outline" onClick={closeModal}>
          Batal
        </Button>
        <Button onClick={submitTask}>Kumpulkan</Button>
      </>
    )
    modalContent = (
      <p className="text-body text-muted">
        Jawaban yang sudah dikumpulkan tidak dapat diubah. Pastikan semua soal sudah kamu periksa.
      </p>
    )
  } else if (modal?.type === 'failed') {
    modalFooter = (
      <>
        <Button variant="outline" onClick={closeModal} disabled={saving}>
          Tutup
        </Button>
        <Button onClick={retrySubmit} loading={saving}>
          Coba lagi
        </Button>
      </>
    )
    modalContent = (
      <div
        role="alert"
        className="flex items-start gap-3 rounded-control border border-danger/20 bg-danger-soft p-4"
      >
        <AlertCircleIcon className="mt-0.5 size-5 shrink-0 text-danger" />
        <div>
          <p className="text-small font-semibold text-danger">Tugas belum berhasil dikumpulkan</p>
          <p className="mt-1 text-small text-muted">
            Periksa koneksi internet, lalu coba lagi. Jawabanmu tetap tersimpan.
          </p>
        </div>
      </div>
    )
  } else if (modal?.type === 'warning') {
    modalFooter = (
      <>
        <Button variant="outline" onClick={closeModal}>
          Tetap di sini
        </Button>
        <Button variant="danger" onClick={discardChanges}>
          Keluar tanpa menyimpan
        </Button>
      </>
    )
    modalContent = (
      <p className="text-body text-muted">
        Jika keluar sekarang, perubahan pada draf akan hilang. Simpan draf terlebih dahulu.
      </p>
    )
  }

  return (
    <div className="min-h-screen bg-page">
      <header className="border-b border-line bg-surface">
        <div className="mx-auto flex max-w-6xl flex-col gap-3 px-4 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-6">
          <div className="flex items-center gap-3">
            <span className="grid size-10 place-items-center rounded-control bg-brand-dark font-heading text-small font-bold text-white">
              LT
            </span>
            <div>
              <p className="font-heading text-body font-bold text-brand-dark">LearnTrace</p>
              <p className="text-caption text-muted">Pratinjau komponen UI</p>
            </div>
          </div>
          <div className="flex items-center gap-2">
            <StatusBadge status="Aktif" dot />
            <Badge tone="neutral">M0-13</Badge>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-6xl space-y-10 px-4 py-8 sm:px-6 sm:py-10">
        <div className="max-w-2xl">
          <p className="text-caption font-semibold uppercase tracking-wide text-brand">M0-13</p>
          <h1 className="mt-2 font-heading text-h1 font-bold tracking-tight text-brand-dark">
            Komponen UI LearnTrace
          </h1>
          <p className="mt-2 text-body text-muted">
            Semua komponen, varian, dan state standar untuk dibandingkan dengan Figma.
          </p>
        </div>

        <Section title="Button" description="Varian, ukuran, dan state tombol.">
          <div className="grid gap-4 lg:grid-cols-3">
            <PreviewCard title="Varian" description="Warna dan hierarki aksi.">
              <div className="flex flex-wrap gap-2">
                <Button>Simpan</Button>
                <Button variant="secondary">Unduh</Button>
                <Button variant="outline">Coba lagi</Button>
                <Button variant="ghost">Lihat semua</Button>
                <Button variant="danger">Hapus</Button>
              </div>
            </PreviewCard>

            <PreviewCard title="Ukuran" description="sm, md, dan lg.">
              <div className="flex flex-wrap items-center gap-2">
                <Button size="sm">Simpan</Button>
                <Button size="md">Simpan</Button>
                <Button size="lg">Simpan</Button>
              </div>
            </PreviewCard>

            <PreviewCard title="State" description="Loading, disabled, dan lebar penuh.">
              <div className="space-y-3">
                <div className="flex flex-wrap gap-2">
                  <Button loading>Menyimpan</Button>
                  <Button variant="outline" loading>
                    Memuat
                  </Button>
                  <Button disabled>Nonaktif</Button>
                </div>
                <div className="max-w-xs">
                  <Button fullWidth>Kumpulkan tugas</Button>
                </div>
                <div className="flex items-center gap-2 text-small text-muted">
                  <Spinner className="text-brand" />
                  <span>Spinner mandiri</span>
                </div>
              </div>
            </PreviewCard>
          </div>
        </Section>

        <Section title="Badge" description="Pil status, level, dan tone dasar.">
          <PreviewCard title="Tone" description="Warna pil untuk makna yang berbeda.">
            <div className="flex flex-wrap gap-2">
              <Badge tone="low" dot>Rendah</Badge>
              <Badge tone="mid" dot>Sedang</Badge>
              <Badge tone="high" dot>Tinggi</Badge>
              <Badge tone="info" dot>Info</Badge>
              <Badge tone="brand" dot>Aktif</Badge>
              <Badge tone="neutral" dot>Netral</Badge>
              <Badge tone="closed" dot>Ditutup</Badge>
            </div>
          </PreviewCard>

          <div className="grid gap-4 lg:grid-cols-2">
            <PreviewCard title="StatusBadge" description="Pemetaan status baku.">
              <div className="flex flex-wrap gap-2">
                {statuses.map((status) => (
                  <StatusBadge key={status} status={status} />
                ))}
              </div>
            </PreviewCard>

            <PreviewCard title="LevelBadge" description="Tingkat kesulitan atau risiko.">
              <div className="flex flex-wrap gap-2">
                {levels.map((level) => (
                  <LevelBadge key={level} level={level} dot />
                ))}
              </div>
            </PreviewCard>
          </div>
        </Section>

        <Section title="Card" description="Kartu putih, garis tipis, dan sudut membulat.">
          <div className="grid gap-4 sm:grid-cols-3">
            <StatCard value="24" label="Tugas aktif" hint="3 menunggu penilaian" />
            <StatCard value="18" label="Sudah dinilai" />
            <StatCard value="92%" label="Tingkat pengumpulan" />
          </div>

          <Card padded={false}>
            <div className="p-5 sm:p-6">
              <CardHeader
                title="Aktivitas terbaru"
                description="Ringkasan pekerjaan siswa hari ini."
                action={
                  <Button variant="ghost" size="sm">
                    Lihat semua
                  </Button>
                }
              />
            </div>
            <ul className="divide-y divide-line border-t border-line">
              {[
                { title: 'Rani mengumpulkan Tugas 3', meta: 'Kelas XI IPA 1 · 2 menit lalu' },
                { title: 'Budi menyimpan draf Tugas 4', meta: 'Kelas XI IPS 2 · 15 menit lalu' },
                { title: 'Tugas 2 selesai dinilai', meta: 'Kelas XI IPA 1 · 1 jam lalu' },
              ].map((item) => (
                <li key={item.title} className="px-5 py-4 sm:px-6">
                  <p className="text-small font-semibold text-ink">{item.title}</p>
                  <p className="mt-0.5 text-caption text-muted">{item.meta}</p>
                </li>
              ))}
            </ul>
          </Card>
        </Section>

        <Section title="Input dan Textarea" description="Label, hint, error, dan state nonaktif.">
          <Card>
            <div className="grid gap-5 md:grid-cols-2">
              <Input label="Nama tugas" placeholder="Contoh: Menulis paragraf argumentatif" />
              <Input label="Kelas" placeholder="XI IPA 1" hint="Gunakan format kelas yang berlaku." />
              <Input label="Tenggat" type="date" error="Tenggat wajib diisi." />
              <Input
                label="Kode tugas"
                defaultValue="TRX-024"
                disabled
                hint="Kode dibuat otomatis."
              />
              <Textarea
                containerClassName="md:col-span-2"
                label="Instruksi"
                placeholder="Tulis instruksi untuk siswa."
                hint="Maksimal 500 karakter."
              />
            </div>
          </Card>
        </Section>

        <Section title="Table" description="Mode data, loading, error, dan kosong.">
          <Card>
            <div className="mb-4 flex flex-wrap gap-2">
              {[
                ['ok', 'Data'],
                ['loading', 'Memuat'],
                ['error', 'Error'],
                ['empty', 'Kosong'],
              ].map(([mode, label]) => (
                <Button
                  key={mode}
                  size="sm"
                  variant={tableMode === mode ? 'primary' : 'outline'}
                  onClick={() => setTableMode(mode)}
                >
                  {label}
                </Button>
              ))}
            </div>
            <Table
              columns={taskColumns}
              rows={tableMode === 'empty' ? [] : tasks}
              loading={tableMode === 'loading'}
              error={
                tableMode === 'error'
                  ? 'Data tugas belum bisa dimuat. Periksa koneksi, lalu coba lagi.'
                  : false
              }
              onRetry={() => setTableMode('ok')}
              onRowClick={(row) => toast.info('Detail tugas', row.title)}
              emptyProps={{
                title: 'Tidak ada tugas pada filter ini',
                description: 'Ubah filter atau tambah tugas baru.',
                action: (
                  <Button size="sm" onClick={() => setTableMode('ok')}>
                    Tampilkan data
                  </Button>
                ),
              }}
              caption="Daftar tugas terbaru"
            />
          </Card>
        </Section>

        <Section title="State standar" description="Loading, error, kosong, dan skeleton.">
          <div className="grid gap-4 lg:grid-cols-3">
            <PreviewCard title="LoadingState" description="Sedang memuat data.">
              <LoadingState className="py-6" />
            </PreviewCard>
            <PreviewCard title="ErrorState" description="Dengan aksi coba lagi.">
              <ErrorState
                className="py-6"
                onRetry={() => toast.info('Memuat ulang', 'Data akan dimuat ulang.')}
              />
            </PreviewCard>
            <PreviewCard title="EmptyState" description="Dengan aksi opsional.">
              <EmptyState
                className="py-6"
                title="Belum ada tugas"
                description="Tugas yang dibuat akan muncul di sini."
                action={<Button size="sm">Tambah tugas</Button>}
              />
            </PreviewCard>
          </div>

          <PreviewCard title="Skeleton" description="Placeholder saat data dimuat.">
            <div className="space-y-3">
              <Skeleton className="h-4 w-3/4" />
              <Skeleton className="h-4 w-1/2" />
              <Skeleton className="h-10 w-full" />
            </div>
          </PreviewCard>
        </Section>

        <Section title="AsyncBoundary" description="Urutan loading → error → kosong → isi.">
          <PreviewCard
            title="Alur state"
            description="Ubah state untuk melihat urutan yang ditangani."
            action={
              <div className="flex flex-wrap gap-2">
                {[
                  ['content', 'Isi'],
                  ['loading', 'Memuat'],
                  ['error', 'Error'],
                  ['empty', 'Kosong'],
                ].map(([mode, label]) => (
                  <Button
                    key={mode}
                    size="sm"
                    variant={asyncMode === mode ? 'primary' : 'outline'}
                    onClick={() => setAsyncMode(mode)}
                  >
                    {label}
                  </Button>
                ))}
              </div>
            }
          >
            <AsyncBoundary
              loading={asyncMode === 'loading'}
              error={
                asyncMode === 'error'
                  ? 'Data belum bisa dimuat. Periksa koneksi, lalu coba lagi.'
                  : false
              }
              empty={asyncMode === 'empty'}
              onRetry={() => setAsyncMode('content')}
              emptyProps={{
                title: 'Belum ada aktivitas',
                description: 'Data akan muncul setelah ada aktivitas.',
              }}
            >
              <div className="rounded-control border border-line bg-page/60 p-5">
                <p className="text-small font-semibold text-ink">Konten berhasil dimuat</p>
                <p className="mt-1 text-small text-muted">
                  AsyncBoundary menampilkan konten setelah loading, error, dan empty selesai.
                </p>
              </div>
            </AsyncBoundary>
          </PreviewCard>
        </Section>

        <Section title="Modal" description="Form, konfirmasi, peringatan, dan bottom sheet di mobile.">
          <PreviewCard
            title="Contoh dialog"
            description="Ukuran dan isi berbeda; fokus terkunci di dalam dialog."
          >
            <div className="flex flex-wrap gap-2">
              <Button onClick={() => openModal('form', 'md')}>Modal form (md)</Button>
              <Button variant="outline" onClick={() => openModal('confirm', 'sm')}>
                Modal konfirmasi (sm)
              </Button>
              <Button variant="outline" onClick={() => openModal('warning', 'lg')}>
                Modal peringatan (lg)
              </Button>
              <Button variant="outline" onClick={() => openModal('failed', 'md')}>
                Modal gagal
              </Button>
            </div>
          </PreviewCard>
        </Section>

        <Section title="Toast" description="Notifikasi singkat dengan auto-dismiss dan tombol tutup.">
          <PreviewCard title="Contoh notifikasi" description="Dipakai juga untuk aktivitas ruang pengerjaan.">
            <div className="flex flex-wrap gap-2">
              <Button
                variant="outline"
                onClick={() => toast.success('Tersimpan', 'Perubahan berhasil disimpan.')}
              >
                Sukses
              </Button>
              <Button
                variant="outline"
                onClick={() => toast.error('Gagal menyimpan', 'Periksa koneksi, lalu coba lagi.')}
              >
                Error
              </Button>
              <Button
                variant="outline"
                onClick={() => toast.warning('Draf belum lengkap', 'Masih ada 2 soal yang belum dijawab.')}
              >
                Peringatan
              </Button>
              <Button
                variant="outline"
                onClick={() => toast.info('Jawaban tersimpan', 'Jawaban soal 3 tersimpan otomatis.')}
              >
                Info
              </Button>
            </div>
          </PreviewCard>
        </Section>
      </main>

      {modal ? (
        <Modal
          open
          onClose={closeModal}
          title={modalTitle}
          description={modalDescription}
          footer={modalFooter}
          size={modal.size}
          closeOnEsc={!saving}
          closeOnOverlay={!saving}
        >
          {modalContent}
        </Modal>
      ) : null}
    </div>
  )
}