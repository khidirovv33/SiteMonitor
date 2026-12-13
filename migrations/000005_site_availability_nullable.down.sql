UPDATE sites
SET is_available = TRUE
WHERE is_available IS NULL;

ALTER TABLE sites
ALTER COLUMN is_available SET DEFAULT TRUE,
ALTER COLUMN is_available SET NOT NULL;
