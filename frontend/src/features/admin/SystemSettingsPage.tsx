import { useEffect, useState, type FormEvent } from 'react'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { ContentCard, Page, PageHeader } from '../../components/app/Page'
import { ErrorState, LoadingState } from '../../components/app/states'
import {
  ApiError,
  api,
  errorMessage,
  requestEnvelope,
} from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type {
  SystemSettings,
  SystemSettingsTestResult,
  UpdateSystemSettingsInput,
} from '../../lib/types'
import { useResource } from '../../lib/useResource'

const REQUIRED_MODEL_COUNT = 5

const AI_NOTE =
  'AI hanya menerima teks soal untuk referensi dan metrik untuk ringkasan. Teks jawaban siswa tidak dikirim. Aplikasi berjalan penuh tanpa AI.'

type TestState = 'idle' | 'loading' | 'done' | 'failed'

function isValidBaseURL(value: string): boolean {
  try {
    const parsed = new URL(value.trim())
    return (
      (parsed.protocol === 'http:' || parsed.protocol === 'https:') &&
      parsed.host !== ''
    )
  } catch {
    return false
  }
}

function padModels(models: string[]): string[] {
  const next = models.slice(0, Math.max(models.length, REQUIRED_MODEL_COUNT))
  while (next.length < REQUIRED_MODEL_COUNT) next.push('')
  return next
}

function settingsErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === 'URL_INVALID') {
      return 'Base URL harus alamat http/https yang sah.'
    }
    if (error.code === 'MODEL_LIST_INVALID') {
      return 'Isi tepat 5 model tanpa nama kosong atau dobel.'
    }
    if (error.code === 'SIMILARITY_RANGE_INVALID') {
      return 'Ambang kemiripan harus 0–100 dan nilai Tinggi lebih besar dari Sedang.'
    }
    if (error.code === 'PASTE_RANGE_INVALID') {
      return 'Ambang tempel harus 0–100 dan nilai Tinggi lebih besar dari Sedang.'
    }
    if (error.code === 'FORBIDDEN') {
      return 'Hanya Admin yang dapat mengubah pengaturan sistem.'
    }
    if (error.code === 'AI_NOT_CONFIGURED') {
      return error.message || 'Koneksi AI belum lengkap. Isi base URL, API key, dan 5 model lalu simpan.'
    }
    if (error.code === 'VALIDATION_ERROR') {
      return error.message || 'Isian pengaturan belum lengkap atau formatnya salah.'
    }
  }
  return errorMessage(error)
}

function thresholdInvalid(high: number, medium: number): boolean {
  return (
    !Number.isInteger(high) ||
    !Number.isInteger(medium) ||
    high < 0 ||
    high > 100 ||
    medium < 0 ||
    medium > 100 ||
    high <= medium
  )
}

function SettingsForm({
  initial,
  onSaved,
}: {
  initial: SystemSettings
  onSaved: () => void
}) {
  const [baseUrl, setBaseUrl] = useState(initial.ai_base_url)
  const [apiKey, setApiKey] = useState('')
  const [models, setModels] = useState(() => padModels(initial.ai_models))
  const [similarityHigh, setSimilarityHigh] = useState(initial.similarity_high)
  const [similarityMedium, setSimilarityMedium] = useState(
    initial.similarity_medium,
  )
  const [pasteHigh, setPasteHigh] = useState(initial.paste_high)
  const [pasteMedium, setPasteMedium] = useState(initial.paste_medium)
  const [dirty, setDirty] = useState(false)
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState('')
  const [testState, setTestState] = useState<TestState>('idle')
  const [testResult, setTestResult] = useState<SystemSettingsTestResult | null>(
    null,
  )
  const [testError, setTestError] = useState('')

  const urlInvalid = !isValidBaseURL(baseUrl)
  const trimmedModels = models.map((model) => model.trim())
  const modelsInvalid =
    trimmedModels.length !== REQUIRED_MODEL_COUNT ||
    trimmedModels.some((model) => model === '') ||
    new Set(trimmedModels).size !== trimmedModels.length
  const similarityInvalid = thresholdInvalid(similarityHigh, similarityMedium)
  const pasteInvalid = thresholdInvalid(pasteHigh, pasteMedium)
  // Pesan validasi pertama yang menghalangi penyimpanan, dipakai sebagai alasan
  // agar tombol simpan tidak diam-diam tidak bisa ditekan.
  const validationMessage = urlInvalid
    ? 'Base URL harus alamat http/https yang sah.'
    : modelsInvalid
      ? 'Isi tepat 5 model tanpa nama kosong atau dobel.'
      : similarityInvalid
        ? 'Ambang kemiripan harus 0–100 dan nilai Tinggi lebih besar dari Sedang.'
        : pasteInvalid
          ? 'Ambang tempel harus 0–100 dan nilai Tinggi lebih besar dari Sedang.'
          : ''

  const updateModel = (index: number, value: string) => {
    setModels((current) =>
      current.map((model, position) => (position === index ? value : model)),
    )
    setDirty(true)
  }

  const addModel = () => {
    setModels((current) => [...current, ''])
    setDirty(true)
  }

  const removeModel = (index: number) => {
    setModels((current) => current.filter((_, position) => position !== index))
    setDirty(true)
  }

  const save = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (validationMessage) {
      setSaveError(validationMessage)
      return
    }

    setSaving(true)
    setSaveError('')
    try {
      const payload: UpdateSystemSettingsInput = {
        ai_base_url: baseUrl.trim(),
        ai_models: trimmedModels,
        similarity_high: similarityHigh,
        similarity_medium: similarityMedium,
        paste_high: pasteHigh,
        paste_medium: pasteMedium,
      }
      const trimmedKey = apiKey.trim()
      if (trimmedKey) payload.ai_api_key = trimmedKey

      await api.put<SystemSettings>(endpoints.admin.settings, payload)
      // Nilai yang baru saja dikirim kini sama dengan yang tersimpan, jadi
      // form tidak lagi "kotor" dan kolom API key dikosongkan.
      setDirty(false)
      setApiKey('')
      onSaved()
    } catch (error) {
      setSaveError(settingsErrorMessage(error))
    } finally {
      setSaving(false)
    }
  }

  const testConnection = async () => {
    if (urlInvalid) {
      setTestResult(null)
      setTestError('Base URL harus alamat http/https yang sah.')
      setTestState('failed')
      return
    }
    if (modelsInvalid) {
      setTestResult(null)
      setTestError('Isi tepat 5 model tanpa nama kosong atau dobel.')
      setTestState('failed')
      return
    }
    if (!apiKey.trim() && !initial.ai_api_key_set) {
      setTestResult(null)
      setTestError('Masukkan API key terlebih dahulu.')
      setTestState('failed')
      return
    }

    setTestState('loading')
    setTestResult(null)
    setTestError('')
    try {
      const payload: {
        ai_base_url: string
        ai_models: string[]
        ai_api_key?: string
      } = {
        ai_base_url: baseUrl.trim(),
        ai_models: trimmedModels,
      }
      const trimmedKey = apiKey.trim()
      if (trimmedKey) {
        payload.ai_api_key = trimmedKey
      }

      const envelope = await requestEnvelope<SystemSettingsTestResult>(
        endpoints.admin.settingsTestConnection,
        {
          method: 'POST',
          body: payload,
        },
      )
      if (envelope.data) {
        setTestResult(envelope.data)
        setTestState(envelope.data.ok ? 'done' : 'failed')
        return
      }
      setTestError(envelope.message || 'Uji koneksi gagal.')
      setTestState('failed')
    } catch (error) {
      setTestError(settingsErrorMessage(error))
      setTestState('failed')
    }
  }

  const connectionBadge =
    testState === 'done' ? (
      <Badge tone="green">Tersambung</Badge>
    ) : testState === 'failed' ? (
      <Badge tone="pink">Gagal</Badge>
    ) : testState === 'loading' ? (
      <Badge tone="blue">Menguji</Badge>
    ) : (
      <Badge>Belum diuji</Badge>
    )

  const inputClass = 'mt-[6px] block w-full rounded-lg border border-line p-[10px]'
  const thresholdInputClass =
    'mt-[5px] block w-full rounded-[7px] border border-line p-[9px]'

  return (
    <form noValidate onSubmit={(event) => void save(event)}>
      <div className="grid grid-cols-[1.2fr_0.8fr] gap-[14px] max-[1080px]:grid-cols-1">
        <ContentCard>
          <div className="mb-[13px] flex items-end justify-between">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                KONEKSI AI
              </span>
              <h2 className="m-0 font-heading text-[18px] tracking-[-0.03em]">
                Layanan referensi
              </h2>
            </div>
            {connectionBadge}
          </div>

          <div className="flex flex-col gap-[13px]">
            <label className="text-[10px] font-bold">
              Base URL
              <input
                className={inputClass}
                onChange={(event) => {
                  setBaseUrl(event.target.value)
                  setDirty(true)
                }}
                placeholder="https://penyedia-ai.example/v1"
                value={baseUrl}
              />
              {urlInvalid ? (
                <span className="mt-[5px] block text-[8px] font-bold text-danger">
                  Base URL harus alamat http/https yang sah.
                </span>
              ) : null}
            </label>

            <label className="text-[10px] font-bold">
              API key
              <input
                autoComplete="new-password"
                className={inputClass}
                onChange={(event) => {
                  setApiKey(event.target.value)
                  setDirty(true)
                }}
                placeholder={
                  initial.ai_api_key_set
                    ? 'Kosongkan bila tidak ingin mengubah'
                    : 'Masukkan API key'
                }
                type="password"
                value={apiKey}
              />
              <span className="mt-[5px] block text-[8px] font-normal text-muted">
                {initial.ai_api_key_set
                  ? `Key tersimpan: ${initial.ai_api_key_masked || '••••••••'}. Kolom kosong berarti tidak mengubah.`
                  : 'Belum ada API key tersimpan. Kolom kosong berarti tidak mengubah.'}
              </span>
            </label>
          </div>

          <div className="my-[17px] border-y border-line py-[13px]">
            <div className="mb-[9px] flex items-center justify-between gap-3">
              <div>
                <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                  DAFTAR MODEL
                </span>
                <h3 className="m-0 font-heading text-[13px]">5 model AI</h3>
              </div>
              <Badge tone={models.length === REQUIRED_MODEL_COUNT ? 'green' : 'amber'}>
                {models.length}/{REQUIRED_MODEL_COUNT}
              </Badge>
            </div>
            <div className="flex flex-col gap-[7px]">
              {models.map((model, index) => (
                <div className="flex items-center gap-[5px]" key={`model-${index}`}>
                  <input
                    aria-label={`Model ${index + 1}`}
                    className="m-0 flex-1 rounded-lg border border-line p-[9px] text-[9px]"
                    onChange={(event) => updateModel(index, event.target.value)}
                    placeholder={`Nama model ${index + 1}`}
                    value={model}
                  />
                  <button
                    aria-label={`Hapus model ${index + 1}`}
                    className="flex h-[34px] w-[34px] items-center justify-center rounded-[7px] border border-line bg-surface text-muted disabled:cursor-not-allowed disabled:opacity-40"
                    disabled={models.length <= 1}
                    onClick={() => removeModel(index)}
                    type="button"
                  >
                    <Icon name="close" size={14} />
                  </button>
                </div>
              ))}
            </div>
            <button
              className="mt-[8px] inline-flex items-center gap-[5px] border-0 bg-transparent text-[9px] font-bold text-brand"
              onClick={addModel}
              type="button"
            >
              <Icon name="plus" size={13} /> Tambah model
            </button>
            {modelsInvalid ? (
              <p className="mb-0 mt-[7px] text-[8px] font-bold text-danger">
                Daftar harus berisi tepat 5 model, tidak kosong, dan tidak dobel.
              </p>
            ) : null}
          </div>

          <div className="flex flex-wrap items-center gap-[9px]">
            <Button
              disabled={testState === 'loading'}
              onClick={() => void testConnection()}
              variant="secondary"
            >
              {testState === 'loading' ? (
                <>
                  <i className="h-[14px] w-[14px] animate-spin rounded-full border-2 border-line border-t-brand" />
                  Menguji koneksi...
                </>
              ) : (
                <>
                  <Icon name="play" size={14} /> Uji koneksi
                </>
              )}
            </Button>
            <span className="text-[8px] text-muted">
              {dirty
                ? 'Menguji isian saat ini. Uji koneksi tidak menyimpan.'
                : 'Memakai pengaturan tersimpan. Uji koneksi tidak menyimpan.'}
            </span>
          </div>

          {testState === 'loading' ? (
            <LoadingState className="mt-[10px]" compact>
              Menguji koneksi...
            </LoadingState>
          ) : null}

          {testResult ? (
            <div
              className={`mt-[10px] rounded-[7px] p-[10px] text-[9px] ${
                testResult.ok
                  ? 'bg-brand-soft text-brand'
                  : 'bg-[#fbf0f1] text-[#8b4f5c]'
              }`}
            >
              <div className="flex items-center justify-between gap-3">
                <b>{testResult.ok ? 'Koneksi berhasil' : 'Koneksi gagal'}</b>
                <Badge tone={testResult.ok ? 'green' : 'pink'}>
                  {testResult.latency_ms} ms
                </Badge>
              </div>
              <p className="mb-0 mt-[4px] text-[8px] leading-[1.5]">
                {testResult.message}
              </p>
            </div>
          ) : null}

          {testResult?.ok && dirty ? (
            <div className="mt-[10px] rounded-[7px] bg-[#fff8e6] p-[10px] text-[9px] leading-[1.5] text-[#7a5b12]">
              Koneksi berhasil, tetapi pengaturan <b>belum tersimpan</b>. Klik{' '}
              <b>Simpan perubahan</b> agar tersimpan dan tetap ada setelah halaman
              dimuat ulang.
            </div>
          ) : null}

          {testState === 'failed' && !testResult ? (
            <ErrorState className="mt-[10px]" compact title="Uji koneksi gagal.">
              {testError}
            </ErrorState>
          ) : null}

          <p className="mb-0 mt-[13px] rounded-[7px] bg-[#f6f8f7] p-[10px] text-[8px] leading-[1.5] text-muted">
            {AI_NOTE}
          </p>
        </ContentCard>

        <ContentCard>
          <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
            AMBANG DEFAULT INDIKATOR
          </span>
          <h2 className="m-0 font-heading text-[18px] tracking-[-0.03em]">
            Nilai awal tugas baru
          </h2>
          <div className="border-t border-line py-[15px]">
            <h3 className="font-heading text-[11px]">Kemiripan antar siswa</h3>
            <div className="grid grid-cols-2 gap-3">
              <label className="text-[8px] font-bold">
                Tinggi mulai dari
                <input
                  className={thresholdInputClass}
                  max={100}
                  min={0}
                  onChange={(event) => {
                    setSimilarityHigh(Number(event.target.value))
                    setDirty(true)
                  }}
                  type="number"
                  value={similarityHigh}
                />
              </label>
              <label className="text-[8px] font-bold">
                Sedang mulai dari
                <input
                  className={thresholdInputClass}
                  max={100}
                  min={0}
                  onChange={(event) => {
                    setSimilarityMedium(Number(event.target.value))
                    setDirty(true)
                  }}
                  type="number"
                  value={similarityMedium}
                />
              </label>
            </div>
            {similarityInvalid ? (
              <div className="mt-[7px] text-[8px] font-bold text-danger">
                Nilai harus 0–100 dan Tinggi lebih besar dari Sedang.
              </div>
            ) : null}
            <p className="text-[7px] text-muted">
              Tinggi ≥ {similarityHigh}%, Sedang {similarityMedium}–
              {Math.max(similarityMedium, similarityHigh - 1)}%.
            </p>
          </div>
          <div className="border-t border-line py-[15px]">
            <h3 className="font-heading text-[11px]">Teks ditempel</h3>
            <div className="grid grid-cols-2 gap-3">
              <label className="text-[8px] font-bold">
                Tinggi mulai dari
                <input
                  className={thresholdInputClass}
                  max={100}
                  min={0}
                  onChange={(event) => {
                    setPasteHigh(Number(event.target.value))
                    setDirty(true)
                  }}
                  type="number"
                  value={pasteHigh}
                />
              </label>
              <label className="text-[8px] font-bold">
                Sedang mulai dari
                <input
                  className={thresholdInputClass}
                  max={100}
                  min={0}
                  onChange={(event) => {
                    setPasteMedium(Number(event.target.value))
                    setDirty(true)
                  }}
                  type="number"
                  value={pasteMedium}
                />
              </label>
            </div>
            {pasteInvalid ? (
              <div className="mt-[7px] text-[8px] font-bold text-danger">
                Nilai harus 0–100 dan Tinggi lebih besar dari Sedang.
              </div>
            ) : null}
            <p className="text-[7px] text-muted">
              Tinggi &gt; {pasteMedium}%, Sedang {pasteMedium}–{Math.max(pasteMedium, pasteHigh - 1)}%.
            </p>
          </div>
          <div className="flex items-center gap-[6px] border-t border-line bg-[#f6f8f7] p-[10px_15px] text-[8px] text-muted">
            Berlaku sebagai nilai awal untuk tugas baru.
          </div>
        </ContentCard>
      </div>

      {saveError ? (
        <div
          className="mt-[14px] rounded-lg bg-[#fbf0f1] p-[11px] text-[9px] text-[#8b4f5c]"
          role="alert"
        >
          {saveError}
        </div>
      ) : null}

      <div className="mt-[15px] flex items-center justify-between gap-3">
        <p className="m-0 text-[8px] text-muted">
          {initial.updated_at
            ? `Terakhir diperbarui${initial.updated_by_name ? ` oleh ${initial.updated_by_name}` : ''} pada ${new Date(initial.updated_at).toLocaleString('id-ID')}.`
            : 'Pengaturan belum pernah diperbarui.'}
        </p>
        <Button disabled={saving || !dirty} type="submit">
          {saving ? 'Menyimpan...' : 'Simpan perubahan'}
        </Button>
      </div>
    </form>
  )
}

export function SystemSettingsPage() {
  const [notice, setNotice] = useState('')
  const settings = useResource<SystemSettings>(endpoints.admin.settings)

  useEffect(() => {
    if (!notice) return
    const timer = window.setTimeout(() => setNotice(''), 3500)
    return () => window.clearTimeout(timer)
  }, [notice])

  return (
    <Page>
      <PageHeader
        copy="Konfigurasi koneksi AI dan nilai awal tugas baru."
        eyebrow="ADMINISTRASI"
        title="Pengaturan Sistem"
      />

      {notice ? (
        <div
          className="mb-3 flex items-center gap-[6px] rounded-lg border border-[#c9e1d5] bg-brand-soft px-3 py-2 text-[9px] text-brand"
          role="status"
        >
          <Icon name="check" size={15} /> {notice}
        </div>
      ) : null}

      {settings.status === 'loading' ? (
        <LoadingState>Memuat pengaturan sistem...</LoadingState>
      ) : settings.status === 'error' ? (
        <ErrorState
          action={
            <Button onClick={settings.retry} variant="secondary">
              Coba lagi
            </Button>
          }
          title="Pengaturan sistem gagal dimuat."
        >
          {settings.error}
        </ErrorState>
      ) : settings.status === 'ready' ? (
        <SettingsForm
          initial={settings.data}
          onSaved={() => {
            setNotice('Pengaturan tersimpan')
            settings.retry()
          }}
        />
      ) : (
        <ErrorState
          action={
            <Button onClick={settings.retry} variant="secondary">
              Coba lagi
            </Button>
          }
          title="Pengaturan sistem tidak ditemukan."
        >
          Data pengaturan tidak tersedia. Muat ulang halaman.
        </ErrorState>
      )}
    </Page>
  )
}