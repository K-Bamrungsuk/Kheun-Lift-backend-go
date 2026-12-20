package queries

const liftColumns = `
	SELECT l."id", l."userId", l."exerciseId", l."weightClassId",
	       l."weight", l."reps", l."bodyWeight", l."caption", l."videoUrl", l."status", l."rejectCategory", l."rejectReason",
	       l."createdAt", l."updatedAt", u."username", u."profileImage", e."name", w."name", w."gender"
`

const liftJoins = `
	JOIN "Users" u ON u."id" = l."userId"
	JOIN "Exercises" e ON e."id" = l."exerciseId"
	JOIN "WeightClasses" w ON w."id" = l."weightClassId"
`

const ListLiftsByUser = liftColumns + `FROM "Lifts" l` + liftJoins + `
	WHERE l."userId" = $1
	ORDER BY l."createdAt" DESC, l."id" DESC
`

const ListVerifiedLiftsByUser = liftColumns + `FROM "Lifts" l` + liftJoins + `
	WHERE l."userId" = $1 AND l."status" = 'verified'
	ORDER BY l."createdAt" DESC, l."id" DESC
`

const GetLiftByID = liftColumns + `FROM "Lifts" l` + liftJoins + `
	WHERE l."id" = $1
	  AND (l."status" = 'verified' OR l."userId" = $2
	       OR EXISTS (SELECT 1 FROM "Users" WHERE "id" = $2 AND "role" = 'admin'))
`

// Oldest first by id: ids follow insert order.
// shortcut: no limit, verified and rejected grow forever; add cursor paging (?cursor=<id>, 20 per page) once the admin page lists them.
const ListLiftsByStatus = liftColumns + `FROM "Lifts" l` + liftJoins + `
	WHERE l."status" = $1
	ORDER BY l."id"
`

const LockLiftStatus = `SELECT "status" FROM "Lifts" WHERE "id" = $1 FOR UPDATE`

const UpdateLiftStatus = `
	WITH updated AS (
		UPDATE "Lifts"
		SET "status" = $2, "rejectCategory" = $3, "rejectReason" = $4, "updatedAt" = CURRENT_TIMESTAMP
		WHERE "id" = $1
		RETURNING *
	)
` + liftColumns + `FROM updated l` + liftJoins

const LiftExists = `
	SELECT EXISTS (
		SELECT 1 FROM "Lifts"
		WHERE "userId" = $1 AND "exerciseId" = $2
		  AND "weight" = $3 AND "reps" = $4
		  AND "status" <> 'rejected'
	)
`

const InsertLift = `
	WITH inserted AS (
		INSERT INTO "Lifts" (
			"userId", "exerciseId", "weightClassId", "weight", "reps",
			"caption", "videoUrl", "bodyWeight", "status", "updatedAt"
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending', CURRENT_TIMESTAMP)
		RETURNING *
	)
` + liftColumns + `FROM inserted l` + liftJoins

const UpdateLiftCaption = `
	WITH updated AS (
		UPDATE "Lifts"
		SET "caption" = $3, "updatedAt" = CURRENT_TIMESTAMP
		WHERE "id" = $1 AND "userId" = $2
		RETURNING *
	)
` + liftColumns + `FROM updated l` + liftJoins

const DeleteLift = `DELETE FROM "Lifts" WHERE "id" = $1 AND "userId" = $2`
