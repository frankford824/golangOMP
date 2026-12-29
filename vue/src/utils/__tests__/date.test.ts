import { describe, expect, it } from 'vitest'
import {
  formatDateBeijing,
  formatTaskRecordDateBeijing,
  taskCreatedDateBoundary,
} from '@/utils/date'

describe('task record timestamp formatting', () => {
  it('treats misleading Z-suffixed MySQL DATETIME digits as Beijing wall clock', () => {
    expect(formatTaskRecordDateBeijing('2026-08-04T10:20:25Z')).toBe('2026/08/04 10:20')
  })

  it('accepts MySQL-style local record timestamps without a suffix', () => {
    expect(formatTaskRecordDateBeijing('2026-08-04 10:20:25')).toBe('2026/08/04 10:20')
  })

  it('keeps UTC business timestamps on the existing conversion path', () => {
    expect(formatDateBeijing('2026-08-05T02:00:00Z')).toBe('2026/08/05 10:00')
  })
})

describe('task list creation dates', () => {
  it('matches the displayed Beijing day across year boundaries on the task DATETIME connection', () => {
    const from = taskCreatedDateBoundary('2027-01-01', 'from')
    const to = taskCreatedDateBoundary('2027-01-01', 'to')
    expect(from).toBe('2026-12-31T16:00:00.000+08:00')
    expect(to).toBe('2027-01-01T15:59:59.999+08:00')
    expect(formatDateBeijing(from)).toBe('2027/01/01 00:00')
    expect(formatDateBeijing(to)).toBe('2027/01/01 23:59')
  })

  it('leaves explicit timestamp filters intact', () => {
    const value = '2026-07-29T09:15:00+08:00'
    expect(taskCreatedDateBoundary(value, 'from')).toBe(value)
  })
})
