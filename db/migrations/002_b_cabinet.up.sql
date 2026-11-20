CREATE TABLE IF NOT EXISTS staff (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    department_id UUID NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    name          TEXT NOT NULL,
    initials      TEXT NOT NULL,
    position      TEXT NOT NULL,
    batch_year    TEXT,
    instagram     TEXT,
    linkedin      TEXT,
    photo_url     TEXT,
    sort_order    INT  NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS bidang (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    department_id UUID NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    title         TEXT NOT NULL,
    sort_order    INT  NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS fokus_kerja (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bidang_id  UUID NOT NULL REFERENCES bidang(id) ON DELETE CASCADE,
    icon_url   TEXT,
    text       TEXT NOT NULL,
    sort_order INT  NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS program_kerja (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    department_id UUID NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    bidang_id     UUID REFERENCES bidang(id) ON DELETE SET NULL,
    name          TEXT NOT NULL,
    sort_order    INT  NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_staff_department_id ON staff(department_id);
CREATE INDEX IF NOT EXISTS idx_bidang_department_id ON bidang(department_id);
CREATE INDEX IF NOT EXISTS idx_program_kerja_department_id ON program_kerja(department_id);
CREATE INDEX IF NOT EXISTS idx_fokus_kerja_bidang_id ON fokus_kerja(bidang_id);

DROP TRIGGER IF EXISTS trg_staff_updated_at ON staff;
CREATE TRIGGER trg_staff_updated_at
    BEFORE UPDATE ON staff
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_bidang_updated_at ON bidang;
CREATE TRIGGER trg_bidang_updated_at
    BEFORE UPDATE ON bidang
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_fokus_kerja_updated_at ON fokus_kerja;
CREATE TRIGGER trg_fokus_kerja_updated_at
    BEFORE UPDATE ON fokus_kerja
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_program_kerja_updated_at ON program_kerja;
CREATE TRIGGER trg_program_kerja_updated_at
    BEFORE UPDATE ON program_kerja
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();