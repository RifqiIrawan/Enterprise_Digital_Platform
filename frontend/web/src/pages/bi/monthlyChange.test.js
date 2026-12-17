import { describe, it, expect } from 'vitest'
import { monthlyChange } from './RoleDashboard.jsx'

const row = (month, v) => ({ month, sales_value: v })

describe('monthlyChange', () => {
  it('menghitung MoM dan YoY menurut bulan kalender', () => {
    const c = monthlyChange([row('2025-07-01', 100), row('2026-06-01', 200), row('2026-07-01', 150)], 'sales_value')
    expect(c.month).toBe('2026-07')
    expect(c.mom).toBe(-25)
    expect(c.yoy).toBe(50)
  })
  it('bulan kosong di tengah -> MoM null, bukan baris sebelumnya', () => {
    const c = monthlyChange([row('2026-05-01', 100), row('2026-07-01', 150)], 'sales_value')
    expect(c.mom).toBeNull()
  })
  it('pembanding nol -> null; deret kosong -> null', () => {
    expect(monthlyChange([row('2026-06-01', 0), row('2026-07-01', 5)], 'sales_value').mom).toBeNull()
    expect(monthlyChange([], 'sales_value')).toBeNull()
  })
})
