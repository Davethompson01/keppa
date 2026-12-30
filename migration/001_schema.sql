CREATE DATABASE keppa;


CREATE TABLE users (
    id           BIGSERIAL PRIMARY KEY,
    pi_uid       TEXT NOT NULL UNIQUE,
    pi_username  TEXT NOT NULL,
    profile_pics TEXT NOT NULL DEFAULT '',
    role         TEXT NOT NULL DEFAULT '',
    is_admin     BOOLEAN NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

SELECT column_name, data_type
FROM information_schema.columns
WHERE table_name = 'users';


CREATE TABLE jobs (
    job_id        BIGSERIAL PRIMARY KEY,
    user_id       BIGINT NOT NULL REFERENCES users(id),
    freelancer_id BIGINT REFERENCES users(id),
    title         TEXT NOT NULL,
    description   TEXT NOT NULL,
    amount        NUMERIC(20,7) NOT NULL CHECK (amount > 0),
    required_role TEXT NOT NULL DEFAULT '',
    status        TEXT NOT NULL DEFAULT 'pending_payment'
        CHECK (status IN ('pending_payment','open','assigned','completed','cancelled')),
    deadline      TIMESTAMPTZ NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE applications (
    application_id BIGSERIAL PRIMARY KEY,
    job_id     BIGINT NOT NULL REFERENCES jobs(job_id),
    user_id    BIGINT NOT NULL REFERENCES users(id),
    message    TEXT NOT NULL DEFAULT '',
    status     TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','accepted','rejected')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (job_id, user_id)
);

-- One escrow per job. Its status is the source of truth for the money.
CREATE TABLE escrows (
    id          BIGSERIAL PRIMARY KEY,
    job_id      BIGINT NOT NULL UNIQUE REFERENCES jobs(job_id),
    client_id   BIGINT NOT NULL REFERENCES users(id),
    provider_id BIGINT REFERENCES users(id),
    amount      NUMERIC(20,7) NOT NULL CHECK (amount > 0),
    status      TEXT NOT NULL CHECK (status IN ('AWAITING_FUNDING','FUNDED','IN_PROGRESS',
                  'SUBMITTED','DISPUTED','RELEASING','RELEASED','REFUNDING','REFUNDED','CANCELLED')),
    submission  TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (provider_id IS NULL OR provider_id <> client_id)
);

-- Money in (user to app)
CREATE TABLE payments (
    id            BIGSERIAL PRIMARY KEY,
    escrow_id     BIGINT NOT NULL REFERENCES escrows(id),
    payer_id      BIGINT NOT NULL REFERENCES users(id),
    pi_payment_id TEXT NOT NULL UNIQUE,
    txid          TEXT UNIQUE,
    amount        NUMERIC(20,7) NOT NULL,
    status        TEXT NOT NULL CHECK (status IN ('APPROVED','COMPLETED','CANCELLED')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX one_live_payment ON payments(escrow_id) WHERE status <> 'CANCELLED';

-- Money out (release or refund). One per escrow, so it can never be paid twice.
CREATE TABLE payouts (
    id           BIGSERIAL PRIMARY KEY,
    escrow_id    BIGINT NOT NULL UNIQUE REFERENCES escrows(id),
    recipient_id BIGINT NOT NULL REFERENCES users(id),
    kind         TEXT NOT NULL CHECK (kind IN ('RELEASE','REFUND')),
    amount       NUMERIC(20,7) NOT NULL CHECK (amount > 0),
    fee          NUMERIC(20,7) NOT NULL DEFAULT 0,
    status       TEXT NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING','COMPLETED')),
    txid         TEXT UNIQUE,
    settled_by   BIGINT REFERENCES users(id),
    settled_at   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE disputes (
    id          BIGSERIAL PRIMARY KEY,
    escrow_id   BIGINT NOT NULL REFERENCES escrows(id),
    opened_by   BIGINT NOT NULL REFERENCES users(id),
    reason      TEXT NOT NULL,
    resolution  TEXT,
    resolved_by BIGINT REFERENCES users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX one_open_dispute ON disputes(escrow_id) WHERE resolution IS NULL;

-- Append-only, double entry: every event debits one account and credits another.
CREATE TABLE ledger_entries (
    id         BIGSERIAL PRIMARY KEY,
    escrow_id  BIGINT NOT NULL REFERENCES escrows(id),
    event      TEXT NOT NULL,
    debit      TEXT NOT NULL,
    credit     TEXT NOT NULL,
    amount     NUMERIC(20,7) NOT NULL CHECK (amount > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (escrow_id, event, credit)
);
