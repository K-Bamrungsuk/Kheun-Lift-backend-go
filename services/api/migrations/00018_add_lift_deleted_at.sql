-- +goose Up
ALTER TABLE "Lifts" ADD COLUMN "deletedAt" TIMESTAMP(3);

-- +goose Down
-- Without this, lifts that users deleted would come back once the column is gone.
DELETE FROM "Lifts" WHERE "deletedAt" IS NOT NULL;
ALTER TABLE "Lifts" DROP COLUMN "deletedAt";
