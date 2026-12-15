-- +goose Up
-- Same column order as the DISTINCT ON in best_lifts (queries/leaderboards.go), so Postgres can read each user's best lift without sorting.
-- shortcut: plain CREATE INDEX locks writes on "Lifts" while it builds; use CONCURRENTLY with "+goose NO TRANSACTION" once the table is large.
CREATE INDEX "Lifts_leaderboard_idx"
    ON "Lifts" ("exerciseId", "userId", "weight" DESC, "reps" DESC, "createdAt", "id")
    WHERE "status" = 'verified';

-- +goose Down
DROP INDEX "Lifts_leaderboard_idx";
