ALTER TABLE ingredients
ADD COLUMN IF NOT EXISTS package_quantity NUMERIC(12,3) NOT NULL DEFAULT 1,
ADD COLUMN IF NOT EXISTS package_price NUMERIC(12,2) NOT NULL DEFAULT 0;

UPDATE ingredients
SET package_quantity = 1
WHERE package_quantity <= 0;