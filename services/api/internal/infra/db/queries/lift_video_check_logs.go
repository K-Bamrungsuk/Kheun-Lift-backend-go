package queries

const AddLiftVideoCheckLog = `
	INSERT INTO "LiftVideoCheckLogs" ("liftId", "attempt", "outcome", "durationMs", "model", "promptVersion")
	VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''))
`
