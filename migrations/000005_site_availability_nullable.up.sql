-- NULL means the site has not been checked yet: the monitor then reports
-- a failed first check instead of treating a new site as "was available".
ALTER TABLE sites
ALTER COLUMN is_available DROP NOT NULL,
ALTER COLUMN is_available DROP DEFAULT;
