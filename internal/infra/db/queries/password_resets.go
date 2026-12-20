package queries

// Sends at most 5 per user per 24h and one per 60s; RowsAffected is 0 when the email is unknown or a limit blocks it.
const RequestPasswordReset = `
	INSERT INTO "PasswordResets" ("userId", "codeHash", "expiresAt", "attempts", "sentAt", "sendCount", "windowStart")
	SELECT "id", $2::bytea, CURRENT_TIMESTAMP + interval '10 minutes', 0, CURRENT_TIMESTAMP, 1, CURRENT_TIMESTAMP
	FROM "Users"
	WHERE "email" = $1
	ON CONFLICT ("userId") DO UPDATE SET
		"codeHash" = EXCLUDED."codeHash",
		"expiresAt" = EXCLUDED."expiresAt",
		"attempts" = 0,
		"sentAt" = CURRENT_TIMESTAMP,
		"sendCount" = CASE
			WHEN "PasswordResets"."windowStart" <= CURRENT_TIMESTAMP - interval '24 hours' THEN 1
			ELSE "PasswordResets"."sendCount" + 1
		END,
		"windowStart" = CASE
			WHEN "PasswordResets"."windowStart" <= CURRENT_TIMESTAMP - interval '24 hours' THEN CURRENT_TIMESTAMP
			ELSE "PasswordResets"."windowStart"
		END
	WHERE "PasswordResets"."sentAt" <= CURRENT_TIMESTAMP - interval '60 seconds'
		AND ("PasswordResets"."windowStart" <= CURRENT_TIMESTAMP - interval '24 hours' OR "PasswordResets"."sendCount" < 5)
`

const ConsumeResetAttempt = `
	UPDATE "PasswordResets" pr
	SET "attempts" = pr."attempts" + 1
	FROM "Users" u
	WHERE u."id" = pr."userId"
		AND u."email" = $1
		AND pr."expiresAt" > CURRENT_TIMESTAMP
		AND pr."attempts" < 5
	RETURNING pr."userId", pr."codeHash"
`

const DeletePasswordReset = `
	DELETE FROM "PasswordResets"
	WHERE "userId" = $1 AND "codeHash" = $2
`
