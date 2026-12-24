package queries

const FindUserWeightClass = `
	SELECT "id", "gender", "name", "minWeight", "maxWeight",
	       "createdAt", "updatedAt"
	FROM "WeightClasses"
	WHERE "gender" = $1 AND "minWeight" < $2
	  AND ("maxWeight" >= $2 OR "maxWeight" IS NULL)
	ORDER BY "minWeight" DESC, "id" ASC
	LIMIT 1
`

// Reuses the profile lookup so a lift and the profile always land in the same class.
const FindWeightClassIDByProfile = `SELECT "id" FROM (` + FindUserWeightClass + `) w`

const FindWeightClassGender = `
	SELECT "gender" FROM "WeightClasses" WHERE "id" = $1
`

const ListWeightClasses = `
	SELECT "id", "gender", "name", "minWeight", "maxWeight",
	       "createdAt", "updatedAt"
	FROM "WeightClasses"
	WHERE "gender" = $1
	ORDER BY "minWeight" ASC
`
