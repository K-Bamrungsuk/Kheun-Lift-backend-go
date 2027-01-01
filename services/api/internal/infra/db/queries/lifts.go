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

// $1 is the owner search; a NULL filter matches every lift.
const liftFilterForAdmin = userSearchForAdmin + `
	  AND CASE $2::text
	      WHEN 'deleted' THEN l."deletedAt" IS NOT NULL
	      ELSE ($2 IS NULL OR l."status"::text = $2) AND l."deletedAt" IS NULL
	  END
	  AND ($3::integer IS NULL OR l."exerciseId" = $3)
	  AND ($4::"Gender" IS NULL OR w."gender" = $4)
	  AND ($5::integer IS NULL OR l."weightClassId" = $5)
	  AND ($6::text IS NULL OR CASE $6
	      WHEN 'flagged' THEN c."status" = 'done' AND cardinality(c."flags") > 0
	      WHEN 'unflagged' THEN c."status" = 'done' AND cardinality(c."flags") = 0
	      WHEN 'failed' THEN c."status" = 'failed'
	      WHEN 'none' THEN c."status" IS NULL OR c."status" NOT IN ('done', 'failed')
	      ELSE $6 = ANY(c."flags")
	  END)
	  AND ($7::boolean IS NULL OR (l."retiredAt" IS NOT NULL) = $7)
`

const listLiftsForAdmin = liftColumnsForAdmin + `FROM "Lifts" l` + liftJoinsForAdmin + `WHERE ` + liftFilterForAdmin

// ListLiftsForAdmin is keyed by sort. Ids follow insert order.
var ListLiftsForAdmin = map[string]string{
	"newest":   listLiftsForAdmin + `ORDER BY l."id" DESC LIMIT $8 OFFSET $9`,
	"oldest":   listLiftsForAdmin + `ORDER BY l."id" LIMIT $8 OFFSET $9`,
	"reviewed": listLiftsForAdmin + `ORDER BY l."reviewedAt" DESC NULLS LAST, l."id" DESC LIMIT $8 OFFSET $9`,
}

// FILTER on one row keeps an empty status at 0.
const CountLiftsByStatusForAdmin = `
	SELECT count(*) FILTER (WHERE l."status" = 'pending'), count(*) FILTER (WHERE l."status" = 'verified'),
	       count(*) FILTER (WHERE l."status" = 'rejected'), count(*) FILTER (WHERE l."status" = 'revoked')
	FROM "Lifts" l WHERE l."deletedAt" IS NULL
`

const CountLiftsByWeightClassForAdmin = `SELECT ` + weightClassCountColumnsForAdmin + `
	FROM "Lifts" l` + liftJoinsForAdmin + `WHERE ` + liftFilterForAdmin + weightClassCountGroupForAdmin

// Locks the owner too, so two lifts of one user verified at the same time see each other when achievements are unlocked.
// The owner goes first, the order a weight class change locks in.
const LockLiftStatus = `
	WITH owner AS (
		SELECT "id" FROM "Users" WHERE "id" = (SELECT "userId" FROM "Lifts" WHERE "id" = $1) FOR UPDATE
	)
	SELECT l."status"
	FROM owner
	JOIN "Lifts" l ON l."userId" = owner."id"
	WHERE l."id" = $1 AND l."deletedAt" IS NULL
	FOR UPDATE OF l
`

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
