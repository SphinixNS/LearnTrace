import type { Status, Tone } from './types'

export function statusTone(status: Status): Tone {
  if (status === 'Sedang Dikerjakan') return 'blue'
  if (status === 'Sudah Submit') return 'purple'
  if (status === 'Sudah Dinilai') return 'green'
  return 'neutral'
}
