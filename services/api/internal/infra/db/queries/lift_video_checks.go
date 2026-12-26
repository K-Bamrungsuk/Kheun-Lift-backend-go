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

// Admin only

// Deleted lifts count on purpose. Skipped checks have no result, so nothing below counts them.
const liftVideoCheckResultsForAdmin = `
	WITH checked AS (
		SELECT l."id", l."userId", l."videoUrl", l."rejectCategory"::text AS "category", c."flags",
		       c."observation", (c."observation"->>'liftVisible')::boolean AS "liftVisible",
		       CASE
		           WHEN c."autoRejected" THEN 'auto_rejected'
		           WHEN c."status" = 'done' AND cardinality(c."flags") > 0 THEN 'flagged'
		           WHEN c."status" = 'done' THEN 'unflagged'
		           WHEN c."status" = 'failed' AND c."errorCode" = 'unsupported_video' THEN 'cant_open'
		           WHEN c."status" = 'failed' THEN 'failed'
		           WHEN c."status" = 'queued' THEN 'waiting'
		       END AS "result",
		       CASE
		           WHEN l."status" IN ('rejected', 'revoked') THEN 'rejected'
		           WHEN l."status" = 'pending' AND l."deletedAt" IS NOT NULL THEN NULL
		           ELSE l."status"
		       END AS "decision"
		FROM "LiftVideoChecks" c
		JOIN "Lifts" l ON l."id" = c."liftId"
	)
`

// The EXISTS finds a later lift with the same video, where an admin saw a real lift: verified, or rejected for how it was done.
// Its pattern finds the video id in every link that youtubePattern in entity/video_url.go accepts; change them together.
// The observation keys are the JSON names in ai-verifier's videocheck/dto.go: after a rename there, the counts go wrong silently.
const CountLiftVideoCheckResultsForAdmin = liftVideoCheckResultsForAdmin + `
	SELECT count(*) FILTER (WHERE "result" = 'flagged'),
	       count(*) FILTER (WHERE "result" = 'flagged' AND "decision" = 'verified'),
	       count(*) FILTER (WHERE "result" = 'flagged' AND "decision" = 'rejected'),
	       count(*) FILTER (WHERE "result" = 'flagged' AND "decision" = 'pending'),
	       count(*) FILTER (WHERE "result" = 'unflagged'),
	       count(*) FILTER (WHERE "result" = 'unflagged' AND "decision" = 'verified'),
	       count(*) FILTER (WHERE "result" = 'unflagged' AND "decision" = 'rejected'),
	       count(*) FILTER (WHERE "result" = 'unflagged' AND "decision" = 'pending'),
	       count(*) FILTER (WHERE "result" = 'auto_rejected'),
	       count(*) FILTER (WHERE "result" = 'auto_rejected' AND EXISTS (
	           SELECT 1 FROM "Lifts" again
	           WHERE again."userId" = checked."userId" AND again."id" > checked."id"
	             AND (again."status" = 'verified' OR again."rejectCategory" IN ('range_of_motion', 'lockout', 'spotter_help'))
	             AND strpos(again."videoUrl", substring(checked."videoUrl" FROM '(?:[?&]v=|/)([A-Za-z0-9_-]{11})(?:[?&#/]|$)')) > 0
	       )),
	       count(*) FILTER (WHERE "result" = 'unflagged' AND "decision" = 'rejected'
	           AND "category" IN ('log_mismatch', 'spotter_help', 'video_problem')),
	       count(*) FILTER (WHERE "result" = 'cant_open'),
	       count(*) FILTER (WHERE "result" = 'failed'),
	       count(*) FILTER (WHERE "result" = 'waiting'),
	       count(*) FILTER (WHERE "liftVisible"),
	       count(*) FILTER (WHERE "liftVisible" AND "observation"->>'exercise' = 'unclear'),
	       count(*) FILTER (WHERE "liftVisible" AND "observation"->>'reps' IS NULL),
	       count(*) FILTER (WHERE "liftVisible" AND "observation"->>'weightKg' IS NULL),
	       count(*) FILTER (WHERE "liftVisible" AND "observation"->>'spotterTouch' = 'unclear')
	FROM checked
`

// The CASE is the reject category that agrees with each flag. A new flag needs a line here, unless it is a log mismatch.
// A category that is new here also belongs in the missed count of CountLiftVideoCheckResultsForAdmin.
const CountLiftVideoCheckFlagsForAdmin = liftVideoCheckResultsForAdmin + `
	SELECT flag, count(*),
	       count(*) FILTER (WHERE "decision" = 'verified'),
	       count(*) FILTER (WHERE "decision" = 'rejected'),
	       count(*) FILTER (WHERE "decision" = 'rejected' AND "category" = CASE flag
	           WHEN 'spotter_touch' THEN 'spotter_help'
	           WHEN 'unrelated_video' THEN 'video_problem'
	           WHEN 'video_unclear' THEN 'video_problem'
	           ELSE 'log_mismatch'
	       END),
	       count(*) FILTER (WHERE "decision" = 'pending')
	FROM checked, unnest("flags") AS flag
	WHERE "result" = 'flagged'
	GROUP BY flag
	ORDER BY count(*) DESC, flag
`
