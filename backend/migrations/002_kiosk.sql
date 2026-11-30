-- Kiosk (research/kiosk/kiosk-steps.md Phase 1-2): anonymous usage counts,
-- resumable journeys, an append-only step log, consents and staff access log.

-- Phase 1: aggregate counts only. No query text, voice or personal data.
CREATE TABLE IF NOT EXISTS kiosk_usage (
    id         BIGSERIAL PRIMARY KEY,
    kiosk      TEXT NOT NULL,
    event      TEXT NOT NULL,
    category   TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS kiosk_usage_kiosk_time ON kiosk_usage (kiosk, created_at DESC);

-- Phase 2: one row per service a person is working on.
-- draft holds the form values sealed with AES-GCM (never plaintext); it is cleared
-- on submit, discard and expiry, while the step log below is kept.
CREATE TABLE IF NOT EXISTS kiosk_journeys (
    id            BIGSERIAL PRIMARY KEY,
    ref_code      TEXT NOT NULL UNIQUE,
    user_id       BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    service       TEXT NOT NULL,
    handbook_id   TEXT NOT NULL DEFAULT '',
    template_id   BIGINT NOT NULL REFERENCES form_templates (id),
    step          TEXT NOT NULL CHECK (step IN ('consent', 'documents', 'form', 'review', 'done')),
    status        TEXT NOT NULL CHECK (status IN ('active', 'paused', 'submitted', 'abandoned', 'expired')),
    draft         BYTEA,
    filled_keys   TEXT[] NOT NULL DEFAULT '{}',
    submission_id BIGINT REFERENCES form_submissions (id),
    request_id    BIGINT REFERENCES requests (id),
    started_kiosk TEXT NOT NULL DEFAULT '',
    last_kiosk    TEXT NOT NULL DEFAULT '',
    consent_at    TIMESTAMPTZ,
    expires_at    TIMESTAMPTZ NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS kiosk_journeys_user ON kiosk_journeys (user_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS kiosk_journeys_status ON kiosk_journeys (status, updated_at DESC);

-- Every step, save, pause, help and print. Field names only, never field values.
CREATE TABLE IF NOT EXISTS kiosk_journey_events (
    id         BIGSERIAL PRIMARY KEY,
    journey_id BIGINT NOT NULL REFERENCES kiosk_journeys (id) ON DELETE CASCADE,
    kiosk      TEXT NOT NULL DEFAULT '',
    event      TEXT NOT NULL,
    step       TEXT NOT NULL DEFAULT '',
    field_key  TEXT NOT NULL DEFAULT '',
    actor      TEXT NOT NULL DEFAULT 'self' CHECK (actor IN ('self', 'volunteer', 'staff', 'proxy', 'system')),
    input_mode TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS kiosk_journey_events_journey ON kiosk_journey_events (journey_id, id);

CREATE TABLE IF NOT EXISTS kiosk_consents (
    id           BIGSERIAL PRIMARY KEY,
    journey_id   BIGINT NOT NULL REFERENCES kiosk_journeys (id) ON DELETE CASCADE,
    user_id      BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    purpose      TEXT NOT NULL,
    version      TEXT NOT NULL,
    method       TEXT NOT NULL CHECK (method IN ('touch', 'voice', 'sign', 'volunteer_read')),
    granted_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    withdrawn_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS kiosk_consents_journey ON kiosk_consents (journey_id);

-- Who on staff opened which journey's record.
CREATE TABLE IF NOT EXISTS kiosk_access_log (
    id         BIGSERIAL PRIMARY KEY,
    staff_id   BIGINT NOT NULL REFERENCES users (id),
    journey_id BIGINT NOT NULL REFERENCES kiosk_journeys (id) ON DELETE CASCADE,
    reason     TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
