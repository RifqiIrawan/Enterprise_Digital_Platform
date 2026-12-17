-- Migrasi 003 melewati pembuatan indeks bila data lama sudah punya jurnal ganda
-- untuk satu dokumen sumber -- lalu tercatat "sudah diterapkan", sehingga indeks
-- tidak akan pernah dibuat. Di sini duplikat lama DITANDAI (bukan dihapus atau
-- diubah angkanya: jurnal POSTED tidak boleh disentuh) dan indeks dibuat atas
-- sisanya. Jurnal pertama per dokumen dianggap yang sah.
--
-- Jurnal yang ditandai MASIH ikut menjumlah di buku besar. Itu salah hitung yang
-- harus dikoreksi manusia lewat jurnal pembalik; kolom ini hanya menunjukkan
-- barisnya:  SELECT * FROM journal_entries WHERE superseded_duplicate;
ALTER TABLE journal_entries ADD COLUMN IF NOT EXISTS superseded_duplicate BOOLEAN NOT NULL DEFAULT false;

UPDATE journal_entries SET superseded_duplicate = true
WHERE id IN (
    SELECT id FROM (
        SELECT id, ROW_NUMBER() OVER (PARTITION BY company_id, reference_type, reference_id ORDER BY created_at, id) AS rn
        FROM journal_entries
        WHERE reference_type IN ('ASSET_DEPRECIATION', 'ASSET_DISPOSAL', 'payroll') AND reference_id IS NOT NULL
    ) ranked WHERE rn > 1
);

DROP INDEX IF EXISTS uq_journal_reference;
CREATE UNIQUE INDEX uq_journal_reference
    ON journal_entries (company_id, reference_type, reference_id)
    WHERE reference_type IN ('ASSET_DEPRECIATION', 'ASSET_DISPOSAL', 'payroll') AND reference_id IS NOT NULL
      AND NOT superseded_duplicate;
