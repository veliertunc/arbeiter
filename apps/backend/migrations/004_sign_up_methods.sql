BEGIN;

-- Accounts can now start from a username, phone number, social account, or wallet, so an
-- email address and a password are both optional.
ALTER TABLE users ALTER COLUMN email DROP NOT NULL;
ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS username TEXT CONSTRAINT users_username_format CHECK (username ~ '^[a-z][a-z0-9_]{2,29}$');
ALTER TABLE users ADD COLUMN IF NOT EXISTS phone TEXT CONSTRAINT users_phone_e164 CHECK (phone ~ '^[+][1-9][0-9]{7,14}$');
CREATE UNIQUE INDEX IF NOT EXISTS users_username ON users(username);
CREATE UNIQUE INDEX IF NOT EXISTS users_phone ON users(phone);

-- A social account or wallet that signs in to a user. Every EVM wallet uses the provider 'ethereum'.
CREATE TABLE IF NOT EXISTS user_identities (
    provider TEXT NOT NULL,
    subject TEXT NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (provider, subject)
);
CREATE INDEX IF NOT EXISTS user_identities_user ON user_identities(user_id);

CREATE TABLE IF NOT EXISTS oauth_flows (
    state_hash CHAR(64) PRIMARY KEY,
    provider TEXT NOT NULL,
    verifier_hash CHAR(64) NOT NULL,
    native BOOLEAN NOT NULL DEFAULT FALSE,
    claimed_at TIMESTAMPTZ,
    code_hash CHAR(64) UNIQUE,
    subject TEXT,
    email TEXT,
    name TEXT,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS oauth_flows_expiry ON oauth_flows(expires_at);

CREATE TABLE IF NOT EXISTS wallet_challenges (
    id UUID PRIMARY KEY,
    provider TEXT NOT NULL,
    address TEXT NOT NULL,
    message TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS wallet_challenges_expiry ON wallet_challenges(expires_at);

CREATE TABLE IF NOT EXISTS phone_codes (
    phone TEXT PRIMARY KEY,
    code_hash CHAR(64) NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    expires_at TIMESTAMPTZ NOT NULL
);

COMMIT;
