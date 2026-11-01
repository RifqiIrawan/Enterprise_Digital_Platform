// Ekspor tabel ke CSV. Murni di sisi klien: yang diekspor adalah baris yang
// sudah ada di tabel (setelah cari + urut), bukan permintaan data baru ke
// server, jadi tidak ada hak akses tambahan yang dilewati.

// Kolom aksi dan kolom tanpa judul bukan data.
export function exportableColumns(columns) {
  return columns.filter((c) => c.exportable !== false && c.key !== 'actions' && c.label !== '' && c.label != null)
}

// Nilai sel untuk CSV. Urutan: exportValue (eksplisit) > sortValue > searchValue
// > nilai mentah row[key]. Kolom yang me-render JSX (badge, tautan) tidak bisa
// dibaca apa adanya, jadi nilai mentah/sort-nya yang dipakai; angka dan tanggal
// mentah memang lebih berguna di spreadsheet daripada versi berformat.
export function cellValue(col, row) {
  if (col.exportValue) return col.exportValue(row)
  if (col.sortValue) return col.sortValue(row)
  if (col.searchValue) return col.searchValue(row)
  return row[col.key]
}

function toText(v) {
  if (v == null) return ''
  if (v instanceof Date) return v.toISOString()
  if (typeof v === 'object') return JSON.stringify(v)
  return String(v)
}

// Sel teks yang diawali = + - @ (atau tab/CR) dibaca Excel sebagai rumus --
// vektor CSV injection kalau isinya berasal dari input pengguna lain. Diberi
// awalan apostrof. Angka sungguhan (termasuk negatif) TIDAK diubah.
export function escapeCell(v) {
  let text = toText(v)
  if (typeof v === 'string' && /^[=+\-@\t\r]/.test(text) && !/^-?\d+(\.\d+)?$/.test(text)) {
    text = "'" + text
  }
  if (/[",\r\n]/.test(text)) text = '"' + text.replace(/"/g, '""') + '"'
  return text
}

export function toCsv(columns, rows) {
  const cols = exportableColumns(columns)
  const lines = [cols.map((c) => escapeCell(c.label)).join(',')]
  for (const row of rows) lines.push(cols.map((c) => escapeCell(cellValue(c, row))).join(','))
  // CRLF + BOM: Excel membaca UTF-8 (nama berhuruf non-ASCII) dengan benar.
  return '﻿' + lines.join('\r\n') + '\r\n'
}

export function csvFileName(base) {
  const safe = String(base || 'data').replace(/[^a-zA-Z0-9_-]+/g, '-').replace(/^-+|-+$/g, '') || 'data'
  return `${safe}-${new Date().toISOString().slice(0, 10)}.csv`
}

export function downloadCsv(filename, csv) {
  const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}
