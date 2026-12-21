package queries

// Same limits as RequestPasswordReset; RowsAffected is 0 when the email already has a User or a limit blocks it.
// shortcut: expired rows stay until the same email signs up again; add a cleanup job if the table grows.
const RequestRegistration = `
	INSERT INTO "Registrations" ("email", "codeHash", "expiresAt", "attempts", "sentAt", "sendCount", "windowStart")
	SELECT $1, $2::bytea, CURRENT_TIMESTAMP + interval '10 minutes', 0, CURRENT_TIMESTAMP, 1, CURRENT_TIMESTAMP
	WHERE NOT EXISTS (SELECT 1 FROM "Users" WHERE "email" = $1)
	ON CONFLICT ("email") DO UPDATE SET
		"codeHash" = EXCLUDED."codeHash",
		"expiresAt" = EXCLUDED."expiresAt",
		"attempts" = 0,
		"sentAt" = CURRENT_TIMESTAMP,
		"sendCount" = CASE
			WHEN "Registrations"."windowStart" <= CURRENT_TIMESTAMP - interval '24 hours' THEN 1
			ELSE "Registrations"."sendCount" + 1
		END,
		"windowStart" = CASE
			WHEN "Registrations"."windowStart" <= CURRENT_TIMESTAMP - interval '24 hours' THEN CURRENT_TIMESTAMP
			ELSE "Registrations"."windowStart"
		END
	WHERE "Registrations"."sentAt" <= CURRENT_TIMESTAMP - interval '60 seconds'
		AND ("Registrations"."windowStart" <= CURRENT_TIMESTAMP - interval '24 hours' OR "Registrations"."sendCount" < 5)
`

const ConsumeRegistrationAttempt = `
	UPDATE "Registrations"
	SET "attempts" = "attempts" + 1
	WHERE "email" = $1
		AND "expiresAt" > CURRENT_TIMESTAMP
		AND "attempts" < 5
	RETURNING "codeHash"
`

const DeleteRegistration = `
	DELETE FROM "Registrations"
	WHERE "email" = $1 AND "codeHash" = $2
`
