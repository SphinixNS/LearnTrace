import { useState } from 'react'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Modal } from '../../components/app/Modal'
import { ContentCard, Page, PageHeader } from '../../components/app/Page'
import { LoadingState } from '../../components/app/states'

export function SystemSettingsPage() {
  const [replaceKey, setReplaceKey] = useState(false)
  const [dirty, setDirty] = useState(false)
  const [similarHigh, setSimilarHigh] = useState(90)
  const [similarMedium, setSimilarMedium] = useState(80)
  const [pasteHigh, setPasteHigh] = useState(70)
  const [pasteMedium, setPasteMedium] = useState(30)
  const invalidThreshold = similarHigh <= similarMedium || pasteHigh <= pasteMedium
  const [test, setTest] = useState<'idle' | 'loading' | 'success' | 'error'>('idle')
  const [toast, setToast] = useState(false)

  const testConnection = () => {
    setTest('loading')
    window.setTimeout(
      () => setTest(test === 'success' ? 'error' : 'success'),
      850,
    )
  }

  const inputClass = 'mt-[6px] block w-full rounded-lg border border-line p-[10px]'

  return (
    <Page>
      <PageHeader
        copy="Konfigurasi layanan dan nilai awal tugas baru."
        eyebrow="ADMINISTRASI"
        title="Pengaturan Sistem"
      />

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
            <Badge tone={test === 'error' ? 'pink' : 'green'}>
              {test === 'error' ? 'Terputus' : 'Tersambung'}
            </Badge>
          </div>
          <div className="flex flex-col gap-[13px]">
            <label className="text-[10px] font-bold">
              Base URL
              <input
                className={inputClass}
                defaultValue="https://api.referensi.demo/v1"
                onChange={() => setDirty(true)}
              />
            </label>
            <label className="text-[10px] font-bold">
              API key
              <div className="mt-[6px] flex gap-[5px]">
                <input
                  className="m-0 flex-1 rounded-lg border border-line p-[10px]"
                  readOnly
                  type="text"
                  value="••••••••9401"
                />
                <button
                  className="rounded-[7px] border border-line bg-surface px-[9px] text-[8px]"
                  onClick={() => setReplaceKey(true)}
                  type="button"
                >
                  Ganti
                </button>
              </div>
            </label>
          </div>
          <div className="my-[17px] border-y border-line">
            {['NusaText', 'Cakra AI', 'RuangLM', 'Aksara Pro', 'Lentera'].map(
              (model, index) => (
                <article
                  className="flex items-center justify-between border-b border-line py-[9px] last:border-0"
                  key={model}
                >
                  <b className="text-[9px]">{model}</b>
                  <Badge tone={index === 3 && test === 'error' ? 'pink' : 'green'}>
                    {index === 3 && test === 'error' ? 'Gagal' : 'Tersambung'}
                  </Badge>
                </article>
              ),
            )}
          </div>
          {test === 'loading' && <LoadingState>Menguji koneksi...</LoadingState>}
          {test === 'success' && (
            <div className="flex items-center gap-[6px] rounded-[7px] bg-brand-soft p-[9px] text-[9px] text-brand">
              <Icon name="check" size={16} /> Semua model berhasil dihubungi.
            </div>
          )}
          {test === 'error' && (
            <div className="rounded-lg bg-[#fbf0f1] p-[12px] text-[#8b4f5c]">
              <b className="text-[9px]">Beberapa model tidak dapat dihubungi.</b>
              <p className="mb-[9px] mt-[3px] text-[8px]">
                Periksa Base URL dan API key, lalu coba lagi.
              </p>
            </div>
          )}
          <Button className="mt-3" variant="secondary" onClick={testConnection}>
            Uji koneksi
          </Button>
          <p className="mb-0 mt-[13px] rounded-[7px] bg-[#f6f8f7] p-[10px] text-[8px] leading-[1.5] text-muted">
            AI hanya menerima teks soal dan metrik. Teks jawaban siswa tidak pernah
            dikirim. Aplikasi tetap berjalan penuh bila AI tidak tersedia.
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
                  className="mt-[5px] block w-full rounded-[7px] border border-line p-[9px]"
                  onChange={(event) => {
                    setSimilarHigh(Number(event.target.value))
                    setDirty(true)
                  }}
                  type="number"
                  value={similarHigh}
                />
              </label>
              <label className="text-[8px] font-bold">
                Sedang mulai dari
                <input
                  className="mt-[5px] block w-full rounded-[7px] border border-line p-[9px]"
                  onChange={(event) => {
                    setSimilarMedium(Number(event.target.value))
                    setDirty(true)
                  }}
                  type="number"
                  value={similarMedium}
                />
              </label>
            </div>
            {similarHigh <= similarMedium && (
              <div className="mt-[7px] text-[8px] font-bold text-danger">
                Tinggi harus lebih besar dari Sedang.
              </div>
            )}
            <p className="text-[7px] text-muted">Tinggi ≥ 90%, Sedang 80–89%.</p>
          </div>
          <div className="border-t border-line py-[15px]">
            <h3 className="font-heading text-[11px]">Teks ditempel</h3>
            <div className="grid grid-cols-2 gap-3">
              <label className="text-[8px] font-bold">
                Tinggi mulai dari
                <input
                  className="mt-[5px] block w-full rounded-[7px] border border-line p-[9px]"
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
                  className="mt-[5px] block w-full rounded-[7px] border border-line p-[9px]"
                  onChange={(event) => {
                    setPasteMedium(Number(event.target.value))
                    setDirty(true)
                  }}
                  type="number"
                  value={pasteMedium}
                />
              </label>
            </div>
            {pasteHigh <= pasteMedium && (
              <div className="mt-[7px] text-[8px] font-bold text-danger">
                Tinggi harus lebih besar dari Sedang.
              </div>
            )}
            <p className="text-[7px] text-muted">Tinggi &gt; 70%, Sedang 30–70%.</p>
          </div>
          <div className="flex items-center gap-[6px] border-t border-line bg-[#f6f8f7] p-[10px_15px] text-[8px] text-muted">
            Berlaku sebagai nilai awal untuk tugas baru.
          </div>
        </ContentCard>
      </div>

      <div className="mt-[15px] flex justify-end">
        <Button
          disabled={!dirty || invalidThreshold}
          onClick={() => {
            setToast(true)
            setDirty(false)
            window.setTimeout(() => setToast(false), 2200)
          }}
        >
          Simpan perubahan
        </Button>
      </div>

      {toast && (
        <div className="fixed bottom-[22px] left-1/2 z-[100] flex w-max max-w-[calc(100%-28px)] -translate-x-1/2 items-center gap-[9px] rounded-[9px] bg-dark px-[17px] py-[13px] text-[10px] text-white shadow-panel">
          <Icon name="check" size={17} /> Perubahan berhasil disimpan.
        </div>
      )}

      {replaceKey && (
        <Modal variant="compact">
          <header className="mb-[18px] flex items-start justify-between">
            <h2 className="m-0 font-heading text-[18px]">Ganti API key</h2>
            <button
              className="border-0 bg-transparent"
              onClick={() => setReplaceKey(false)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <label className="block text-[10px] font-bold">
            API key baru
            <input
              className="mt-[6px] block w-full rounded-lg border border-line p-[10px]"
              type="password"
            />
          </label>
          <p className="text-[10px] leading-[1.5] text-muted">
            Key disimpan terenkripsi dan tidak dapat dilihat lagi setelah disimpan.
          </p>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setReplaceKey(false)}>
              Batal
            </Button>
            <Button
              onClick={() => {
                setReplaceKey(false)
                setDirty(true)
              }}
            >
              Simpan key
            </Button>
          </div>
        </Modal>
      )}
    </Page>
  )
}
