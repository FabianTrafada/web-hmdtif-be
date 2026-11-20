-- Modul A: users, news, aspirasi.

CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name          TEXT NOT NULL,
    department_id UUID REFERENCES departments(id) ON DELETE SET NULL,
    is_admin      BOOLEAN NOT NULL DEFAULT false,
    is_active     BOOLEAN NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);

DROP TRIGGER IF EXISTS trg_users_updated_at ON users;
CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE IF NOT EXISTS news (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug         TEXT NOT NULL UNIQUE,
    title        TEXT NOT NULL,
    excerpt      TEXT NOT NULL DEFAULT '',
    body         TEXT NOT NULL DEFAULT '',
    image_url    TEXT NOT NULL DEFAULT '',
    category     TEXT NOT NULL CHECK (category IN ('PROKER', 'INFO', 'PRESTASI')),
    is_featured  BOOLEAN NOT NULL DEFAULT false,
    status       TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    published_at TIMESTAMPTZ,
    author_id    UUID REFERENCES users(id) ON DELETE SET NULL,
    click_count  BIGINT NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_news_status_published ON news (status, published_at DESC);
CREATE INDEX IF NOT EXISTS idx_news_category ON news (category);

DROP TRIGGER IF EXISTS trg_news_updated_at ON news;
CREATE TRIGGER trg_news_updated_at
    BEFORE UPDATE ON news
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE IF NOT EXISTS aspirasi (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    body         TEXT NOT NULL,
    is_anonymous BOOLEAN NOT NULL DEFAULT false,
    category     TEXT NOT NULL DEFAULT 'umum',
    status       TEXT NOT NULL DEFAULT 'baru' CHECK (status IN ('baru', 'diproses', 'selesai', 'ditolak')),
    response     TEXT NOT NULL DEFAULT '',
    assigned_to  TEXT NOT NULL DEFAULT 'advokesma' CHECK (assigned_to IN ('advokesma', 'senat')),
    escalated_at TIMESTAMPTZ,
    senat_note   TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    closed_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_aspirasi_status ON aspirasi (status);
CREATE INDEX IF NOT EXISTS idx_aspirasi_created ON aspirasi (created_at DESC);

DROP TRIGGER IF EXISTS trg_aspirasi_updated_at ON aspirasi;
CREATE TRIGGER trg_aspirasi_updated_at
    BEFORE UPDATE ON aspirasi
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
