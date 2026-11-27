-- Uploads are compressed in place; the size as uploaded is kept to show the saving.
ALTER TABLE portal_files ADD COLUMN original_size_bytes BIGINT;
