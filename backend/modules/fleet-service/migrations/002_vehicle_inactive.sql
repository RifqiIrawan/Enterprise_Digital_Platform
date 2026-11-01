-- Kendaraan yang sudah dijual/dihentikan tidak punya status yang bisa dipilih:
-- sebelumnya hanya AVAILABLE, IN_USE, MAINTENANCE. Menandainya MAINTENANCE
-- menyesatkan (seolah akan kembali beroperasi), dan menghapusnya tidak
-- mungkin karena surat jalan lama merujuknya. INACTIVE sama artinya dengan
-- INACTIVE pada pengemudi: tidak bisa dijadwalkan, riwayatnya tetap utuh.
ALTER TABLE vehicles DROP CONSTRAINT IF EXISTS vehicles_status_check;
ALTER TABLE vehicles
    ADD CONSTRAINT vehicles_status_check CHECK (status IN ('AVAILABLE', 'IN_USE', 'MAINTENANCE', 'INACTIVE'));
