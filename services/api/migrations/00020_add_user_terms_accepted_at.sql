-- +goose Up
-- NULL for accounts created before the User Agreement existed.
ALTER TABLE "Users" ADD COLUMN "termsAcceptedAt" TIMESTAMPTZ;

-- +goose Down
ALTER TABLE "Users" DROP COLUMN "termsAcceptedAt";
