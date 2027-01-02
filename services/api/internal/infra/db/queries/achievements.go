package queries

const ListAchievementRules = `SELECT "id", "metric", coalesce("exerciseId", 0), "threshold" FROM "Achievements"`

const ListAchievementsByUser = `
	SELECT a."id", a."name", a."description", ua."unlockedAt"
	FROM "Achievements" a
	LEFT JOIN "UserAchievements" ua ON ua."achievementId" = a."id" AND ua."userId" = $1
	ORDER BY ua."shownPosition" NULLS LAST, ua."unlockedAt" DESC NULLS LAST, a."id"
`

// Ids the user has not unlocked have no row, so they are skipped.
const UpdateShownAchievements = `
	UPDATE "UserAchievements"
	SET "shownPosition" = array_position($2::int[], "achievementId")
	WHERE "userId" = $1
`

const UnlockAchievements = `
	INSERT INTO "UserAchievements" ("userId", "achievementId")
	SELECT $1, unnest($2::int[])
	ON CONFLICT DO NOTHING
`
