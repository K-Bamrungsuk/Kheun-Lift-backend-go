-- +goose Up
-- The rules are data: an achievement unlocks when its metric reaches "threshold". To add one, insert a row in a new migration.
-- Users who already reach it unlock it when their next lift is verified.
CREATE TABLE "Achievements" (
    "id" INTEGER GENERATED ALWAYS AS IDENTITY,
    "name" TEXT NOT NULL,
    "description" TEXT NOT NULL,
    -- Measured from the user's verified lifts in internal/domain/entity/achievement.go. A total exists only once all three lifts are verified.
    "metric" TEXT NOT NULL,
    "exerciseId" INTEGER,
    "threshold" DOUBLE PRECISION NOT NULL,

    CONSTRAINT "Achievements_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "Achievements_name_key" UNIQUE ("name"),

    CONSTRAINT "Achievements_metric_check"
        CHECK ("metric" IN ('lift_count', 'weight', 'bodyweight_ratio', 'total')),

    CONSTRAINT "Achievements_exerciseId_check"
        CHECK (("exerciseId" IS NOT NULL) = ("metric" IN ('weight', 'bodyweight_ratio'))),

    CONSTRAINT "Achievements_exerciseId_fkey"
        FOREIGN KEY ("exerciseId") REFERENCES "Exercises"("id")
);

-- One row per achievement a user has unlocked. Rows stay when the lifts behind them are deleted.
CREATE TABLE "UserAchievements" (
    "userId" INTEGER NOT NULL,
    "achievementId" INTEGER NOT NULL,
    "unlockedAt" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "UserAchievements_pkey" PRIMARY KEY ("userId", "achievementId"),

    CONSTRAINT "UserAchievements_userId_fkey"
        FOREIGN KEY ("userId") REFERENCES "Users"("id")
        ON DELETE CASCADE,

    CONSTRAINT "UserAchievements_achievementId_fkey"
        FOREIGN KEY ("achievementId") REFERENCES "Achievements"("id")
);

-- +goose Down
DROP TABLE "UserAchievements";
DROP TABLE "Achievements";
