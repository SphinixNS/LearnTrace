import { api } from './api'
import { endpoints } from './endpoints'
import type {
  TeacherSimilarityItem,
  TeacherSimilarityListResponse,
  TeacherSubmissionRow,
} from './types'

const PAGE_LIMIT = 100

export async function listAllTeacherSimilarities(
  assignmentId: number,
  signal: AbortSignal,
): Promise<TeacherSimilarityItem[]> {
  const items: TeacherSimilarityItem[] = []
  let page = 1
  let totalPages = 1

  while (page <= totalPages && !signal.aborted) {
    const query = new URLSearchParams({
      page: String(page),
      limit: String(PAGE_LIMIT),
    })
    const result = await api.get<TeacherSimilarityListResponse>(
      `${endpoints.teacher.assignmentSimilarities(assignmentId)}?${query}`,
      { signal },
    )
    items.push(...result.items)
    totalPages = Math.max(1, Math.ceil(result.total / PAGE_LIMIT))
    page += 1
  }

  return items
}

export async function findTeacherSubmissionId(
  assignmentId: number,
  studentId: number,
  signal: AbortSignal,
): Promise<number | null> {
  let page = 1
  let totalPages = 1

  while (page <= totalPages && !signal.aborted) {
    const query = new URLSearchParams({
      page: String(page),
      limit: String(PAGE_LIMIT),
    })
    const result = await api.get<{
      items: TeacherSubmissionRow[]
      total: number
      page: number
      limit: number
    }>(
      `${endpoints.teacher.assignmentSubmissions(assignmentId)}?${query}`,
      { signal },
    )
    const student = result.items.find((row) => row.student_id === studentId)
    if (student?.submission_id != null) return student.submission_id
    totalPages = Math.max(1, Math.ceil(result.total / PAGE_LIMIT))
    page += 1
  }

  return null
}
