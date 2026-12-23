package queries

// Shared by ListLeaderboard and LeaderboardStandings. Params: $1 exerciseId (NULL = all), $2 weightClassId, $3 gender.
// Ranks slim rows only (no JSON); each query then picks the few rows it returns and builds entries for those.
const rankedLeaderboard = `
	WITH best_lifts AS (
		SELECT DISTINCT ON (l."exerciseId", l."userId")
		       l."id", l."userId", l."exerciseId", l."weight", l."reps", l."createdAt"
		FROM "Lifts" l
		WHERE l."status" = 'verified' AND l."deletedAt" IS NULL
		  AND ($1::integer IS NULL OR l."exerciseId" = $1)
		  AND ($2::integer IS NULL OR l."weightClassId" = $2)
		  -- Use the class the lift was filed under, so changing profile gender does not move old lifts.
		  AND ($3::"Gender" IS NULL OR l."weightClassId" IN (SELECT "id" FROM "WeightClasses" WHERE "gender" = $3))
		ORDER BY l."exerciseId", l."userId", l."weight" DESC, l."reps" DESC,
		         l."createdAt", l."id"
	), ranked AS (
		SELECT b."id", b."userId", b."exerciseId",
		       row_number() OVER (PARTITION BY b."exerciseId" ORDER BY b."weight" DESC, b."reps" DESC, b."createdAt", b."id") AS rank,
		       count(*) OVER (PARTITION BY b."exerciseId") AS total
		FROM best_lifts b
	)
`

// Turns the rows of the "picked" CTE (id, userId, exerciseId, rank) into leaderboard entries.
// shortcut: timestamps are stored as UTC; normalize legacy rows before supporting other database time zones.
const leaderboardEntries = `
	, entries AS (
		SELECT p."exerciseId", p."userId", p."rank",
		       jsonb_build_object(
		           'id', l."id", 'userId', l."userId",
		           'exerciseId', l."exerciseId", 'weightClassId', l."weightClassId",
		           'weight', l."weight", 'reps', l."reps", 'bodyWeight', l."bodyWeight",
		           'caption', l."caption", 'videoUrl', l."videoUrl", 'status', l."status",
		           'createdAt', to_char(l."createdAt", 'YYYY-MM-DD"T"HH24:MI:SS.MS"Z"'),
		           'updatedAt', to_char(l."updatedAt", 'YYYY-MM-DD"T"HH24:MI:SS.MS"Z"'),
		           'rank', p."rank",
		           'user', jsonb_build_object(
		               'id', u."id", 'username', u."username",
		               'profileImage', u."profileImage", 'gender', u."gender",
		               'bodyWeight', u."bodyWeight"
		           ),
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
		FROM picked p
		JOIN "Lifts" l ON l."id" = p."id"
		JOIN "Users" u ON u."id" = l."userId"
		JOIN "Exercises" e ON e."id" = l."exerciseId"
		JOIN "WeightClasses" w ON w."id" = l."weightClassId"
	)
`

// One page of 100; extra param $4 = page (1-based). rank comes from row_number() before the page is cut, so page 2 starts at 101.
const ListLeaderboard = rankedLeaderboard + `
	, picked AS (
		SELECT * FROM ranked ORDER BY rank LIMIT 100 OFFSET ($4::bigint - 1) * 100
	)
` + leaderboardEntries + `
	SELECT entry FROM entries ORDER BY rank
`

// One row per exercise. Entries are null when absent (no lifters, or the user has no lift). Extra param: $4 userId.
// Only the rows that are shown get an entry: me, above, below, top and median.
// Median is the lower middle of an even board: rank (total-1)/2 + 1.
const LeaderboardStandings = rankedLeaderboard + `
	, picked AS (
		SELECT r."id", r."userId", r."exerciseId", r."rank", r."total", m."rank" AS my_rank
		FROM ranked r
		LEFT JOIN ranked m ON m."exerciseId" = r."exerciseId" AND m."userId" = $4
		WHERE r."rank" = 1
		   OR r."rank" = (r."total" - 1) / 2 + 1
		   OR r."userId" = $4
		   OR r."rank" IN (m."rank" - 1, m."rank" + 1)
	)
` + leaderboardEntries + `
	SELECT jsonb_build_object(
		'exerciseId', e."id",
		'exercise', jsonb_build_object('id', e."id", 'name', e."name"),
		'weightClass', (SELECT jsonb_build_object('id', w."id", 'name', w."name", 'gender', w."gender")
		                FROM "WeightClasses" w WHERE w."id" = $2),
		'total', coalesce(max(p."total"), 0),
		'me', (array_agg(n.entry) FILTER (WHERE n."userId" = $4))[1],
		'above', (array_agg(n.entry) FILTER (WHERE n."rank" = p.my_rank - 1))[1],
		'below', (array_agg(n.entry) FILTER (WHERE n."rank" = p.my_rank + 1))[1],
		'top', (array_agg(n.entry) FILTER (WHERE n."rank" = 1))[1],
		'median', (array_agg(n.entry) FILTER (WHERE n."rank" = (p."total" - 1) / 2 + 1))[1]
	)
	FROM "Exercises" e
	LEFT JOIN picked p ON p."exerciseId" = e."id"
	LEFT JOIN entries n ON n."exerciseId" = p."exerciseId" AND n."rank" = p."rank"
	WHERE $1::integer IS NULL OR e."id" = $1
	GROUP BY e."id", e."name"
	ORDER BY e."id"
`
