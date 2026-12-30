CREATE TABLE IF NOT EXISTS work_orders (
    code TEXT PRIMARY KEY,
    tower_type TEXT NOT NULL,
    site_name TEXT NOT NULL,
    qty INTEGER NOT NULL CHECK (qty > 0),
    stage TEXT NOT NULL DEFAULT 'cutting'
        CHECK (stage IN ('cutting','drilling','fitting','welding','galvanizing','qc')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS work_order_logs (
    id SERIAL PRIMARY KEY,
    wo_code TEXT NOT NULL REFERENCES work_orders(code),
    from_stage TEXT NOT NULL,
    to_stage TEXT NOT NULL,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO work_orders (code, tower_type, site_name, qty, stage) VALUES
 ('WO-2026-101','DDR+3m','Site SUTT 150kV Karawang #14',1,'cutting'),
 ('WO-2026-102','72m 3-Leg','Site Seluler Bogor Selatan',2,'drilling'),
 ('WO-2026-103','EER','Site SUTT 150kV Cikampek #08',1,'welding')
ON CONFLICT DO NOTHING;
