package queries

// Clears the user's expired sessions in the same round trip, so the table does not grow forever.
const CreateSession = `
	WITH expired AS (
		DELETE FROM "Sessions"
		WHERE "userId" = $2 AND "expiresAt" <= CURRENT_TIMESTAMP
	)
	INSERT INTO "Sessions" ("tokenHash", "userId", "expiresAt")
	VALUES ($1, $2, $3)
`

const FindSessionUser = `
	SELECT
		u."id", u."username", u."email", u."role", u."profileImage",
		u."bodyWeight", u."height", u."gender", u."dateOfBirth",
		u."createdAt", u."updatedAt"
	FROM "Sessions" s
	JOIN "Users" u ON u."id" = s."userId"
	WHERE s."tokenHash" = $1
	  AND s."expiresAt" > CURRENT_TIMESTAMP
`

const DeleteSession = `
	DELETE FROM "Sessions"
	WHERE "tokenHash" = $1
`

const DeleteSessionsByUser = `
	DELETE FROM "Sessions"
	WHERE "userId" = $1
`
