-- Surat jalan yang belum selesai dapat diubah (PATCH /v1/delivery-notes/{id}, 07 §6.13.6).
-- version mencegah dua orang saling menimpa; isi surat jalan yang ada tidak diubah.

ALTER TABLE delivery_notes
    ADD COLUMN version    integer NOT NULL DEFAULT 1,
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
