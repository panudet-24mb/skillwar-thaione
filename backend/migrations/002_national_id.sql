-- Sign in by scanning the Thai national ID card. The number is stored only as an
-- HMAC (lookup) and an AES-GCM copy (form filling); see internal/auth/nationalid.go.
ALTER TABLE users ALTER COLUMN phone DROP NOT NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS national_id_hmac TEXT UNIQUE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS national_id_enc TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS name_en TEXT NOT NULL DEFAULT '';
