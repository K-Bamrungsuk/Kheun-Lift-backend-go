package queries

const CreateUser = `
	INSERT INTO "Users" ("username", "email", "password", "updatedAt")
	VALUES ($1, $2, $3, CURRENT_TIMESTAMP)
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

// strpos matches %, _ and \ literally, and an empty search matches every row.
const userSearchForAdmin = `(strpos(lower("username"), lower($1::text)) > 0 OR strpos(lower("email"), lower($1::text)) > 0)`

const ListUsersForAdmin = `
	SELECT "id", "username", "email", "profileImage", "role", "gender", "bodyWeight", "createdAt"
	FROM "Users"
	WHERE ` + userSearchForAdmin + ` AND ($2::integer IS NULL OR "id" < $2)
	ORDER BY "id" DESC
	LIMIT $3
`

const CountUsersForAdmin = `SELECT count(*) FROM "Users" WHERE ` + userSearchForAdmin
