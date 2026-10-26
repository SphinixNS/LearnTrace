import { paths } from './paths'
import type { Status } from './types'

export function studentTaskTarget(status: Status): string {
  if (status === 'Sudah Dinilai') return paths.student.result
  if (status === 'Sudah Submit') return paths.student.submitted
  if (status === 'Ditutup') return paths.student.closed
  return paths.student.assignment
}
