-- +goose Up
-- When a lift left the leaderboard because its owner changed weight class. NULL: it still counts.
ALTER TABLE "Lifts" ADD COLUMN "retiredAt" TIMESTAMP(3);

-- Lifts of users who changed class before this column existed. Deleted lifts too, so their videos cannot be posted again.
UPDATE "Lifts" l SET "retiredAt" = CURRENT_TIMESTAMP
FROM "Users" u, "WeightClasses" w
WHERE u."id" = l."userId" AND w."id" = l."weightClassId"
  AND l."status" IN ('pending', 'verified')
  AND (w."gender" = u."gender" AND w."minWeight" < u."bodyWeight"
       AND (w."maxWeight" >= u."bodyWeight" OR w."maxWeight" IS NULL)) IS NOT TRUE;

-- +goose Down
-- Retired lifts go back on the boards of their old class once the column is gone.
ALTER TABLE "Lifts" DROP COLUMN "retiredAt";
