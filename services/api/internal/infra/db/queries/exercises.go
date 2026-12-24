package queries

const ListExercises = `
	SELECT "id", "name", "description"
	FROM "Exercises"
	ORDER BY "id" ASC
`

const GetExerciseByID = `
	SELECT "id", "name", "description"
	FROM "Exercises"
	WHERE "id" = $1
`

const ExerciseExists = `SELECT EXISTS (SELECT 1 FROM "Exercises" WHERE "id" = $1)`
