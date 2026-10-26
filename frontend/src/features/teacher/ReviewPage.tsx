import { useEffect, useState } from 'react'
import {
  codePaste,
  codeReplay,
  essayReplay,
  indicatorNote,
  questions,
  replayText,
  assignmentTitle,
} from '../../app/data'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge, LevelBadge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { IndicatorNote } from '../../components/app/IndicatorNote'
import { BackLink } from '../../components/app/links'
import { Modal } from '../../components/app/Modal'
import { Page } from '../../components/app/Page'
import { LoadingState, MiniEmpty } from '../../components/app/states'
import { cn } from '../../lib/cn'

const duration = 240

export function ReviewPage() {
  const go = useGo()
  const [section, setSection] = useState<'answer' | 'replay' | 'timeline'>('answer')
  const [activeQuestion, setActiveQuestion] = useState(1)
  const [playing, setPlaying] = useState(false)
  const [replayTime, setReplayTime] = useState(220)
  const [speed, setSpeed] = useState(1)
  const [scores, setScores] = useState([27, 28, 22, 15])
  const [saveState, setSaveState] = useState<'idle' | 'saving' | 'saved' | 'error'>('idle')
  const [summary, setSummary] = useState<
    'idle' | 'loading' | 'success' | 'fallback' | 'error'
  >('idle')
  const [comparison, setComparison] = useState<null | 'student' | 'ai'>(null)
  const [graded, setGraded] = useState(false)
  const [compareState, setCompareState] = useState<'loading' | 'ready' | 'error'>('ready')

  const events = activeQuestion === 1 ? codeReplay : essayReplay
  const activeEvent = [...events].reverse().find((event) => event.t <= replayTime)
  const builtText = replayText(events, replayTime)
  const total = scores.reduce((sum, value) => sum + value, 0)

  useEffect(() => {
    setReplayTime(activeQuestion === 1 ? 220 : 190)
    setPlaying(false)
    setCompareState('loading')
    const timer = window.setTimeout(
      () => setCompareState(activeQuestion === 2 ? 'error' : 'ready'),
      550,
    )
    return () => window.clearTimeout(timer)
  }, [activeQuestion])

  useEffect(() => {
    const saveError = () => saveGrade(true)
    const summaryError = () => setSummary('error')
    const summaryFallback = () => setSummary('fallback')
    window.addEventListener('demo-review-save-error', saveError)
    window.addEventListener('demo-review-summary-error', summaryError)
    window.addEventListener('demo-review-summary-fallback', summaryFallback)
    return () => {
      window.removeEventListener('demo-review-save-error', saveError)
      window.removeEventListener('demo-review-summary-error', summaryError)
      window.removeEventListener('demo-review-summary-fallback', summaryFallback)
    }
  })

  useEffect(() => {
    if (!playing) return
    const timer = window.setInterval(() => {
      setReplayTime((value) => {
        if (value >= duration) {
          setPlaying(false)
          return duration
        }
        return Math.min(duration, value + speed)
      })
    }, 70)
    return () => window.clearInterval(timer)
  }, [playing, speed])

  const makeSummary = () => {
    setSummary('loading')
    window.setTimeout(() => setSummary('success'), 900)
  }

  const saveGrade = (fail = false) => {
    setSaveState('saving')
    window.setTimeout(() => setSaveState(fail ? 'error' : 'saved'), 700)
  }

  const jumpReplay = (time: number) => {
    setSection('replay')
    setReplayTime(time)
  }

  const formatTime = (value: number) =>
    `${Math.floor(value / 60)
      .toString()
      .padStart(2, '0')}:${(value % 60).toString().padStart(2, '0')}`

  return (
    <Page className="max-w-[1500px]">
      <BackLink onClick={() => go(paths.teacher.monitoring)}>
        Kembali ke Monitoring
      </BackLink>

      <div className="mb-[22px] flex items-end justify-between max-[760px]:flex-col max-[760px]:items-start max-[760px]:gap-[13px]">
        <div>
          <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
            TINJAU JAWABAN
          </span>
          <h1 className="mb-1 mt-0 font-heading text-[29px] tracking-[-0.04em]">
            Andi Pratama
          </h1>
          <p className="m-0 text-[11px] text-muted">{assignmentTitle}</p>
        </div>
        <div className="flex items-center gap-[9px] max-[760px]:flex-wrap max-[760px]:items-start">
          <Badge tone="green">Sudah Submit</Badge>
          <span className="text-[9px] text-muted">Dikumpulkan 12 Mei, 09:31</span>
          <LevelBadge level="Tinggi" />
        </div>
        <div className="ml-auto flex gap-[7px] max-[760px]:ml-0 max-[760px]:w-full">
          <Button variant="secondary">Siswa sebelumnya</Button>
          <Button variant="secondary">Siswa berikutnya</Button>
        </div>
      </div>

      <IndicatorNote
        className="ml-auto max-w-[560px] max-[760px]:ml-0"
        compact
      >
        <Icon name="info" size={15} />
        <span>{indicatorNote}</span>
      </IndicatorNote>

      <div className="mt-3 grid grid-cols-[minmax(0,1fr)_390px] gap-4 max-[1080px]:grid-cols-1">
        <main className="min-w-0 overflow-hidden rounded-[11px] border border-line bg-surface">
          <div className="flex gap-2 overflow-x-auto border-b border-line bg-[#f6f8f7] p-[11px_20px]">
            {questions.map((question, index) => (
              <button
                className={cn(
                  'flex shrink-0 items-center gap-[7px] rounded-[7px] border p-[7px_10px]',
                  activeQuestion === index
                    ? 'border-brand bg-brand text-white'
                    : 'border-line bg-surface',
                )}
                key={question.prompt}
                onClick={() => setActiveQuestion(index)}
                type="button"
              >
                <span className="font-extrabold">{index + 1}</span>
                <Icon
                  name={
                    question.kind === 'Kode'
                      ? 'clipboard'
                      : question.kind === 'Query'
                        ? 'chart'
                        : 'task'
                  }
                  size={15}
                />
                <small className="text-[8px]">{question.kind}</small>
              </button>
            ))}
          </div>

          <section className="p-[20px_23px_12px]">
            <div className="flex items-center gap-2">
              <span className="font-heading text-[9px] font-extrabold tracking-[0.12em] text-brand">
                SOAL {activeQuestion + 1}
              </span>
              <Badge tone="blue">{questions[activeQuestion].kind}</Badge>
              <b className="ml-auto text-[9px] text-muted">
                {questions[activeQuestion].weight} poin
              </b>
            </div>
            <h2 className="my-3 mb-[6px] font-heading text-[17px] leading-[1.45]">
              {questions[activeQuestion].prompt}
            </h2>
          </section>

          <div className="flex gap-1 border-t border-line px-[19px]">
            {(
              [
                ['answer', 'Jawaban'],
                ['replay', 'Replay'],
                ['timeline', 'Linimasa Sesi'],
              ] as const
            ).map((item) => (
              <button
                className={cn(
                  'flex items-center gap-[7px] border-0 border-b-2 border-transparent bg-transparent px-[10px] pb-[13px] pt-[15px] text-[10px] font-bold',
                  section === item[0]
                    ? 'border-brand text-brand'
                    : 'text-muted',
                )}
                key={item[0]}
                onClick={() => setSection(item[0])}
                type="button"
              >
                {item[1]}
              </button>
            ))}
          </div>

          {section === 'answer' && (
            <section className="min-h-[390px] p-[22px]">
              <div className="mb-[13px] flex justify-end gap-[14px]">
                <span className="flex items-center gap-[5px] text-[8px] text-muted">
                  <i className="h-[10px] w-[10px] rounded-[2px] border border-line bg-surface" />{' '}
                  Diketik
                </span>
                <span className="flex items-center gap-[5px] text-[8px] text-muted">
                  <i className="h-[10px] w-[10px] rounded-[2px] border border-[#ead68c] bg-[#fff0ba]" />{' '}
                  Ditempel
                </span>
              </div>
              {activeQuestion === 0 && (
                <div className="min-h-[290px] rounded-[9px] border border-line bg-[#fafcfb] p-[25px] text-[13px] leading-[1.9]">
                  Array menyimpan elemen secara berurutan di memori sehingga akses
                  indeks cepat.{' '}
                  <mark
                    className="cursor-help rounded-[3px] border-b border-[#e2c85d] bg-[#fff0ba] p-[2px] text-inherit"
                    title="Ditempel 03:12, 117 karakter"
                  >
                    Linked list menyimpan elemen sebagai node yang saling
                    terhubung, sehingga penambahan dan penghapusan lebih fleksibel.
                  </mark>{' '}
                  Array tepat untuk data tetap, sedangkan linked list untuk data
                  yang sering berubah.
                </div>
              )}
              {activeQuestion === 1 && (
                <div className="grid min-h-[290px] grid-cols-[42px_1fr] overflow-hidden rounded-[9px] bg-[#17231e] text-[#d8e8e1]">
                  <div className="flex min-h-[290px] flex-col border-r border-[#2c3c35] px-[11px] py-[15px] text-right font-mono text-[11px] leading-[1.75] text-[#63746c]">
                    <span>1</span>
                    <span>2</span>
                  </div>
                  <pre className="m-0 overflow-x-auto whitespace-pre-wrap p-[17px] font-mono text-[12px] leading-[1.8]">
                    <mark
                      className="rounded-[3px] border-b border-[#e2c85d] bg-[#fff0ba] p-[2px] text-inherit"
                      title={`Ditempel 03:12, ${codePaste.length} karakter`}
                    >
                      {codePaste}
                    </mark>
                  </pre>
                </div>
              )}
              {activeQuestion === 2 && (
                <div className="grid min-h-[290px] grid-cols-[42px_1fr] overflow-hidden rounded-[9px] bg-[#17231e] text-[#d8e8e1]">
                  <div className="flex min-h-[290px] flex-col border-r border-[#2c3c35] px-[11px] py-[15px] text-right font-mono text-[11px] leading-[1.75] text-[#63746c]">
                    {[1, 2, 3, 4, 5].map((line) => (
                      <span key={line}>{line}</span>
                    ))}
                  </div>
                  <pre className="m-0 overflow-x-auto whitespace-pre-wrap p-[17px] font-mono text-[12px] leading-[1.8]">
                    SELECT s.nama, AVG(n.nilai) AS rata_rata{'\n'}
                    <mark
                      className="rounded-[3px] border-b border-[#e2c85d] bg-[#fff0ba] p-[2px] text-inherit"
                      title="Ditempel 04:20, 93 karakter"
                    >
                      FROM siswa s{'\n'}JOIN nilai n ON n.siswa_id = s.id{'\n'}
                      GROUP BY s.id, s.nama{'\n'}ORDER BY rata_rata DESC;
                    </mark>
                  </pre>
                </div>
              )}
              {activeQuestion === 3 && (
                <div className="flex items-center justify-between rounded-[9px] border border-line bg-[#fafcfb] p-[24px]">
                  <div>
                    <span className="block text-[9px] text-muted">
                      Jawaban siswa
                    </span>
                    <strong className="mt-1 block font-heading text-[19px]">
                      O(log n)
                    </strong>
                  </div>
                  <Badge tone="green">
                    <Icon name="check" size={14} /> Cocok dengan kunci
                  </Badge>
                </div>
              )}
            </section>
          )}

          {section === 'replay' && (
            <section className="grid min-h-[440px] grid-cols-[minmax(0,1fr)_205px] max-[760px]:grid-cols-1">
              <div className="min-w-0 border-r border-line p-[18px] max-[760px]:border-b max-[760px]:border-r-0">
                <div
                  className={cn(
                    'min-h-[310px] overflow-auto whitespace-pre-wrap rounded-[8px] border border-line bg-[#fafcfb] p-[22px] font-body text-[12px] leading-[1.8]',
                    (activeQuestion === 1 || activeQuestion === 2) &&
                      'bg-[#17231e] font-mono text-[#d8e8e1]',
                    activeEvent?.type === 'paste' && 'shadow-[inset_0_0_0_2px_#e5c95e]',
                  )}
                >
                  {builtText || (
                    <span className="italic text-muted">Jawaban belum dimulai.</span>
                  )}
                  <i
                    className={cn(
                      'ml-[2px] inline-block h-[17px] w-[2px] animate-pulse bg-brand align-middle',
                      (activeQuestion === 1 || activeQuestion === 2) && 'bg-[#9ed3bc]',
                    )}
                  />
                </div>
                <div className="flex flex-wrap items-center gap-2 pt-[13px] pb-2">
                  <button
                    className="flex min-w-[56px] items-center gap-[5px] rounded-[7px] border-0 bg-brand p-[7px_9px] text-[9px] font-bold text-white"
                    onClick={() => setPlaying((value) => !value)}
                    type="button"
                  >
                    {playing ? (
                      'Jeda'
                    ) : (
                      <>
                        <Icon name="play" size={16} /> Putar
                      </>
                    )}
                  </button>
                  <time className="font-mono text-[8px] text-muted">
                    {formatTime(replayTime)}
                  </time>
                  <div className="relative min-w-[150px] flex-1">
                    <input
                      aria-label="Waktu replay"
                      className="block w-full accent-brand"
                      max={duration}
                      min="0"
                      onChange={(event) => setReplayTime(Number(event.target.value))}
                      type="range"
                      value={replayTime}
                    />
                    {events
                      .filter(
                        (event) => event.type === 'paste' || event.type === 'blur',
                      )
                      .map((event) => (
                        <i
                          className={cn(
                            'pointer-events-none absolute top-[3px] h-3 w-[3px] rounded-[2px]',
                            event.type === 'paste' ? 'bg-[#d9b633]' : 'bg-[#8d9893]',
                          )}
                          key={`${event.t}-${event.type}`}
                          style={{ left: `${(event.t / duration) * 100}%` }}
                        />
                      ))}
                  </div>
                  <time className="font-mono text-[8px] text-muted">04:00</time>
                  <div className="flex rounded-[6px] bg-[#edf1ef] p-[2px]">
                    {[1, 2, 4, 8].map((value) => (
                      <button
                        className={cn(
                          'rounded-[4px] border-0 bg-transparent p-1 text-[7px]',
                          speed === value && 'bg-surface font-extrabold text-brand',
                        )}
                        key={value}
                        onClick={() => setSpeed(value)}
                        type="button"
                      >
                        {value}x
                      </button>
                    ))}
                  </div>
                </div>
                <div className="flex justify-center gap-[13px]">
                  <span className="flex items-center gap-[4px] text-[7px] text-muted">
                    <i className="h-2 w-[3px] rounded-[2px] bg-[#d9b633]" /> Tempel
                  </span>
                  <span className="flex items-center gap-[4px] text-[7px] text-muted">
                    <i className="h-2 w-[3px] rounded-[2px] bg-[#8d9893]" /> Pindah
                    tab / blur
                  </span>
                </div>
              </div>

              <aside className="max-h-[440px] overflow-y-auto p-[17px_10px] max-[760px]:max-h-[260px]">
                <span className="mb-[6px] block px-[7px] font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                  EVENT SOAL
                </span>
                {events.map((event) => (
                  <button
                    className={cn(
                      'grid w-full grid-cols-[33px_auto_1fr] items-start gap-[6px] rounded-[7px] border-0 bg-transparent p-[9px_7px] text-left',
                      activeEvent === event && 'bg-brand-soft',
                    )}
                    key={`${event.t}-${event.type}`}
                    onClick={() => setReplayTime(event.t)}
                    type="button"
                  >
                    <time className="mt-[2px] font-mono text-[8px] text-muted">
                      {formatTime(event.t)}
                    </time>
                    <span
                      className={cn(
                        'mt-[3px] h-[7px] w-[7px] rounded-full bg-brand',
                        event.type === 'paste' && 'bg-[#d9b633]',
                        (event.type === 'blur' || event.type === 'focus') &&
                          'bg-[#8d9893]',
                        event.type === 'delete' && 'bg-[#bd7b70]',
                      )}
                    />
                    <span>
                      <b className="block text-[8px]">
                        {event.type === 'paste'
                          ? 'Teks ditempel'
                          : event.type === 'blur'
                            ? 'Tab disembunyikan'
                            : event.type === 'focus'
                              ? 'Kembali ke tugas'
                              : event.type === 'delete'
                                ? 'Teks dihapus'
                                : 'Mengetik'}
                      </b>
                      <small className="mt-[2px] block text-[7px] leading-[1.4] text-muted">
                        {event.label}
                      </small>
                    </span>
                  </button>
                ))}
              </aside>
            </section>
          )}

          {section === 'timeline' && (
            <section className="p-[22px]">
              {[
                ['09:02', 'Mulai mengerjakan', 'Sesi tugas dibuka dari perangkat siswa.'],
                ['09:05', 'Pindah ke soal 2', 'Editor kode dibuka.'],
                ['09:08', 'Tab disembunyikan', 'Durasi 2 menit 10 detik.'],
                [
                  '09:10',
                  `Tempel ${codePaste.length} karakter di soal 2`,
                  'Teks masuk dalam satu peristiwa tempel.',
                ],
                ['09:14', 'Kembali ke soal 1', 'Editor essay dibuka.'],
                ['09:24', 'Pindah ke soal 4', 'Jawaban singkat diisi.'],
                ['09:31', 'Submit', 'Jawaban dikumpulkan ke server.'],
              ].map((item, index, list) => (
                <article
                  className="grid min-h-[67px] grid-cols-[50px_auto_1fr] gap-[13px]"
                  key={item[0]}
                >
                  <time className="pt-[2px] font-mono text-[9px] text-muted">
                    {item[0]}
                  </time>
                  <span className="relative h-[13px] w-[13px] rounded-full border-4 border-brand-soft bg-brand">
                    {index < list.length - 1 && (
                      <i className="absolute left-[2px] top-[10px] h-[52px] w-px bg-line" />
                    )}
                  </span>
                  <div>
                    <b className="text-[10px]">{item[1]}</b>
                    <p className="mb-0 mt-[3px] text-[8px] text-muted">{item[2]}</p>
                  </div>
                </article>
              ))}
            </section>
          )}
        </main>

        <aside className="flex min-w-0 flex-col gap-3 max-[1080px]:grid max-[1080px]:grid-cols-2 max-[760px]:flex">
          <section className="overflow-hidden rounded-[11px] border border-line bg-surface p-[18px]">
            <div className="mb-3 flex items-center justify-between">
              <div>
                <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                  INDIKATOR
                </span>
                <h2 className="m-0 font-heading text-[15px]">
                  Soal {activeQuestion + 1}
                </h2>
              </div>
              <LevelBadge
                level={
                  activeQuestion === 1
                    ? 'Tinggi'
                    : activeQuestion === 0
                      ? 'Sedang'
                      : 'Rendah'
                }
              />
            </div>
            <div className="flex h-[7px] overflow-hidden rounded-full bg-[#f4e8bd]">
              <i
                className="h-full bg-brand"
                style={{ width: `${activeQuestion === 1 ? 18 : 66}%` }}
              />
              <em className="h-full flex-1 bg-[#dfbd41]" />
            </div>
            <div className="my-[7px] mb-[13px] flex justify-between">
              <span className="text-[8px] text-muted">
                Diketik <b className="text-ink">{activeQuestion === 1 ? '18%' : '66%'}</b>
              </span>
              <span className="text-[8px] text-muted">
                Ditempel <b className="text-ink">{activeQuestion === 1 ? '82%' : '34%'}</b>
              </span>
            </div>
            <div className="mb-3 grid grid-cols-2">
              {[
                ['Tempelan', activeQuestion === 1 ? '2 kali' : '1 kali'],
                [
                  'Terbesar',
                  activeQuestion === 1 ? `${codePaste.length} karakter` : '117 karakter',
                ],
                ['Kecepatan ketik', '126 karakter/menit'],
                ['Jeda panjang', '3 kali'],
                ['Rasio koreksi', '8%'],
                ['Keluar tab', '4 kali · 3m 24d'],
              ].map(([label, value], index) => (
                <div
                  className={cn(
                    'border-b border-line p-[9px_4px]',
                    index % 2 === 0 && 'border-r border-line',
                  )}
                  key={label}
                >
                  <span className="block text-[7px] text-muted">{label}</span>
                  <b className="mt-[2px] block text-[9px]">{value}</b>
                </div>
              ))}
              <div className="col-span-2 border-b border-line p-[9px_4px]">
                <span className="block text-[7px] text-muted">
                  Keluar tab sebelum tempel
                </span>
                <b className="mt-[2px] block text-[9px]">
                  {activeQuestion === 1 ? 'Ya' : 'Tidak'}
                </b>
              </div>
            </div>
            <IndicatorNote compact>
              <Icon name="info" size={15} />
              <span>{indicatorNote}</span>
            </IndicatorNote>
          </section>

          <section className="overflow-hidden rounded-[11px] border border-line bg-surface p-[18px]">
            <div className="mb-3 flex items-center justify-between">
              <div>
                <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                  RINGKASAN PROSES
                </span>
                <h2 className="m-0 font-heading text-[15px]">Narasi metrik</h2>
              </div>
              {summary !== 'loading' && (
                <Button
                  className="min-h-[31px] px-[9px] text-[8px]"
                  onClick={makeSummary}
                  variant="secondary"
                >
                  Buat Ringkasan
                </Button>
              )}
            </div>
            {summary === 'idle' && (
              <MiniEmpty icon="clipboard">
                Buat narasi netral dari metrik proses soal ini.
              </MiniEmpty>
            )}
            {summary === 'loading' && (
              <LoadingState>Menyusun ringkasan metrik...</LoadingState>
            )}
            {summary === 'success' && (
              <div className="rounded-lg bg-[#f6f8f7] p-3">
                <p className="mb-[9px] text-[9px] leading-[1.65]">
                  Pada soal 2, 82% teks masuk lewat 2 kali tempel (menit 03:12 dan
                  03:14), berukuran 79 dan 29 karakter. Sebelum tempel pertama,
                  siswa keluar dari tab selama 2 menit 10 detik. Pola ini konsisten
                  dengan teks yang disalin dari sumber lain, tetapi tidak
                  membuktikan sumbernya. Disarankan memeriksa replay.
                </p>
                <b className="mb-1 block text-[8px]">Bukti terkait</b>
                <button
                  className="block cursor-pointer border-0 bg-transparent p-[3px_0] text-left text-[8px] text-brand"
                  onClick={() => jumpReplay(192)}
                  type="button"
                >
                  03:12 · Tempel {codePaste.length} karakter
                </button>
                <button
                  className="block cursor-pointer border-0 bg-transparent p-[3px_0] text-left text-[8px] text-brand"
                  onClick={() => jumpReplay(62)}
                  type="button"
                >
                  01:02 · Tab disembunyikan
                </button>
              </div>
            )}
            {summary === 'fallback' && (
              <div className="rounded-lg bg-[#f6f8f7] p-3">
                <Badge className="mb-2" tone="amber">
                  Ringkasan templat
                </Badge>
                <p className="text-[9px] leading-[1.65]">
                  Layanan AI tidak tersedia. Terdapat 2 peristiwa tempel dengan
                  total 82% isi jawaban dan 1 peristiwa keluar tab sebelum tempel
                  pertama. Periksa replay untuk konteks.
                </p>
              </div>
            )}
            {summary === 'error' && (
              <div className="rounded-lg bg-[#fbf0f1] p-3 text-[#8b4f5c]">
                <b className="text-[9px]">Ringkasan tidak dapat dibuat.</b>
                <p className="mb-[9px] mt-[3px] text-[8px]">
                  Coba kembali atau gunakan ringkasan templat.
                </p>
                <Button onClick={makeSummary} variant="secondary">
                  Coba lagi
                </Button>
              </div>
            )}
            <small className="mt-[9px] block text-[7px] text-muted">
              AI hanya menerima angka metrik, bukan teks jawaban.
            </small>
          </section>

          <section className="overflow-hidden rounded-[11px] border border-line bg-surface p-[18px]">
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              KEMIRIPAN DENGAN SISWA LAIN
            </span>
            {activeQuestion === 3 ? (
              <MiniEmpty>
                Jawaban Singkat tidak disertakan dalam perbandingan kemiripan.
              </MiniEmpty>
            ) : compareState === 'loading' ? (
              <LoadingState>Memuat perbandingan...</LoadingState>
            ) : activeQuestion === 2 ? (
              compareState === 'error' ? (
                <div className="rounded-lg bg-[#fbf0f1] p-3 text-[#8b4f5c]">
                  <b className="text-[9px]">Perbandingan gagal dimuat.</b>
                  <Button
                    className="mt-2"
                    onClick={() => setCompareState('ready')}
                    variant="secondary"
                  >
                    Coba lagi
                  </Button>
                </div>
              ) : (
                <MiniEmpty>Tidak ada jawaban dengan kemiripan tinggi.</MiniEmpty>
              )
            ) : (
              <div>
                <article className="grid grid-cols-[1fr_auto] items-center gap-[7px] border-t border-line py-[10px]">
                  <div>
                    <b className="block text-[9px]">
                      {activeQuestion === 1 ? 'Maya Ananda' : 'Siti Nurhaliza'}
                    </b>
                    <span className="block text-[8px] text-muted">
                      {activeQuestion === 1 ? '93%' : '84%'} kemiripan
                    </span>
                  </div>
                  <LevelBadge level={activeQuestion === 1 ? 'Tinggi' : 'Sedang'} />
                  <button
                    className="col-span-2 cursor-pointer border-0 bg-transparent p-0 text-left text-[8px] text-brand"
                    onClick={() => setComparison('student')}
                    type="button"
                  >
                    Lihat bagian yang sama
                  </button>
                </article>
                {activeQuestion === 1 && (
                  <div className="flex items-start gap-[7px] rounded-[7px] bg-amber-soft p-[9px] text-amber">
                    <Icon name="clipboard" size={16} />
                    <span className="text-[8px] leading-[1.45]">
                      <b className="block text-[8px]">Teks tempelan identik</b>
                      Andi dan Maya sama-sama menempel paragraf yang sama pada soal
                      2.
                    </span>
                  </div>
                )}
              </div>
            )}
            <p className="my-[10px] text-[7px] leading-[1.45] text-muted">
              Kemiripan menunjukkan kesamaan teks dan perlu ditinjau dalam konteks
              proses pengerjaan.
            </p>
            <IndicatorNote compact>
              <Icon name="info" size={15} />
              <span>{indicatorNote}</span>
            </IndicatorNote>
          </section>

          <section className="overflow-hidden rounded-[11px] border border-line bg-surface p-[18px]">
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              PERBANDINGAN DENGAN JAWABAN REFERENSI AI
            </span>
            {activeQuestion === 3 ? (
              <MiniEmpty>
                Jawaban Singkat tidak dibandingkan dengan referensi AI.
              </MiniEmpty>
            ) : compareState === 'loading' ? (
              <LoadingState>Memuat referensi...</LoadingState>
            ) : activeQuestion === 2 && compareState === 'error' ? (
              <div className="rounded-lg bg-[#fbf0f1] p-3 text-[#8b4f5c]">
                <b className="text-[9px]">Referensi tidak dapat dimuat.</b>
                <p className="mb-[9px] mt-[3px] text-[8px]">
                  Data pembanding sementara tidak tersedia.
                </p>
                <Button
                  onClick={() => setCompareState('ready')}
                  variant="secondary"
                >
                  Coba lagi
                </Button>
              </div>
            ) : (
              <div>
                {[
                  ['NusaText', '72%'],
                  ['Cakra AI', '68%'],
                  ['RuangLM', '61%'],
                  ['Aksara Pro', '58%'],
                  ['Lentera', '44%'],
                ].map((model) => (
                  <article
                    className="flex items-center justify-between border-t border-line py-2"
                    key={model[0]}
                  >
                    <span>
                      <b className="block text-[9px]">{model[0]}</b>
                      <small className="mt-[2px] block text-[7px] text-muted">
                        {model[1]} kemiripan
                      </small>
                    </span>
                    <button
                      className="cursor-pointer border-0 bg-transparent text-[7px] font-bold text-brand"
                      onClick={() => setComparison('ai')}
                      type="button"
                    >
                      Lihat perbandingan
                    </button>
                  </article>
                ))}
              </div>
            )}
            <p className="my-[10px] text-[7px] leading-[1.45] text-muted">
              Referensi dibuat saat tugas diterbitkan. Jawaban benar yang umum
              wajar mirip; gunakan bersama indikator lain. Referensi tidak
              mencakup semua model AI yang mungkin dipakai siswa.
            </p>
            <IndicatorNote compact>
              <Icon name="info" size={15} />
              <span>{indicatorNote}</span>
            </IndicatorNote>
          </section>

          <section className="overflow-hidden rounded-[11px] border border-line bg-surface p-[18px] max-[1080px]:col-span-2">
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              PENILAIAN
            </span>
            <h2 className="mb-[15px] mt-1 font-heading text-[18px]">
              Nilai per soal
            </h2>
            <div>
              {questions.map((question, index) => (
                <label
                  className="flex items-center justify-between gap-[10px] border-t border-line py-[11px]"
                  key={question.prompt}
                >
                  <span className="max-w-[220px]">
                    <b className="block text-[10px]">Soal {index + 1}</b>
                    <small className="mt-[2px] block text-[8px] text-muted">
                      {question.kind} · maks. {question.weight}
                    </small>
                    {index === 3 && (
                      <Badge className="mt-[5px] whitespace-normal" tone="green">
                        Dinilai otomatis (cocok kunci)
                      </Badge>
                    )}
                  </span>
                  <input
                    className="w-[58px] rounded-[7px] border border-line p-[7px] text-center"
                    max={question.weight}
                    min="0"
                    onChange={(event) =>
                      setScores((current) =>
                        current.map((score, scoreIndex) =>
                          scoreIndex === index
                            ? Number(event.target.value)
                            : score,
                        ),
                      )
                    }
                    type="number"
                    value={scores[index]}
                  />
                </label>
              ))}
            </div>
            {questions.map((question, index) => (
              <label
                className="block text-[10px] font-bold"
                key={`feedback-${question.prompt}`}
              >
                <span>Feedback Soal {index + 1}</span>
                <textarea
                  className="mt-[7px] w-full resize-y rounded-lg border border-line p-[10px] text-[10px] leading-[1.5]"
                  defaultValue={
                    index === 0
                      ? 'Penjelasan konsep jelas dan contoh sudah sesuai.'
                      : index === 1
                        ? 'Logika fungsi benar. Tambahkan docstring singkat.'
                        : index === 2
                          ? 'Relasi dan pengurutan data sudah tepat.'
                          : 'Jawaban singkat sesuai dengan kunci.'
                  }
                  rows={3}
                />
              </label>
            ))}
            <label className="block text-[10px] font-bold">
              <span>Feedback umum</span>
              <textarea
                className="mt-[7px] w-full resize-y rounded-lg border border-line p-[10px] text-[10px] leading-[1.5]"
                defaultValue="Pemahaman konsep sudah kuat. Perhatikan konsistensi penamaan agar jawaban lebih mudah dibaca."
                rows={4}
              />
            </label>
            <div className="my-2 mb-[15px] flex items-center justify-between rounded-lg bg-brand-soft p-[13px]">
              <span className="text-[9px]">Nilai total</span>
              <b className="font-heading text-[22px] text-brand">
                {total} <small className="text-[9px] text-muted">/ 100</small>
              </b>
            </div>
            <p
              className={cn(
                'my-[10px] rounded-[7px] p-[9px] text-[9px]',
                graded ? 'bg-brand-soft text-brand' : 'bg-[#f4f6f5] text-muted',
              )}
            >
              {graded
                ? 'Nilai dan feedback sekarang terlihat oleh siswa'
                : 'Belum terlihat oleh siswa'}
            </p>
            {saveState === 'saving' && (
              <LoadingState compact>Menyimpan nilai...</LoadingState>
            )}
            {saveState === 'saved' && (
              <div className="mb-2 flex items-center gap-[6px] rounded-[7px] bg-brand-soft p-[9px] text-[9px] text-brand">
                <Icon name="check" size={17} /> Nilai berhasil disimpan.
              </div>
            )}
            {saveState === 'error' && (
              <div className="mb-2 rounded-lg bg-[#fbf0f1] p-[12px] text-[#8b4f5c]">
                <b className="text-[9px]">Nilai gagal disimpan.</b>
                <button
                  className="ml-[6px] cursor-pointer border-0 bg-transparent text-[8px] font-bold text-inherit underline"
                  onClick={() => saveGrade()}
                  type="button"
                >
                  Coba lagi
                </button>
              </div>
            )}
            <Button
              className="w-full"
              disabled={saveState === 'saving'}
              onClick={() => saveGrade()}
            >
              <Icon name="save" size={17} /> {graded ? 'Perbarui Nilai' : 'Simpan Nilai'}
            </Button>
            {!graded && (
              <Button
                className="mt-2 w-full"
                onClick={() => {
                  setGraded(true)
                  setSaveState('saved')
                }}
              >
                <Icon name="check" size={17} /> Tandai Selesai Dinilai
              </Button>
            )}
          </section>
        </aside>
      </div>

      {comparison && (
        <Modal onClose={() => setComparison(null)} variant="comparison">
          <header className="flex items-start justify-between">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                PERBANDINGAN TEKS
              </span>
              <h2 className="my-1 mb-4 font-heading text-[18px]">
                {comparison === 'student'
                  ? 'Andi Pratama dan Maya Ananda'
                  : 'Jawaban siswa dan referensi NusaText'}
              </h2>
            </div>
            <button
              className="border-0 bg-transparent"
              onClick={() => setComparison(null)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <div className="mb-[13px] grid grid-cols-2 max-[760px]:grid-cols-1">
            <article className="min-w-0 border border-line p-4 max-[760px]:rounded-t-lg max-[760px]:rounded-b-none rounded-l-lg">
              <span className="font-heading text-[8px] font-extrabold tracking-[0.1em] text-muted">
                JAWABAN ANDI
              </span>
              <pre className="overflow-x-auto whitespace-pre-wrap font-mono text-[11px] leading-[1.7]">
                def hitung_genap(angka):{'\n'}{' '}
                <mark className="rounded-[3px] border-b border-[#e2c85d] bg-[#fff0ba] p-[2px] text-inherit">
                  return sum(1 for nilai in angka if nilai % 2 == 0)
                </mark>
              </pre>
            </article>
            <article className="min-w-0 border border-l-0 border-line p-4 max-[760px]:rounded-b-lg max-[760px]:rounded-t-none max-[760px]:border-l max-[760px]:border-t-0 rounded-r-lg">
              <span className="font-heading text-[8px] font-extrabold tracking-[0.1em] text-muted">
                {comparison === 'student' ? 'JAWABAN MAYA' : 'REFERENSI AI'}
              </span>
              <pre className="overflow-x-auto whitespace-pre-wrap font-mono text-[11px] leading-[1.7]">
                def hitung_genap(angka):{'\n'}{' '}
                <mark className="rounded-[3px] border-b border-[#e2c85d] bg-[#fff0ba] p-[2px] text-inherit">
                  return sum(1 for nilai in angka if nilai % 2 == 0)
                </mark>
              </pre>
            </article>
          </div>
          <IndicatorNote compact>
            <Icon name="info" size={15} />
            <span>{indicatorNote}</span>
          </IndicatorNote>
        </Modal>
      )}
    </Page>
  )
}
