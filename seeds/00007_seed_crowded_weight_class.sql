-- Development fixtures only, never run against production.
-- 120 extra male lifters in the 83 kg class, so one leaderboard has more than 100 rows
-- (tests the top-100 cut and 50-per-page paging). Dev DB already has 3 more there (Ethan, Finn, George), so 123.
-- Accounts: Lifter001..Lifter120 | lifter001@example.com..lifter120@example.com | password123 | male | 75-82 kg | 83 kg
-- Each lifter gets one verified Bench Press, Squat and Deadlift. Only 40 distinct weights per exercise,
-- so every weight is shared by 3 lifters and createdAt decides their order.
-- +goose Up
INSERT INTO "Users" ("username", "email", "password", "gender", "bodyWeight", "updatedAt")
SELECT
    'Lifter' || lpad(n::text, 3, '0'),
    'lifter' || lpad(n::text, 3, '0') || '@example.com',
    '$argon2id$v=19$m=65536,t=3,p=4$A8L3/OotcnWEvshotN9fAQ$VRksD+6u1x0HixGyFO0sU6vIl6+uVq4cnCtX8SkyuoA',
    'male'::"Gender", 75 + n % 8, CURRENT_TIMESTAMP
FROM generate_series(1, 120) AS n;

INSERT INTO "Lifts"
    ("userId", "exerciseId", "weightClassId", "weight", "reps", "caption", "videoUrl", "status", "createdAt", "updatedAt", "bodyWeight")
SELECT
    (SELECT "id" FROM "Users" WHERE "email" = f.email),
    (SELECT "id" FROM "Exercises" WHERE "name" = f.exercise),
    (SELECT "id" FROM "WeightClasses" WHERE "gender" = 'male'::"Gender" AND "name" = '83 kg'),
    f.base + 2.5 * ((f.n * 7) % 40), 1,
    'mock:00007:' || f.email || ':' || f.exercise,
    'https://www.youtube.com/watch?v=dQw4w9WgXcQ',
    'verified'::"LiftStatus", CURRENT_TIMESTAMP - f.n * interval '1 minute', CURRENT_TIMESTAMP, 75 + f.n % 8
FROM (
    SELECT n, 'lifter' || lpad(n::text, 3, '0') || '@example.com' AS email, e.exercise, e.base
    FROM generate_series(1, 120) AS n
    CROSS JOIN (VALUES ('Bench Press', 60), ('Squat', 80), ('Deadlift', 100)) AS e (exercise, base)
) AS f;

-- +goose Down
-- Match the seeded hash as well as email; deleting these users also deletes their lifts through the ON DELETE CASCADE foreign key.
DELETE FROM "Users"
WHERE "email" LIKE 'lifter___@example.com'
    AND "password" = '$argon2id$v=19$m=65536,t=3,p=4$A8L3/OotcnWEvshotN9fAQ$VRksD+6u1x0HixGyFO0sU6vIl6+uVq4cnCtX8SkyuoA';
