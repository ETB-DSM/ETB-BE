UPDATE guardians SET phone = '' WHERE phone IS NULL;
ALTER TABLE guardians ALTER COLUMN phone SET NOT NULL;
