-- +goose Up
-- Body weight at the time of the lift; old rows stay NULL on purpose (backfilling from "User" would copy the current weight).
ALTER TABLE "LiftRecord" ADD COLUMN "bodyWeight" DOUBLE PRECISION;

-- +goose Down
ALTER TABLE "LiftRecord" DROP COLUMN "bodyWeight";
