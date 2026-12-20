-- +goose Up
-- One row per user: a new request overwrites the old code. Only the SHA-256 of the 6-digit code is stored.
CREATE TABLE "PasswordResets" (
    "userId" INTEGER PRIMARY KEY,
    "codeHash" BYTEA NOT NULL,
    "expiresAt" TIMESTAMPTZ NOT NULL,
    "attempts" SMALLINT NOT NULL DEFAULT 0,
    "sentAt" TIMESTAMPTZ NOT NULL,
    "sendCount" SMALLINT NOT NULL,
    "windowStart" TIMESTAMPTZ NOT NULL,

    CONSTRAINT "PasswordResets_codeHash_length"
        CHECK (octet_length("codeHash") = 32),

    CONSTRAINT "PasswordResets_userId_fkey"
        FOREIGN KEY ("userId") REFERENCES "Users"("id")
        ON DELETE CASCADE
);

-- +goose Down
DROP TABLE "PasswordResets";
