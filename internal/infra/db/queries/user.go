package queries

const GetUserByID = `
	SELECT "id", "username", "profileImage", "gender", "bodyWeight", "height"
	FROM "User"
	WHERE "id" = $1
`

const LockUserProfile = `
	SELECT "bodyWeight", "gender"
	FROM "User"
	WHERE "id" = $1
	FOR UPDATE
`

const DeleteUser = `DELETE FROM "User" WHERE "id" = $1`

const ClearProfileImage = `
	UPDATE "User"
	SET "profileImage" = NULL, "updatedAt" = CURRENT_TIMESTAMP
	WHERE "id" = $1
`

const UpdateUser = `
	UPDATE "User"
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
		"id", "username", "email", "profileImage",
		"bodyWeight", "height", "gender", "dateOfBirth",
		"createdAt", "updatedAt"
`
