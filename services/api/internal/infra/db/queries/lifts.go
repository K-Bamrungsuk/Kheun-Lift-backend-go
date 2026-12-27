package queries

const liftColumns = `
	SELECT l."id", l."userId", l."exerciseId", l."weightClassId",
	       l."weight", l."reps", l."bodyWeight", l."caption", l."videoUrl", l."status", l."rejectCategory", l."rejectReason", l."retiredAt",
	       l."createdAt", l."updatedAt", u."username", u."profileImage", e."name", w."name", w."gender"
`

const liftJoins = `
	JOIN "Users" u ON u."id" = l."userId"
	JOIN "Exercises" e ON e."id" = l."exerciseId"
	JOIN "WeightClasses" w ON w."id" = l."weightClassId"
`

const ListLiftsByUser = liftColumns + `FROM "Lifts" l` + liftJoins + `
	WHERE l."userId" = $1 AND l."deletedAt" IS NULL
	ORDER BY l."createdAt" DESC, l."id" DESC
`

const ListVerifiedLiftsByUser = liftColumns + `FROM "Lifts" l` + liftJoins + `
	WHERE l."userId" = $1 AND l."status" = 'verified' AND l."deletedAt" IS NULL
	ORDER BY l."createdAt" DESC, l."id" DESC
`

const GetLiftByID = liftColumns + `FROM "Lifts" l` + liftJoins + `
	WHERE l."id" = $1 AND l."deletedAt" IS NULL
	  AND (l."status" = 'verified' OR l."userId" = $2
	       OR EXISTS (SELECT 1 FROM "Users" WHERE "id" = $2 AND "role" = 'admin'))
`

// Admin only

const liftColumnsForAdmin = liftColumns + `, l."reviewedAt", r."id", r."username", l."deletedAt", u."email",
	       c."status", c."flags", c."observation", c."errorCode", c."autoRejected", c."attempts", c."checkedAt"
`

const liftJoinsForAdmin = liftJoins + `LEFT JOIN "Users" r ON r."id" = l."reviewedBy"
	LEFT JOIN "LiftVideoChecks" c ON c."liftId" = l."id"
`

// $1 is the owner search; a NULL status or exercise means no filter.
const liftFilterForAdmin = userSearchForAdmin + ` AND ($2::"LiftStatus" IS NULL OR l."status" = $2) AND ($3::integer IS NULL OR l."exerciseId" = $3) AND l."deletedAt" IS NULL`

// Ids follow insert order: the pending queue is oldest first, everything else is newest first.
const ListLiftsOldestForAdmin = liftColumnsForAdmin + `FROM "Lifts" l` + liftJoinsForAdmin + `
	WHERE ` + liftFilterForAdmin + `
	ORDER BY l."id"
	LIMIT $4 OFFSET $5
`

const ListLiftsNewestForAdmin = liftColumnsForAdmin + `FROM "Lifts" l` + liftJoinsForAdmin + `
	WHERE ` + liftFilterForAdmin + `
	ORDER BY l."id" DESC
	LIMIT $4 OFFSET $5
`

const CountLiftsForAdmin = `SELECT count(*) FROM "Lifts" l JOIN "Users" u ON u."id" = l."userId" WHERE ` + liftFilterForAdmin

// Ignores the list filters; FILTER on one row keeps an empty status at 0.
const CountLiftsByStatusForAdmin = `
	SELECT count(*) FILTER (WHERE "status" = 'pending'), count(*) FILTER (WHERE "status" = 'verified'),
	       count(*) FILTER (WHERE "status" = 'rejected'), count(*) FILTER (WHERE "status" = 'revoked')
	FROM "Lifts" WHERE "deletedAt" IS NULL
`

const LockLiftStatus = `SELECT "status" FROM "Lifts" WHERE "id" = $1 AND "deletedAt" IS NULL FOR UPDATE`

const UpdateLiftStatus = `
	WITH updated AS (
		UPDATE "Lifts"
		SET "status" = $2, "rejectCategory" = $3, "rejectReason" = $4,
		    "reviewedBy" = $5, "reviewedAt" = CURRENT_TIMESTAMP, "updatedAt" = CURRENT_TIMESTAMP
		WHERE "id" = $1
		RETURNING *
	)
` + liftColumnsForAdmin + `FROM updated l` + liftJoinsForAdmin

// $2 is all, deleted or a status; only all and deleted show deleted lifts.
const userLiftFilterForAdmin = `l."userId" = $1 AND CASE $2::text
	WHEN 'all' THEN true
	WHEN 'deleted' THEN l."deletedAt" IS NOT NULL
	ELSE l."status"::text = $2 AND l."deletedAt" IS NULL
END`

const ListLiftsByUserForAdmin = liftColumnsForAdmin + `FROM "Lifts" l` + liftJoinsForAdmin + `
	WHERE ` + userLiftFilterForAdmin + `
	ORDER BY l."id" DESC
	LIMIT $3 OFFSET $4
`

// The total follows the filter; the five counts ignore it.
const CountLiftsByUserForAdmin = `
	SELECT count(*) FILTER (WHERE ` + userLiftFilterForAdmin + `),
	       ` + liftCountColumnsForAdmin + `
	FROM "Lifts" l WHERE l."userId" = $1
`

// All users

const LiftExists = `
	SELECT EXISTS (
		SELECT 1 FROM "Lifts"
		WHERE "userId" = $1 AND "exerciseId" = $2
		  AND "weight" = $3 AND "reps" = $4
		  AND "status" NOT IN ('rejected', 'revoked')
		  AND "deletedAt" IS NULL AND "retiredAt" IS NULL
	)
`

// Deleted lifts count on purpose, so deleting a lift before changing class does not free its video.
const RetiredLiftVideoExists = `
	SELECT EXISTS (
		SELECT 1 FROM "Lifts"
		WHERE "userId" = $1 AND "exerciseId" = $2 AND "retiredAt" IS NOT NULL
		  AND strpos("videoUrl", $3) > 0
	)
`

// Deleted lifts are retired too, for RetiredLiftVideoExists.
const RetireLiftsByUser = `
	UPDATE "Lifts"
	SET "retiredAt" = CURRENT_TIMESTAMP, "updatedAt" = CURRENT_TIMESTAMP
	WHERE "userId" = $1 AND "status" IN ('pending', 'verified') AND "retiredAt" IS NULL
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
		WHERE "id" = $1 AND "userId" = $2 AND "deletedAt" IS NULL
		RETURNING *
	)
` + liftColumns + `FROM updated l` + liftJoins

const DeleteLift = `
	UPDATE "Lifts"
	SET "deletedAt" = CURRENT_TIMESTAMP, "updatedAt" = CURRENT_TIMESTAMP
	WHERE "id" = $1 AND "userId" = $2 AND "deletedAt" IS NULL
`
