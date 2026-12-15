-- +goose Up
-- Same column order as the DISTINCT ON in best_lifts (queries/leaderboards.go), so Postgres can read each user's best lift without sorting.
-- shortcut: plain CREATE INDEX locks writes on "Lifts" while it builds; once the table is large, use CONCURRENTLY outside a transaction (goose NO TRANSACTION annotation).
CREATE INDEX "Lifts_leaderboard_idx"
    ON "Lifts" ("exerciseId", "userId", "weight" DESC, "reps" DESC, "createdAt", "id")
    WHERE "status" = 'verified';

-- +goose Down
DROP INDEX "Lifts_leaderboard_idx";
