package queries

// Replaces the old OTP, at most 5 times per 24h and once per 60s. RowsAffected is 0 when a limit blocks it.
// Shared by sign-up and password reset, which both name their table "previous".
const replaceOTP = ` DO UPDATE SET
		"otpHash" = EXCLUDED."otpHash",
		"expiresAt" = EXCLUDED."expiresAt",
		"attempts" = 0,
		"sentAt" = CURRENT_TIMESTAMP,
		"sendCount" = CASE
			WHEN previous."windowStart" <= CURRENT_TIMESTAMP - interval '24 hours' THEN 1
			ELSE previous."sendCount" + 1
		END,
		"windowStart" = CASE
			WHEN previous."windowStart" <= CURRENT_TIMESTAMP - interval '24 hours' THEN CURRENT_TIMESTAMP
			ELSE previous."windowStart"
		END
	WHERE previous."sentAt" <= CURRENT_TIMESTAMP - interval '60 seconds'
		AND (previous."windowStart" <= CURRENT_TIMESTAMP - interval '24 hours' OR previous."sendCount" < 5)
`

// RowsAffected is also 0 when the email is unknown.
const RequestPasswordReset = `
	INSERT INTO "PasswordResets" AS previous ("userId", "otpHash", "expiresAt", "attempts", "sentAt", "sendCount", "windowStart")
	SELECT "id", $2::bytea, CURRENT_TIMESTAMP + interval '10 minutes', 0, CURRENT_TIMESTAMP, 1, CURRENT_TIMESTAMP
	FROM "Users"
	WHERE "email" = $1
	ON CONFLICT ("userId")` + replaceOTP

const ConsumeResetAttempt = `
	UPDATE "PasswordResets" pr
	SET "attempts" = pr."attempts" + 1
	FROM "Users" u
	WHERE u."id" = pr."userId"
		AND u."email" = $1
		AND pr."expiresAt" > CURRENT_TIMESTAMP
		AND pr."attempts" < 5
	RETURNING pr."userId", pr."otpHash"
`

const DeletePasswordReset = `
	DELETE FROM "PasswordResets"
	WHERE "userId" = $1 AND "otpHash" = $2
`
