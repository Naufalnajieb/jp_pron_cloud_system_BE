ALTER TABLE exercises
ADD COLUMN IF NOT EXISTS content_reviewed BOOLEAN NOT NULL DEFAULT FALSE;

-- Pertahankan materi seed proyek yang sudah diperiksa.
-- Data baru tetap FALSE sampai pemeriksaan konten selesai.
UPDATE exercises AS e
SET content_reviewed = TRUE
WHERE e.source_provider IS NULL
  AND e.reading_reviewed = TRUE
  AND EXISTS (
      SELECT 1
      FROM exercise_translations AS t
      WHERE t.exercise_id = e.id
        AND t.language_code = 'id'
        AND t.is_direct = TRUE
        AND t.is_reviewed = TRUE
  );