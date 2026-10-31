import { paths } from './paths'
import type { Status } from './types'

export function studentTaskTarget(
  status: Status,
  assignmentId: number,
  submissionId: number,
): string {
  if (status === 'Sudah Dinilai') return paths.student.result(submissionId)
  if (status === 'Sudah Submit') return paths.student.submitted(assignmentId)
  if (status === 'Ditutup') return paths.student.closed(assignmentId)
  return paths.student.assignment(assignmentId)
}
