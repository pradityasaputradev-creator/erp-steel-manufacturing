CREATE TABLE IF NOT EXISTS boms (
    code TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    tower_type TEXT NOT NULL,
    product_type TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'Draft',
    revision TEXT NOT NULL DEFAULT 'Rev. 01',
    total_weight_kg INTEGER NOT NULL CHECK (total_weight_kg >= 0),
    galvanize_spec TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS bom_items (
    id SERIAL PRIMARY KEY,
    bom_code TEXT NOT NULL REFERENCES boms(code),
    part TEXT NOT NULL,
    qty INTEGER NOT NULL CHECK (qty > 0),
    unit TEXT NOT NULL,
    UNIQUE (bom_code, part)
);
INSERT INTO boms VALUES
 ('BOM-SEL-72-3L','SST 72m 3-Leg Heavy Wind','72m 3-Leg','tower seluler','Approved','Rev. 03',18450,'HDG ASTM A123'),
 ('BOM-PLN-AA-150KV','Tower Transmisi PLN Tipe AA','AA','tower pnl','Approved','Rev. 04',9640,'HDG PLN Standard')
ON CONFLICT DO NOTHING;
INSERT INTO bom_items (bom_code, part, qty, unit) VALUES
 ('BOM-SEL-72-3L','Main Leg (L 150x150x15)',36,'btg'),
 ('BOM-SEL-72-3L','Bracing (L 75x75x6)',148,'btg'),
 ('BOM-PLN-AA-150KV','Main Leg Angle (L 130x130x12)',32,'btg'),
 ('BOM-PLN-AA-150KV','Web Bracing (L 60x60x6)',136,'btg')
ON CONFLICT DO NOTHING;
