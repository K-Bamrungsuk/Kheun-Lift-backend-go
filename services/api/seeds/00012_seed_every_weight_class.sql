-- Development fixtures only, never run against production.
-- 110 lifters in every weight class (8 male + 8 female), so every leaderboard has more than 100 rows.
-- Accounts: m83_001, f84plus_042, ... | <username>@seed.example.com | password123
-- Each lifter gets one verified Bench Press, Squat and Deadlift. Body weight, lift weight, reps, caption and date are random.
-- +goose Up
WITH plan AS MATERIALIZED (
    SELECT w."id" AS class_id, w."gender",
           left(w."gender"::text, 1) || replace(replace(w."name", ' kg', ''), '+', 'plus') || '_' || lpad(n::text, 3, '0') AS username,
           -- Strictly inside the class bounds, so the profile lookup (minWeight < bw <= maxWeight) finds the same class.
           round((b.lo + 0.1 + random() * (b.hi - b.lo - 0.2))::numeric, 1)::float8 AS body_weight
    FROM "WeightClasses" w
    CROSS JOIN LATERAL (
        SELECT CASE WHEN w."minWeight" = 0 THEN w."maxWeight" - 8 ELSE w."minWeight" END AS lo,
               coalesce(w."maxWeight", w."minWeight" + 25) AS hi
    ) AS b
    CROSS JOIN generate_series(1, 110) AS n
), lifters AS (
    INSERT INTO "Users" ("username", "email", "password", "gender", "bodyWeight", "updatedAt")
    SELECT username, username || '@seed.example.com',
           '$argon2id$v=19$m=65536,t=3,p=4$A8L3/OotcnWEvshotN9fAQ$VRksD+6u1x0HixGyFO0sU6vIl6+uVq4cnCtX8SkyuoA',
           gender, body_weight, CURRENT_TIMESTAMP
    FROM plan
    RETURNING "id", "username"
)
INSERT INTO "Lifts"
    ("userId", "exerciseId", "weightClassId", "weight", "reps", "caption", "videoUrl", "status", "createdAt", "updatedAt", "bodyWeight")
SELECT
    l."id", e."id", p.class_id,
    round(p.body_weight * r.ratio * (0.8 + random() * 0.8) * CASE p.gender WHEN 'female' THEN 0.7 ELSE 1 END / 2.5) * 2.5,
    1 + floor(random() * 3)::int,
    (ARRAY[
        'Easy single 💪', 'ไหวอยู่ แต่เกือบไม่ไหว', NULL, 'New PR! 🎉', 'วันนี้ร่างกายดีมาก',
        'Grind city', 'ขอบคุณโค้ชที่คอยเชียร์', 'Felt heavy today', NULL, 'Comp prep week 6',
        'ลองเปลี่ยนท่าจับใหม่ ดีขึ้นเยอะ', 'Smooth like butter', 'Belt + sleeves, no wraps', 'ง่วงมากแต่ก็ยกได้',
        'Next stop: +5 kg', NULL, 'หลังเจ็บหายแล้ว กลับมาแล้ว', 'Paused rep, no bounce', 'Fasted session',
        'เพลงในยิมดีเลยยกขึ้น'
    ]::text[])[1 + floor(random() * 20)::int],
    'https://www.youtube.com/watch?v=dQw4w9WgXcQ',
    'verified'::"LiftStatus", CURRENT_TIMESTAMP - random() * interval '365 days', CURRENT_TIMESTAMP, p.body_weight
FROM plan p
JOIN lifters l USING (username)
CROSS JOIN (VALUES ('Bench Press', 1.0), ('Squat', 1.4), ('Deadlift', 1.7)) AS r (name, ratio)
JOIN "Exercises" e ON e."name" = r.name;

-- +goose Down
-- Match the seeded hash as well as email; deleting these users also deletes their lifts through the ON DELETE CASCADE foreign key.
DELETE FROM "Users"
WHERE "email" LIKE '%@seed.example.com'
    AND "password" = '$argon2id$v=19$m=65536,t=3,p=4$A8L3/OotcnWEvshotN9fAQ$VRksD+6u1x0HixGyFO0sU6vIl6+uVq4cnCtX8SkyuoA';
