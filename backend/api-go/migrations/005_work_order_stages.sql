BEGIN;
ALTER TABLE work_orders DROP CONSTRAINT IF EXISTS work_orders_stage_check;
UPDATE work_orders SET stage = 'qc_galvanis' WHERE stage = 'qc';
ALTER TABLE work_orders ADD CONSTRAINT work_orders_stage_check CHECK (stage IN
  ('cutting','drilling','fitting','welding','qc_fabrikasi','galvanizing','qc_galvanis','packing','shipped'));
COMMIT;
