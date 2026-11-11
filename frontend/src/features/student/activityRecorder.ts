import { api } from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type { ActivityEventInput, ActivityType } from '../../lib/types'

type ActivityBatchResponse = {
  accepted: number
  skipped: number
  last_seq: number
}

type StoredQueue = {
  nextSeq: number
  sessionStarted: boolean
  events: ActivityEventInput[]
}

const maxActivityPayloadBytes = 64 * 1024

function isStoredQueue(value: unknown): value is StoredQueue {
  if (!value || typeof value !== 'object') return false
  const queue = value as Partial<StoredQueue>
  if (
    Number.isSafeInteger(queue.nextSeq) &&
    (queue.nextSeq ?? 0) > 0 &&
    typeof queue.sessionStarted === 'boolean' &&
    Array.isArray(queue.events)
  ) {
    let previousSeq = 0
    for (const event of queue.events) {
      if (
        !event ||
        !Number.isSafeInteger(event.seq) ||
        event.seq <= previousSeq ||
        event.seq >= queue.nextSeq! ||
        ![
          'type',
          'delete',
          'paste',
          'drop',
          'blur',
          'focus',
          'tab_hidden',
          'tab_visible',
          'session_start',
          'question_switch',
          'submit',
        ].includes(event.type) ||
        !Number.isSafeInteger(event.client_offset_ms) ||
        event.client_offset_ms < 0
      ) {
        return false
      }
      previousSeq = event.seq
    }
    return true
  }
  return false
}

function isBatchResponse(value: unknown): value is ActivityBatchResponse {
  if (!value || typeof value !== 'object') return false
  const response = value as Partial<ActivityBatchResponse>
  return (
    Number.isSafeInteger(response.accepted) &&
    (response.accepted ?? -1) >= 0 &&
    Number.isSafeInteger(response.skipped) &&
    (response.skipped ?? -1) >= 0 &&
    Number.isSafeInteger(response.last_seq) &&
    (response.last_seq ?? -1) >= 0
  )
}

export class ActivityRecorder {
  readonly submissionId: number
  private readonly storageKey: string
  private readonly sessionStartedAtPerformance: number
  private state: StoredQueue
  private flushInFlight: Promise<void> | null = null

  constructor(submissionId: number, startedAt: string) {
    const startedAtMs = Date.parse(startedAt)
    if (!Number.isFinite(startedAtMs)) {
      throw new Error('Waktu mulai pengerjaan dari server tidak valid.')
    }

    this.submissionId = submissionId
    this.storageKey = `learntrace:activity:${submissionId}`
    this.sessionStartedAtPerformance =
      performance.now() - Math.max(0, Date.now() - startedAtMs)

    const stored = sessionStorage.getItem(this.storageKey)
    if (stored === null) {
      this.state = { nextSeq: 1, sessionStarted: false, events: [] }
    } else {
      let parsed: unknown
      try {
        parsed = JSON.parse(stored)
      } catch {
        throw new Error('Antrean aktivitas tersimpan tidak dapat dibaca.')
      }
      if (!isStoredQueue(parsed)) {
        throw new Error('Format antrean aktivitas tersimpan tidak valid.')
      }
      this.state = parsed
    }

    if (!this.state.sessionStarted) {
      this.state = { ...this.state, sessionStarted: true }
      this.append('session_start', null, {})
    }
  }

  get pendingCount() {
    return this.state.events.length
  }

  record(
    type: ActivityType,
    answerId: number | null,
    payload: Record<string, unknown>,
  ) {
    this.append(type, answerId, payload)
  }

  flush(): Promise<void> {
    if (this.flushInFlight) return this.flushInFlight
    if (this.state.events.length === 0) return Promise.resolve()

    const batch = this.state.events.slice(0, 200)
    const request = this.sendBatch(batch)
    const pending = request.finally(() => {
      if (this.flushInFlight === pending) this.flushInFlight = null
    })
    this.flushInFlight = pending
    return pending
  }

  private append(
    type: ActivityType,
    answerId: number | null,
    payload: Record<string, unknown>,
  ) {
    if (
      new TextEncoder().encode(JSON.stringify(payload)).byteLength >
      maxActivityPayloadBytes
    ) {
      throw new Error('Payload aktivitas melebihi batas ukuran server.')
    }
    const event: ActivityEventInput = {
      seq: this.state.nextSeq,
      type,
      answer_id: answerId,
      client_offset_ms: Math.max(
        0,
        Math.floor(performance.now() - this.sessionStartedAtPerformance),
      ),
      payload,
    }
    const nextState = {
      ...this.state,
      nextSeq: this.state.nextSeq + 1,
      events: [...this.state.events, event],
    }
    this.persist(nextState)
    this.state = nextState
  }

  private persist(state: StoredQueue) {
    sessionStorage.setItem(this.storageKey, JSON.stringify(state))
  }

  private async sendBatch(batch: ActivityEventInput[]) {
    const result = await api.post<ActivityBatchResponse>(
      endpoints.student.submissionEvents(this.submissionId),
      { events: batch },
    )
    const lastSeq = batch[batch.length - 1]?.seq
    if (
      !isBatchResponse(result) ||
      result.accepted + result.skipped !== batch.length ||
      lastSeq === undefined ||
      result.last_seq < lastSeq
    ) {
      throw new Error('Respons pencatatan aktivitas dari server tidak valid.')
    }

    const sentSeqs = new Set(batch.map((event) => event.seq))
    const stored = sessionStorage.getItem(this.storageKey)
    if (stored === null) {
      throw new Error('Antrean aktivitas hilang sebelum server mengonfirmasi.')
    }
    let currentState: unknown
    try {
      currentState = JSON.parse(stored)
    } catch {
      throw new Error('Antrean aktivitas tersimpan tidak dapat dibaca.')
    }
    if (!isStoredQueue(currentState)) {
      throw new Error('Format antrean aktivitas tersimpan tidak valid.')
    }
    const nextState = {
      ...currentState,
      events: currentState.events.filter((event) => !sentSeqs.has(event.seq)),
    }
    this.persist(nextState)
    this.state = nextState
  }
}
