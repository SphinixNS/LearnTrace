import { useParams } from 'react-router-dom'
import { parseRecordId, paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'

export function SubmitSuccessPage() {
  const { assignmentId } = useParams()
  const id = parseRecordId(assignmentId)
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
        Pengumpulanmu sudah tersimpan di server. Jawaban tidak dapat diubah
        lagi.
      </p>
      <Button
        className="mb-[5px] min-w-[210px]"
        onClick={() =>
          go(id ? paths.student.submitted(id) : paths.student.tasks)
        }
      >
        Lihat jawaban
      </Button>
      <Button
        className="mb-[5px] min-w-[210px]"
        onClick={() => go(paths.student.dashboard)}
        variant="ghost"
      >
        Kembali ke Dashboard
      </Button>
    </div>
  )
}
