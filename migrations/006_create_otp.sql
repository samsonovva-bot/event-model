-- =========================================================
-- 14. OTP-коды для регистрации и входа
-- =========================================================
CREATE TABLE auth_otps (
    id BIGSERIAL PRIMARY KEY,
    email TEXT NOT NULL,
    purpose TEXT NOT NULL CHECK (purpose IN ('registration', 'login')),
    code_hash TEXT NOT NULL,
    attempts_left INTEGER NOT NULL DEFAULT 5 CHECK (attempts_left >= 0),
    resend_count INTEGER NOT NULL DEFAULT 0 CHECK (resend_count >= 0),
    expires_at TIMESTAMP NOT NULL,
    consumed_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX ux_auth_otps_active
ON auth_otps (LOWER(email), purpose)
WHERE consumed_at IS NULL;

CREATE INDEX idx_auth_otps_expires_at
ON auth_otps (expires_at);