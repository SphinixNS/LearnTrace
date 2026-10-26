import type { IndicatorLevel } from './types'

export function pasteLevel(value: number): IndicatorLevel {
  if (value > 70) return 'Tinggi'
  if (value >= 30) return 'Sedang'
  return 'Rendah'
}

export function similarityLevel(value: number | null): IndicatorLevel | null {
  if (value === null || value < 80) return null
  return value >= 90 ? 'Tinggi' : 'Sedang'
}

export function overallLevel(
  pasted: number,
  similarity: number | null,
): IndicatorLevel {
  const order: Record<IndicatorLevel, number> = {
    Rendah: 0,
    Sedang: 1,
    Tinggi: 2,
  }
  const paste = pasteLevel(pasted)
  const similar = similarityLevel(similarity)
  return similar && order[similar] > order[paste] ? similar : paste
}
