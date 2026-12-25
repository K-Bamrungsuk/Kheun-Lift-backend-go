package queries

// RowsAffected is also 0 when the email already has a User.
// shortcut: expired rows stay until the same email signs up again; add a cleanup job if the table grows.
const RequestRegistration = `
	INSERT INTO "Registrations" AS previous ("email", "otpHash", "expiresAt", "attempts", "sentAt", "sendCount", "windowStart")
	SELECT $1, $2::bytea, CURRENT_TIMESTAMP + interval '10 minutes', 0, CURRENT_TIMESTAMP, 1, CURRENT_TIMESTAMP
	WHERE NOT EXISTS (SELECT 1 FROM "Users" WHERE "email" = $1)
	ON CONFLICT ("email")` + replaceOTP

const ConsumeRegistrationAttempt = `
	UPDATE "Registrations"
	SET "attempts" = "attempts" + 1
	WHERE "email" = $1
		AND "expiresAt" > CURRENT_TIMESTAMP
		AND "attempts" < 5
	RETURNING "otpHash"
`

const DeleteRegistration = `
	DELETE FROM "Registrations"
	WHERE "email" = $1 AND "otpHash" = $2
`
