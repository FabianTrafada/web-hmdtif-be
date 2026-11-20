-- Fondasi: trigger updated_at + tabel departments.
-- File ini milik integrator. Jangan diubah tanpa memberi tahu.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS departments (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug        TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    badge       TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    icon_url    TEXT NOT NULL DEFAULT '',
    sort_order  INT  NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

DROP TRIGGER IF EXISTS trg_departments_updated_at ON departments;
CREATE TRIGGER trg_departments_updated_at
    BEFORE UPDATE ON departments
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- UUID tetap supaya seed dan cmd/token memakai id yang sama.
INSERT INTO departments (id, slug, name, sort_order) VALUES
    ('10000000-0000-0000-0000-000000000001', 'infokom',   'Departemen Informasi dan Komunikasi', 1),
    ('10000000-0000-0000-0000-000000000002', 'advokesma', 'Departemen Advokasi dan Kesejahteraan Mahasiswa', 2),
    ('10000000-0000-0000-0000-000000000003', 'psdm',      'Departemen Pengembangan Sumber Daya Mahasiswa', 3),
    ('10000000-0000-0000-0000-000000000004', 'bisnis',    'Departemen Bisnis', 4),
    ('10000000-0000-0000-0000-000000000005', 'pit',       'Departemen Pengembangan Informasi dan Teknologi', 5),
    ('10000000-0000-0000-0000-000000000006', 'senat',     'Senat HMDTIF', 6)
ON CONFLICT (id) DO NOTHING;
