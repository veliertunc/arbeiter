BEGIN;

CREATE TABLE IF NOT EXISTS invitations (
    org_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role TEXT NOT NULL CHECK (role IN ('admin', 'member')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (org_id, user_id)
);
CREATE INDEX IF NOT EXISTS invitations_user ON invitations(user_id, expires_at);

-- An organization has at most one owner, even if a transfer goes wrong.
CREATE UNIQUE INDEX IF NOT EXISTS memberships_single_owner ON memberships(org_id) WHERE role = 'owner';

COMMIT;
