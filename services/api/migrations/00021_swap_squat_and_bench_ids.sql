-- +goose Up
-- Ids follow competition order. Lifts follow through ON UPDATE CASCADE.
UPDATE "Exercises" SET "id" = 0 WHERE "name" = 'Bench Press';
UPDATE "Exercises" SET "id" = 1 WHERE "name" = 'Squat';
UPDATE "Exercises" SET "id" = 2 WHERE "name" = 'Bench Press';

-- +goose Down
UPDATE "Exercises" SET "id" = 0 WHERE "name" = 'Squat';
UPDATE "Exercises" SET "id" = 1 WHERE "name" = 'Bench Press';
UPDATE "Exercises" SET "id" = 2 WHERE "name" = 'Squat';
