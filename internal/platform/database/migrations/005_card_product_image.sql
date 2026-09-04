ALTER TABLE card_products
    ADD COLUMN IF NOT EXISTS image_url text NOT NULL DEFAULT '';
