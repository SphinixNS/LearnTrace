import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'

export function SubmitSuccessPage() {
  const go = useGo()

  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-page p-[25px] text-center">
      <span className="mb-5 flex h-[76px] w-[76px] items-center justify-center rounded-full border border-[#c9e1d5] bg-brand-soft text-brand">
        <Icon name="check" size={34} />
      </span>
      <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
        BERHASIL DIKUMPULKAN
      </span>
      <h1 className="my-1 mb-2 font-heading text-[32px] tracking-[-0.04em]">
        Tugas berhasil dikumpulkan
      </h1>
      <p className="max-w-[470px] text-[12px] text-muted">
        Jawabanmu sudah dikirim kepada Dr. Budi Santoso dan tidak dapat diubah
        lagi.
      </p>
      <div className="my-[14px] mb-5 rounded-[10px] border border-line bg-surface p-[17px_25px]">
        <b className="block font-heading text-[12px]">
          Latihan Struktur Kontrol dan Perulangan
        </b>
        <span className="mt-[3px] block text-[9px] text-muted">
          Kelas A · Pemrograman Dasar
        </span>
        <small className="mt-[3px] block text-[9px] text-muted">
          Dikumpulkan 12 Mei, 14:48
        </small>
      </div>
      <Button
        className="mb-[5px] min-w-[210px]"
        onClick={() => go(paths.student.tasks)}
      >
        Kembali ke Tugas Saya
      </Button>
      <Button
        className="mb-[5px] min-w-[210px]"
        onClick={() => go(paths.student.dashboard)}
        variant="ghost"
      >
        Ke Dashboard
      </Button>
    </div>
  )
}
