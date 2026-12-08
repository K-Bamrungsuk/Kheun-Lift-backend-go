package queries

const LeaderboardWeightClassGender = `
	SELECT "gender" FROM "WeightClass" WHERE "id" = $1
`

// Shared by ListLeaderboard and LeaderboardStandings. Params: $1 exerciseId (NULL = all), $2 weightClassId, $3 gender.
// shortcut: timestamps are stored as UTC; normalize legacy rows before supporting other database time zones.
const rankedLeaderboard = `
	WITH best_lifts AS (
		SELECT DISTINCT ON (l."exerciseId", l."userId")
		       l."id", l."userId", l."exerciseId", l."weightClassId",
		       l."weight", l."reps", l."caption", l."videoUrl", l."status",
		       l."createdAt", l."updatedAt",
		       jsonb_build_object(
		           'id', u."id", 'username', u."username",
		           'profileImage', u."profileImage", 'gender', u."gender",
		           'bodyWeight', u."bodyWeight"
		       ) AS public_user
		FROM "LiftRecord" l
		JOIN "User" u ON u."id" = l."userId"
		WHERE l."status" = 'verified'
		  AND ($1::integer IS NULL OR l."exerciseId" = $1)
		  AND ($2::integer IS NULL OR l."weightClassId" = $2)
		  -- Use the class the lift was filed under, so changing profile gender does not move old lifts.
		  AND ($3::"Gender" IS NULL OR l."weightClassId" IN (SELECT "id" FROM "WeightClass" WHERE "gender" = $3))
		ORDER BY l."exerciseId", l."userId", l."weight" DESC, l."reps" DESC,
		         l."createdAt", l."id"
	), ranked AS (
		SELECT l."exerciseId", l."userId",
		       row_number() OVER ranking AS rank,
		       count(*) OVER (PARTITION BY l."exerciseId") AS total,
		       jsonb_build_object(
		           'id', l."id", 'userId', l."userId",
		           'exerciseId', l."exerciseId", 'weightClassId', l."weightClassId",
		           'weight', l."weight", 'reps', l."reps",
		           'caption', l."caption", 'videoUrl', l."videoUrl", 'status', l."status",
		           'createdAt', to_char(l."createdAt", 'YYYY-MM-DD"T"HH24:MI:SS.MS"Z"'),
		           'updatedAt', to_char(l."updatedAt", 'YYYY-MM-DD"T"HH24:MI:SS.MS"Z"'),
		           'rank', row_number() OVER ranking,
		           'user', l.public_user,
		           'exercise', jsonb_build_object(
		               'id', e."id", 'name', e."name", 'description', e."description"
		           ),
		           'weightClass', jsonb_build_object(
		               'id', w."id", 'name', w."name", 'gender', w."gender",
		               'minWeight', w."minWeight", 'maxWeight', w."maxWeight",
		               'createdAt', to_char(w."createdAt", 'YYYY-MM-DD"T"HH24:MI:SS.MS"Z"'),
		               'updatedAt', to_char(w."updatedAt", 'YYYY-MM-DD"T"HH24:MI:SS.MS"Z"')
		           )
		       ) AS entry
		FROM best_lifts l
		JOIN "Exercise" e ON e."id" = l."exerciseId"
		JOIN "WeightClass" w ON w."id" = l."weightClassId"
		WINDOW ranking AS (PARTITION BY l."exerciseId" ORDER BY l."weight" DESC, l."reps" DESC, l."createdAt", l."id")
	)
`

// shortcut: top 100 only; add cursor paging if users need ranks below 100.
const ListLeaderboard = rankedLeaderboard + `
	SELECT entry FROM ranked ORDER BY rank LIMIT 100
`

// One row per exercise. Entries are null when absent (no lifters, or the user has no lift). Extra param: $4 userId.
// Median is the lower middle of an even board: rank (total-1)/2 + 1.
const LeaderboardStandings = rankedLeaderboard + `
	SELECT jsonb_build_object(
		'exerciseId', e."id",
		'exercise', jsonb_build_object('id', e."id", 'name', e."name"),
		'weightClass', (SELECT jsonb_build_object('id', w."id", 'name', w."name", 'gender', w."gender")
		                FROM "WeightClass" w WHERE w."id" = $2),
		'total', count(r."rank"),
		'me', m.entry,
		'above', (array_agg(r.entry) FILTER (WHERE r."rank" = m."rank" - 1))[1],
		'below', (array_agg(r.entry) FILTER (WHERE r."rank" = m."rank" + 1))[1],
		'top', (array_agg(r.entry) FILTER (WHERE r."rank" = 1))[1],
		'median', (array_agg(r.entry) FILTER (WHERE r."rank" = (r."total" - 1) / 2 + 1))[1]
	)
	FROM "Exercise" e
	LEFT JOIN ranked r ON r."exerciseId" = e."id"
	LEFT JOIN ranked m ON m."exerciseId" = e."id" AND m."userId" = $4
	WHERE $1::integer IS NULL OR e."id" = $1
	GROUP BY e."id", e."name", m."rank", m.entry
	ORDER BY e."id"
`

const RandomLeaderboardPairs = `
	SELECT DISTINCT ON (pairs."exerciseId") pairs."exerciseId", pairs."weightClassId"
	FROM (
		SELECT DISTINCT "exerciseId", "weightClassId"
		FROM "LiftRecord"
		WHERE "status" = 'verified'
	) AS pairs
	ORDER BY pairs."exerciseId", random()
`
