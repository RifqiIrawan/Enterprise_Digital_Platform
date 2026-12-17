-- Berkas sertifikat kalibrasi (PDF/gambar) disimpan di Postgres, bukan objek
-- storage: ukurannya dibatasi kecil (lihat certificate.go) dan satu-satunya
-- konsumennya adalah halaman kalibrasi. Kolom data TIDAK ikut daftar kalibrasi;
-- daftar hanya membawa nama berkas sebagai penanda "sudah ada lampiran".
ALTER TABLE calibrations
    ADD COLUMN certificate_file_name    VARCHAR(255),
    ADD COLUMN certificate_content_type VARCHAR(100),
    ADD COLUMN certificate_data         BYTEA;
