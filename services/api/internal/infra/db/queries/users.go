package queries

const CreateUser = `
	INSERT INTO "Users" ("username", "email", "password", "termsAcceptedAt", "updatedAt")
	VALUES ($1, $2, $3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	-- A taken username returns no row instead of an error, so a surrounding transaction stays usable for a retry.
	ON CONFLICT ("username") DO NOTHING
	RETURNING
		"id", "username", "email", "role", "profileImage",
		"bodyWeight", "height", "gender", "dateOfBirth",
		"createdAt", "updatedAt"
`

const FindLoginUser = `
	SELECT "id", "username", "email", "password"
	FROM "Users"
	WHERE "email" = $1
`

const GetUserByID = `
	SELECT "id", "username", "profileImage", "gender", "bodyWeight", "height"
	FROM "Users"
	WHERE "id" = $1
`

const LockUserProfile = `
	SELECT "bodyWeight", "gender"
	FROM "Users"
	WHERE "id" = $1
	FOR UPDATE
`

const DeleteUser = `DELETE FROM "Users" WHERE "id" = $1`

const ClearProfileImage = `
	UPDATE "Users"
	SET "profileImage" = NULL, "updatedAt" = CURRENT_TIMESTAMP
	WHERE "id" = $1
`

const UpdateUser = `
	UPDATE "Users"
	SET
		"username" = COALESCE($2, "username"),
		"bodyWeight" = COALESCE($3, "bodyWeight"),
		"height" = CASE WHEN $8::boolean THEN NULL ELSE COALESCE($4, "height") END,
		"gender" = COALESCE($5, "gender"),
		"dateOfBirth" = CASE WHEN $9::boolean THEN NULL ELSE COALESCE($6, "dateOfBirth") END,
		"profileImage" = COALESCE($7, "profileImage"),
		"updatedAt" = CURRENT_TIMESTAMP
	WHERE "id" = $1
	RETURNING
		"id", "username", "email", "role", "profileImage",
		"bodyWeight", "height", "gender", "dateOfBirth",
		"createdAt", "updatedAt"
`

const UpdatePassword = `
	UPDATE "Users"
	SET "password" = $2, "updatedAt" = CURRENT_TIMESTAMP
	WHERE "id" = $1
`

// Admin only

// Shared with the lift queue, so the search is always $1. strpos matches %, _ and \ literally, and an empty search matches every row.
const userSearchForAdmin = `(strpos(lower(u."username"), lower($1::text)) > 0 OR strpos(lower(u."email"), lower($1::text)) > 0 OR u."id"::text = $1)`

// Deleted lifts count only as deleted. Shared with the admin history, so the counting is written once.
const liftCountColumnsForAdmin = `count(*) FILTER (WHERE "status" = 'pending' AND "deletedAt" IS NULL),
	       count(*) FILTER (WHERE "status" = 'verified' AND "deletedAt" IS NULL),
	       count(*) FILTER (WHERE "status" = 'rejected' AND "deletedAt" IS NULL),
	       count(*) FILTER (WHERE "status" = 'revoked' AND "deletedAt" IS NULL),
	       count("deletedAt")`

// The class boundaries must match FindUserWeightClass in weightclasses.go.
const userSelectForAdmin = `
	SELECT u."id", u."username", u."email", u."profileImage", u."role", u."gender", u."bodyWeight", u."createdAt",
	       w."id", w."name", w."gender", c.*
	FROM "Users" u
	LEFT JOIN "WeightClasses" w ON w."gender" = u."gender" AND w."minWeight" < u."bodyWeight"
	     AND (w."maxWeight" >= u."bodyWeight" OR w."maxWeight" IS NULL)
	CROSS JOIN LATERAL (
		SELECT ` + liftCountColumnsForAdmin + `
		FROM "Lifts" WHERE "userId" = u."id"
	) c
`

const GetUserForAdmin = userSelectForAdmin + `WHERE u."id" = $1`

const ListUsersForAdmin = userSelectForAdmin + `
	WHERE ` + userSearchForAdmin + `
	ORDER BY u."id" DESC
	LIMIT $2 OFFSET $3
`

const CountUsersForAdmin = `SELECT count(*) FROM "Users" u WHERE ` + userSearchForAdmin
