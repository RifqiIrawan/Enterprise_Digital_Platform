-- Pelepasan aset (disposal): jurnal ke GL dan jejaknya di aset. Status DISPOSED
-- tetap satu-satunya penanda "sudah dilepas"; kolom ini hanya mencatat kapan,
-- berapa hasilnya, dan jurnal mana. NULL pada aset yang di-DISPOSED lewat edit
-- biasa (tanpa jurnal) atau yang masih aktif.
ALTER TABLE assets
    ADD COLUMN disposal_date             DATE,
    ADD COLUMN disposal_proceeds         NUMERIC(15, 2) CHECK (disposal_proceeds >= 0),
    ADD COLUMN disposal_journal_entry_id UUID;
