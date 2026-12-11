-- Who started a print through this server, what the print is for and whose
-- filament it used, and the weight of filament the file says it takes. Each is
-- written once, by the write that opens the print, and empty or 0 for a print
-- started at the machine's own screen or by a module.
ALTER TABLE printer_job ADD COLUMN started_by TEXT NOT NULL DEFAULT '';
ALTER TABLE printer_job ADD COLUMN project_type TEXT NOT NULL DEFAULT '';
ALTER TABLE printer_job ADD COLUMN filament_owner TEXT NOT NULL DEFAULT '';
ALTER TABLE printer_job ADD COLUMN filament_g DOUBLE PRECISION NOT NULL DEFAULT 0;
