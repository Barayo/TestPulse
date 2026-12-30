import { describe, expect, it, beforeEach } from 'vitest'
import { renderHook, act } from '@testing-library/react'
import { useSeenTipIds } from './useSeenTipIds'

const STORAGE_KEY = 'testpulse.seenTipIds'

beforeEach(() => {
  window.localStorage.clear()
})

describe('useSeenTipIds', () => {
  it('starts empty when nothing is stored', () => {
    const { result } = renderHook(() => useSeenTipIds())
    expect(result.current[0]).toEqual([])
  })

  it('reads previously stored ids on mount', () => {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(['a', 'b']))
    const { result } = renderHook(() => useSeenTipIds())
    expect(result.current[0]).toEqual(['a', 'b'])
  })

  it('writes through to localStorage when marked seen, and re-applies on next mount', () => {
    const { result } = renderHook(() => useSeenTipIds())
    act(() => result.current[1](['a', 'b']))
    expect(result.current[0]).toEqual(['a', 'b'])
    expect(JSON.parse(window.localStorage.getItem(STORAGE_KEY)!)).toEqual(['a', 'b'])

    const { result: secondMount } = renderHook(() => useSeenTipIds())
    expect(secondMount.current[0]).toEqual(['a', 'b'])
  })

  it('merges newly marked ids with ids already stored, without duplicates', () => {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(['a']))
    const { result } = renderHook(() => useSeenTipIds())
    act(() => result.current[1](['a', 'b']))
    expect(result.current[0]).toEqual(['a', 'b'])
  })

  it('ignores malformed stored JSON rather than throwing', () => {
    window.localStorage.setItem(STORAGE_KEY, 'not json')
    const { result } = renderHook(() => useSeenTipIds())
    expect(result.current[0]).toEqual([])
  })
})
