-- One shared City directory serves card products, tariffs, and offices. A
-- separate directory owns tariff periods. Legacy strings are collected before
-- the old columns are removed; only surrounding whitespace and exact duplicate
-- values are normalized. Case/spelling variants remain separate records.

CREATE TABLE cities (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name varchar(120) NOT NULL UNIQUE,
    enabled boolean NOT NULL DEFAULT true,
    sort_order integer NOT NULL DEFAULT 100 CHECK (sort_order BETWEEN 0 AND 10000)
);

CREATE TABLE tariff_periods (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name varchar(120) NOT NULL UNIQUE,
    enabled boolean NOT NULL DEFAULT true,
    sort_order integer NOT NULL DEFAULT 100 CHECK (sort_order BETWEEN 0 AND 10000)
);

WITH existing_city_names AS (
    SELECT city FROM card_products
    UNION
    SELECT city FROM tariffs
    UNION
    SELECT city FROM offices
), ordered_city_names AS (
    SELECT btrim(city) AS name, 100 AS sort_order
    FROM existing_city_names
)
INSERT INTO cities (name, enabled, sort_order)
SELECT name, name <> '', sort_order
FROM ordered_city_names
ON CONFLICT (name) DO NOTHING;

-- Required transport-card municipalities are also inserted on upgrades. A
-- case-insensitive existing equivalent prevents a duplicate default, while a
-- legacy case/spelling variant is otherwise preserved unchanged.
WITH defaults(name, sort_order) AS (
    VALUES
        ('Самара', 10),
        ('Тольятти', 20),
        ('Сызрань', 30),
        ('Новокуйбышевск', 40),
        ('Жигулёвск', 50),
        ('Кинель', 60)
)
INSERT INTO cities (name, enabled, sort_order)
SELECT defaults.name, true, defaults.sort_order
FROM defaults
WHERE NOT EXISTS (
    SELECT 1 FROM cities WHERE lower(name) = lower(defaults.name)
);

WITH defaults(name, sort_order) AS (
    VALUES
        ('Самара', 10),
        ('Тольятти', 20),
        ('Сызрань', 30),
        ('Новокуйбышевск', 40),
        ('Жигулёвск', 50),
        ('Кинель', 60)
)
UPDATE cities
SET sort_order = defaults.sort_order
FROM defaults
WHERE lower(cities.name) = lower(defaults.name);

WITH existing_period_names AS (
    SELECT DISTINCT btrim(period) AS name
    FROM tariffs
), ordered_period_names AS (
    SELECT name, 100 AS sort_order
    FROM existing_period_names
)
INSERT INTO tariff_periods (name, enabled, sort_order)
SELECT name, name <> '', sort_order
FROM ordered_period_names
ON CONFLICT (name) DO NOTHING;

ALTER TABLE card_products ADD COLUMN city_id uuid;
ALTER TABLE tariffs ADD COLUMN city_id uuid;
ALTER TABLE tariffs ADD COLUMN period_id uuid;
ALTER TABLE offices ADD COLUMN city_id uuid;

UPDATE card_products item
SET city_id = reference.id
FROM cities reference
WHERE reference.name = btrim(item.city);

UPDATE tariffs item
SET city_id = reference.id
FROM cities reference
WHERE reference.name = btrim(item.city);

UPDATE tariffs item
SET period_id = reference.id
FROM tariff_periods reference
WHERE reference.name = btrim(item.period);

UPDATE offices item
SET city_id = reference.id
FROM cities reference
WHERE reference.name = btrim(item.city);

ALTER TABLE card_products
    ALTER COLUMN city_id SET NOT NULL,
    ADD CONSTRAINT card_products_city_id_fk
        FOREIGN KEY (city_id) REFERENCES cities(id) ON DELETE RESTRICT;

ALTER TABLE tariffs
    ALTER COLUMN city_id SET NOT NULL,
    ALTER COLUMN period_id SET NOT NULL,
    ADD CONSTRAINT tariffs_city_id_fk
        FOREIGN KEY (city_id) REFERENCES cities(id) ON DELETE RESTRICT,
    ADD CONSTRAINT tariffs_period_id_fk
        FOREIGN KEY (period_id) REFERENCES tariff_periods(id) ON DELETE RESTRICT;

ALTER TABLE offices
    ALTER COLUMN city_id SET NOT NULL,
    ADD CONSTRAINT offices_city_id_fk
        FOREIGN KEY (city_id) REFERENCES cities(id) ON DELETE RESTRICT;

ALTER TABLE card_products DROP COLUMN city, DROP COLUMN accent;
ALTER TABLE tariffs DROP COLUMN city, DROP COLUMN period;
ALTER TABLE offices DROP COLUMN city;

CREATE INDEX card_products_city_id_idx ON card_products (city_id, sort_order);
CREATE INDEX tariffs_city_id_idx ON tariffs (city_id, sort_order);
CREATE INDEX offices_city_id_idx ON offices (city_id, sort_order);
