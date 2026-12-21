-- +goose Up
-- One row per email waiting for its sign-up code. Only the SHA-256 of the 6-digit code is stored.
-- The User is created when the code matches, together with the password.
CREATE TABLE "Registrations" (
    "email" TEXT PRIMARY KEY,
    "codeHash" BYTEA NOT NULL,
    "expiresAt" TIMESTAMPTZ NOT NULL,
    "attempts" SMALLINT NOT NULL DEFAULT 0,
    "sentAt" TIMESTAMPTZ NOT NULL,
    "sendCount" SMALLINT NOT NULL,
    "windowStart" TIMESTAMPTZ NOT NULL,

    CONSTRAINT "Registrations_codeHash_length"
        CHECK (octet_length("codeHash") = 32)
);

-- +goose Down
DROP TABLE "Registrations";
