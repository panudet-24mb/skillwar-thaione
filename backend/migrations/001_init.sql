-- ThaiOne core schema (NFR1: everything persists in PostgreSQL).
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE IF NOT EXISTS users (
    id         BIGSERIAL PRIMARY KEY,
    phone      TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL DEFAULT '',
    role       TEXT NOT NULL DEFAULT 'citizen' CHECK (role IN ('citizen', 'staff')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS handbook (
    id             TEXT PRIMARY KEY,
    ministry       TEXT NOT NULL DEFAULT '',
    agency         TEXT NOT NULL DEFAULT '',
    procedure_name TEXT NOT NULL,
    procedure_type TEXT NOT NULL DEFAULT '',
    category       TEXT NOT NULL DEFAULT '',
    days           NUMERIC NOT NULL DEFAULT 0,
    fee            NUMERIC NOT NULL DEFAULT 0,
    doc_count      INTEGER NOT NULL DEFAULT 0,
    criteria       TEXT NOT NULL DEFAULT '',
    updated_at     TIMESTAMPTZ,
    search_text    TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS handbook_search_text_trgm ON handbook USING GIN (search_text gin_trgm_ops);

CREATE TABLE IF NOT EXISTS chat_messages (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    session_id TEXT NOT NULL,
    role       TEXT NOT NULL CHECK (role IN ('user', 'assistant')),
    content    TEXT NOT NULL,
    sources    JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS chat_messages_user_session ON chat_messages (user_id, session_id, created_at);

CREATE TABLE IF NOT EXISTS cctv_observations (
    id               BIGSERIAL PRIMARY KEY,
    camera_id        TEXT NOT NULL,
    location_name    TEXT NOT NULL,
    lat              DOUBLE PRECISION NOT NULL,
    lng              DOUBLE PRECISION NOT NULL,
    observed_at      TIMESTAMPTZ NOT NULL,
    vehicle_count    INTEGER NOT NULL CHECK (vehicle_count >= 0),
    person_count     INTEGER NOT NULL CHECK (person_count >= 0),
    congestion_level TEXT NOT NULL CHECK (congestion_level IN ('low', 'medium', 'high', 'severe')),
    events           JSONB NOT NULL DEFAULT '[]'::jsonb,
    received_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS cctv_observations_camera_time ON cctv_observations (camera_id, observed_at DESC);

CREATE TABLE IF NOT EXISTS form_templates (
    id         BIGSERIAL PRIMARY KEY,
    code       TEXT NOT NULL UNIQUE,
    title      TEXT NOT NULL,
    agency     TEXT NOT NULL DEFAULT '',
    source_url TEXT NOT NULL DEFAULT '',
    fields     JSONB NOT NULL
);

CREATE TABLE IF NOT EXISTS form_submissions (
    id          BIGSERIAL PRIMARY KEY,
    template_id BIGINT NOT NULL REFERENCES form_templates (id),
    user_id     BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    data        JSONB NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS form_submissions_user ON form_submissions (user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS requests (
    id            BIGSERIAL PRIMARY KEY,
    request_no    TEXT NOT NULL UNIQUE,
    user_id       BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    submission_id BIGINT NOT NULL REFERENCES form_submissions (id),
    service       TEXT NOT NULL,
    status        TEXT NOT NULL CHECK (status IN ('submitted', 'in_review', 'approved', 'rejected', 'completed')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS requests_user ON requests (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS requests_status ON requests (status, created_at DESC);

CREATE TABLE IF NOT EXISTS request_status_history (
    id          BIGSERIAL PRIMARY KEY,
    request_id  BIGINT NOT NULL REFERENCES requests (id) ON DELETE CASCADE,
    from_status TEXT NOT NULL DEFAULT '',
    to_status   TEXT NOT NULL,
    changed_by  BIGINT NOT NULL REFERENCES users (id),
    note        TEXT NOT NULL DEFAULT '',
    changed_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS request_status_history_request ON request_status_history (request_id, changed_at);
