-- +goose Up
ALTER TYPE "LiftStatus" ADD VALUE IF NOT EXISTS 'revoked';
ALTER TABLE "Lifts"
    ADD COLUMN "reviewedBy" INTEGER,
    ADD COLUMN "reviewedAt" TIMESTAMP(3),
    ADD CONSTRAINT "Lifts_reviewedBy_fkey" FOREIGN KEY ("reviewedBy")
        REFERENCES "Users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- +goose Down
-- The 'revoked' value stays: Postgres cannot drop an enum value.
ALTER TABLE "Lifts"
    DROP COLUMN "reviewedBy",
    DROP COLUMN "reviewedAt";
