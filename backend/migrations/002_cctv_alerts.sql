-- CCTV AI integration and user alerts (plan Steps 16 and 17). Idempotent like 001.

-- Where an observation came from: the CCTV team's ingest or the core's own vision check of a live frame.
ALTER TABLE cctv_observations ADD COLUMN IF NOT EXISTS source TEXT NOT NULL DEFAULT 'ingest';
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'cctv_observations_source_check') THEN
        ALTER TABLE cctv_observations ADD CONSTRAINT cctv_observations_source_check CHECK (source IN ('ingest', 'vision'));
    END IF;
END $$;

-- A user follows a place; camera_key is the cctv-ai camera resolved for it.
CREATE TABLE IF NOT EXISTS alert_subscriptions (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    place      TEXT NOT NULL,
    camera_key TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS alert_subscriptions_user_place ON alert_subscriptions (user_id, place);
CREATE INDEX IF NOT EXISTS alert_subscriptions_place ON alert_subscriptions (place);

-- user_id NULL means a public alert (for example a canal at warning level).
CREATE TABLE IF NOT EXISTS alerts (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT REFERENCES users (id) ON DELETE CASCADE,
    kind        TEXT NOT NULL CHECK (kind IN ('traffic', 'flood')),
    place       TEXT NOT NULL,
    level       TEXT NOT NULL,
    message     TEXT NOT NULL,
    camera_key  TEXT NOT NULL DEFAULT '',
    observed_at TIMESTAMPTZ NOT NULL,
    read_at     TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS alerts_user_created ON alerts (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS alerts_dedupe ON alerts (place, level, created_at DESC);
