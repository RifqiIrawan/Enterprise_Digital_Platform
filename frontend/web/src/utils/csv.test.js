import { describe, it, expect } from 'vitest'
import { cellValue, csvFileName, escapeCell, exportableColumns, toCsv } from './csv.js'

describe('escapeCell', () => {
  it('memberi tanda kutip pada koma, kutip, dan baris baru', () => {
    expect(escapeCell('a,b')).toBe('"a,b"')
    expect(escapeCell('dia bilang "ya"')).toBe('"dia bilang ""ya"""')
    expect(escapeCell('baris1\nbaris2')).toBe('"baris1\nbaris2"')
  })

  it('null dan undefined menjadi sel kosong, bukan "null"', () => {
    expect(escapeCell(null)).toBe('')
    expect(escapeCell(undefined)).toBe('')
  })

  it('menetralkan teks yang dibaca Excel sebagai rumus', () => {
    expect(escapeCell('=SUM(A1:A9)')).toBe("'=SUM(A1:A9)")
    expect(escapeCell('+62812')).toBe("'+62812")
    expect(escapeCell('@cmd')).toBe("'@cmd")
    expect(escapeCell('-cmd|calc')).toBe("'-cmd|calc")
  })

  it('tidak mengubah angka, termasuk yang negatif', () => {
    expect(escapeCell(-1500.5)).toBe('-1500.5')
    expect(escapeCell('-42')).toBe('-42')
    expect(escapeCell(0)).toBe('0')
  })

  it('boolean dan tanggal ditulis apa adanya', () => {
    expect(escapeCell(true)).toBe('true')
    expect(escapeCell(new Date('2026-08-01T00:00:00Z'))).toBe('2026-08-01T00:00:00.000Z')
  })
})

describe('cellValue', () => {
  const row = { id: 1, status: 'DRAFT', customer_id: 'c1' }
  it('mendahulukan exportValue, lalu sortValue, searchValue, lalu nilai mentah', () => {
    expect(cellValue({ key: 'status', exportValue: () => 'X', sortValue: () => 'Y' }, row)).toBe('X')
    expect(cellValue({ key: 'customer_id', sortValue: () => 'PT Maju' }, row)).toBe('PT Maju')
    expect(cellValue({ key: 'customer_id', searchValue: () => 'cari' }, row)).toBe('cari')
    expect(cellValue({ key: 'status' }, row)).toBe('DRAFT')
  })
})

describe('toCsv', () => {
  const columns = [
    { key: 'code', label: 'Kode' },
    { key: 'name', label: 'Nama', render: () => 'ignored', sortValue: (r) => r.name },
    { key: 'actions', label: 'Aksi', sortable: false, render: () => 'btn' },
    { key: 'x', label: '', render: () => 'icon' },
    { key: 'secret', label: 'Rahasia', exportable: false },
  ]
  const rows = [
    { code: 'A1', name: 'Budi, S.T.', secret: 's' },
    { code: 'A2', name: '=HYPERLINK("x")', secret: 's' },
  ]

  it('hanya memuat kolom data: aksi, tanpa judul, dan yang dikecualikan dibuang', () => {
    expect(exportableColumns(columns).map((c) => c.key)).toEqual(['code', 'name'])
  })

  it('menulis header + semua baris dengan BOM dan CRLF', () => {
    const csv = toCsv(columns, rows)
    expect(csv.startsWith('﻿')).toBe(true)
    expect(csv).toBe('﻿Kode,Nama\r\nA1,"Budi, S.T."\r\nA2,"\'=HYPERLINK(""x"")"\r\n')
  })

  it('tabel kosong tetap menghasilkan header', () => {
    expect(toCsv(columns, [])).toBe('﻿Kode,Nama\r\n')
  })
})

describe('csvFileName', () => {
  it('membersihkan nama dan menambahkan tanggal', () => {
    expect(csvFileName('Sales Orders/2026')).toMatch(/^Sales-Orders-2026-\d{4}-\d{2}-\d{2}\.csv$/)
    expect(csvFileName('')).toMatch(/^data-\d{4}-\d{2}-\d{2}\.csv$/)
    expect(csvFileName('../../etc')).toMatch(/^etc-\d{4}-\d{2}-\d{2}\.csv$/)
  })
})
