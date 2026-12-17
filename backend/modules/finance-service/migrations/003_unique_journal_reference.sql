-- Satu jurnal per dokumen sumber untuk jenis referensi yang memang satu-ke-satu:
-- penyusutan (per run), pelepasan aset (per aset), payroll (per run). Posting
-- diulang (klik ganda, atau status lokal gagal setelah jurnal masuk) tidak boleh
-- menggandakan beban di buku besar. Jenis lain TIDAK dibatasi: project_cost
-- sengaja boleh banyak per proyek (tiap posting membawa timesheet baru), dan
-- jurnal manual tidak punya dokumen sumber. Semua pemanggil jurnal saat ini
-- (asset, hr, project) sudah diperiksa; jenis baru perlu diputuskan satu per satu.
--
-- Dibuat hanya bila data yang ada belum berisi duplikat; kalau sudah, indeks
-- dilewati dan dicatat -- migrasi yang gagal akan menghentikan finance-service.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM journal_entries
        WHERE reference_type IN ('ASSET_DEPRECIATION', 'ASSET_DISPOSAL', 'payroll') AND reference_id IS NOT NULL
        GROUP BY company_id, reference_type, reference_id HAVING COUNT(*) > 1
    ) THEN
        RAISE NOTICE 'journal_entries sudah punya duplikat referensi; indeks unik uq_journal_reference dilewati. Bereskan duplikatnya lalu buat indeks secara manual.';
    ELSE
        CREATE UNIQUE INDEX IF NOT EXISTS uq_journal_reference
            ON journal_entries (company_id, reference_type, reference_id)
            WHERE reference_type IN ('ASSET_DEPRECIATION', 'ASSET_DISPOSAL', 'payroll') AND reference_id IS NOT NULL;
    END IF;
END $$;
