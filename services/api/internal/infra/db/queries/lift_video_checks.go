package queries

const QueueLiftVideoCheck = `INSERT INTO "LiftVideoChecks" ("liftId") VALUES ($1)`

// SKIP LOCKED keeps two API instances (during a deploy) off the same job.
// The 5 minute lease outlasts one call to ai-verifier.
const ClaimLiftVideoCheck = `
	WITH due AS (
		SELECT "liftId" FROM "LiftVideoChecks"
		WHERE "status" = 'queued' AND "nextAttemptAt" <= CURRENT_TIMESTAMP
		ORDER BY "nextAttemptAt"
		LIMIT 1
		FOR UPDATE SKIP LOCKED
	)
	UPDATE "LiftVideoChecks" c
	SET "attempts" = c."attempts" + 1, "nextAttemptAt" = CURRENT_TIMESTAMP + INTERVAL '5 minutes'
	FROM due, "Lifts" l, "Exercises" e
	WHERE c."liftId" = due."liftId" AND l."id" = c."liftId" AND e."id" = l."exerciseId"
	RETURNING c."liftId", l."userId", c."attempts", l."videoUrl", e."name", l."weight", l."reps",
	          l."status" = 'pending' AND l."deletedAt" IS NULL
`

const NextLiftVideoCheckDelay = `
	SELECT EXTRACT(EPOCH FROM min("nextAttemptAt") - CURRENT_TIMESTAMP)::float8
	FROM "LiftVideoChecks" WHERE "status" = 'queued'
`

// The lift is locked before the check row, the same order an account deletion uses, so they cannot deadlock.
const lockLiftForVideoCheck = `WITH lift AS (SELECT "id" FROM "Lifts" WHERE "id" = $1 FOR KEY SHARE)
	UPDATE "LiftVideoChecks" c
`

// The attempt number fences off a worker whose lease expired.
const whereLiftVideoCheckClaimed = `
	FROM lift
	WHERE c."liftId" = lift."id" AND c."attempts" = $2 AND c."status" = 'queued'
`

const SaveLiftVideoCheckResult = lockLiftForVideoCheck + `
	SET "status" = 'done', "errorCode" = NULL, "flags" = $3, "observation" = $4, "model" = $5,
	    "promptVersion" = $6, "autoRejected" = $7, "checkedAt" = CURRENT_TIMESTAMP
` + whereLiftVideoCheckClaimed

const SaveUncheckedLiftVideoCheck = lockLiftForVideoCheck + `
	SET "status" = $3, "errorCode" = $4, "nextAttemptAt" = CURRENT_TIMESTAMP + make_interval(secs => $5)
` + whereLiftVideoCheckClaimed

// Deleted lifts count on purpose.
const LiftVideoAutoRejectedBefore = `
	SELECT EXISTS (
		SELECT 1 FROM "LiftVideoChecks" c
		JOIN "Lifts" l ON l."id" = c."liftId"
		WHERE l."userId" = $1 AND c."autoRejected" AND strpos(l."videoUrl", $2) > 0
	)
`
