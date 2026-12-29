package queries

const AddLiftVideoCheckLog = `
	INSERT INTO "LiftVideoCheckLogs" ("liftId", "attempt", "outcome", "durationMs", "model", "promptVersion")
	VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''))
`

// Admin only

// $1 is all, checked, auto_rejected or failed; every other outcome in the table is an error code.
const logOutcomeFilterForAdmin = `CASE $1::text
	WHEN 'all' THEN true
	WHEN 'failed' THEN g."outcome" NOT IN ('checked', 'auto_rejected')
	ELSE g."outcome" = $1
END`

const listLiftVideoCheckLogsForAdmin = liftColumnsForAdmin + `,
	       g."id", g."attempt", g."outcome", g."durationMs", g."model", g."promptVersion", g."createdAt"
	FROM "LiftVideoCheckLogs" g
	JOIN "Lifts" l ON l."id" = g."liftId"` + liftJoinsForAdmin + `
	WHERE ` + logOutcomeFilterForAdmin

// ListLiftVideoCheckLogsForAdmin is keyed by sort. Ids follow insert order.
var ListLiftVideoCheckLogsForAdmin = map[string]string{
	"newest": listLiftVideoCheckLogsForAdmin + ` ORDER BY g."id" DESC LIMIT $2 OFFSET $3`,
	"oldest": listLiftVideoCheckLogsForAdmin + ` ORDER BY g."id" LIMIT $2 OFFSET $3`,
}

// The total follows the filter; the three counts ignore it.
const CountLiftVideoCheckLogsForAdmin = `
	SELECT count(*) FILTER (WHERE ` + logOutcomeFilterForAdmin + `),
	       count(*) FILTER (WHERE g."outcome" = 'checked'),
	       count(*) FILTER (WHERE g."outcome" = 'auto_rejected'),
	       count(*) FILTER (WHERE g."outcome" NOT IN ('checked', 'auto_rejected'))
	FROM "LiftVideoCheckLogs" g
`
