-- Development fixtures only, never run against production: every password is password123, the admin's too.
-- Written for the schema as of migration 00023. Accounts, all @seed.example.com:
--   admin: reviews the lifts and can open /admin
--   newcomer: just signed up, no profile and no lifts
--   m83_001, f84plus_042, ...: 110 lifters in each of the 16 weight classes, so every leaderboard has more than 100 rows
-- Lifter 001 of each class has a lift for every row of seed_cases. Everyone else has a random mix, about 4 rows in 10.
-- +goose Up

-- Removes every older mock user, and their lifts through ON DELETE CASCADE. Real accounts have their own salt, so they stay.
-- LIKE, because the first mock users were stored with the hash settings in another order.
DELETE FROM "Users"
WHERE "password" LIKE '%$A8L3/OotcnWEvshotN9fAQ$VRksD+6u1x0HixGyFO0sU6vIl6+uVq4cnCtX8SkyuoA';

INSERT INTO "Users" ("username", "email", "password", "role", "gender", "bodyWeight", "termsAcceptedAt", "updatedAt")
SELECT username, username || '@seed.example.com',
       '$argon2id$v=19$m=65536,t=3,p=4$A8L3/OotcnWEvshotN9fAQ$VRksD+6u1x0HixGyFO0sU6vIl6+uVq4cnCtX8SkyuoA',
       role::"UserRole", gender::"Gender", body_weight, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM (VALUES ('admin', 'admin', 'male', 80.0), ('newcomer', 'user', NULL, NULL)) AS u (username, role, gender, body_weight);

CREATE TEMP TABLE seed_lifters ON COMMIT DROP AS
SELECT n, w."id" AS class_id, w."gender",
       left(w."gender"::text, 1) || replace(replace(w."name", ' kg', ''), '+', 'plus') || '_' || lpad(n::text, 3, '0') AS username,
       -- Strictly inside the class bounds, so the profile lookup (minWeight < bw <= maxWeight) finds the same class.
       round((b.lo + 0.1 + random() * (b.hi - b.lo - 0.2))::numeric, 1)::float8 AS body_weight
FROM "WeightClasses" w
CROSS JOIN LATERAL (
    SELECT CASE WHEN w."minWeight" = 0 THEN w."maxWeight" - 8 ELSE w."minWeight" END AS lo,
           coalesce(w."maxWeight", w."minWeight" + 25) AS hi
) AS b
CROSS JOIN generate_series(1, 110) AS n;

-- termsAcceptedAt stays NULL: these accounts are older than the User Agreement.
INSERT INTO "Users" ("username", "email", "password", "gender", "bodyWeight", "height", "dateOfBirth", "createdAt", "updatedAt")
SELECT username, username || '@seed.example.com',
       '$argon2id$v=19$m=65536,t=3,p=4$A8L3/OotcnWEvshotN9fAQ$VRksD+6u1x0HixGyFO0sU6vIl6+uVq4cnCtX8SkyuoA',
       "gender", body_weight, 150 + floor(random() * 45), date '1975-01-01' + floor(random() * 11000)::int,
       CURRENT_TIMESTAMP - (400 + n) * interval '1 day', CURRENT_TIMESTAMP
FROM seed_lifters;

CREATE TEMP TABLE seed_cases (
    id INTEGER, status "LiftStatus", category "RejectCategory", reason TEXT, deleted BOOLEAN,
    check_status TEXT,     -- NULL: posted before video checks existed
    attempts INTEGER, error_code TEXT,
    flags TEXT[],          -- must agree with ai-verifier's flags.go
    auto_rejected BOOLEAN,
    ai TEXT                -- unsure: could not tell anything about the lift, wrong: called a real lift unrelated
) ON COMMIT DROP;

INSERT INTO seed_cases VALUES
    -- Case 0 is special: every lifter has it for all three exercises.
    (0, 'verified', NULL, NULL, false, NULL, 0, NULL, NULL, false, NULL),
    -- Pending
    (1, 'pending', NULL, NULL, false, 'queued', 0, NULL, NULL, false, NULL),
    (2, 'pending', NULL, NULL, false, 'queued', 2, 'gemini_timeout', NULL, false, NULL),
    (3, 'pending', NULL, NULL, false, 'done', 1, NULL, '{}', false, NULL),
    (4, 'pending', NULL, NULL, false, 'done', 2, NULL, '{}', false, 'unsure'),
    (5, 'pending', NULL, NULL, false, 'done', 1, NULL, '{exercise_mismatch}', false, NULL),
    (6, 'pending', NULL, NULL, false, 'done', 1, NULL, '{reps_mismatch,weight_mismatch}', false, NULL),
    (7, 'pending', NULL, NULL, false, 'done', 1, NULL, '{spotter_touch}', false, NULL),
    (8, 'pending', NULL, NULL, false, 'done', 1, NULL, '{video_unclear}', false, NULL),
    (9, 'pending', NULL, NULL, false, 'done', 1, NULL, '{unrelated_video}', false, NULL),
    (10, 'pending', NULL, NULL, false, 'failed', 1, 'unsupported_video', NULL, false, NULL),
    (11, 'pending', NULL, NULL, false, 'failed', 6, 'gemini_unreachable', NULL, false, NULL),
    (12, 'pending', NULL, NULL, false, NULL, 0, NULL, NULL, false, NULL),
    -- Verified
    (13, 'verified', NULL, NULL, false, 'done', 1, NULL, '{}', false, NULL),
    (14, 'verified', NULL, NULL, false, 'done', 1, NULL, '{weight_mismatch}', false, NULL),
    (15, 'verified', NULL, NULL, false, 'skipped', 1, NULL, NULL, false, NULL),
    -- Rejected: every category, then two by the AI alone
    (16, 'rejected', 'range_of_motion', 'The rep stops short of full range of motion.', false, 'done', 1, NULL, '{}', false, NULL),
    (17, 'rejected', 'lockout', NULL, false, 'done', 1, NULL, '{}', false, NULL),
    (18, 'rejected', 'spotter_help', 'The spotter touches the bar on the last rep.', false, 'done', 1, NULL, '{spotter_touch}', false, NULL),
    (19, 'rejected', 'log_mismatch', 'The video shows a different exercise.', false, 'done', 1, NULL, '{exercise_mismatch}', false, NULL),
    (20, 'rejected', 'video_problem', 'The plates are out of frame.', false, 'done', 1, NULL, '{}', false, NULL),
    (21, 'rejected', 'other', 'Please film the whole set in one take.', false, NULL, 0, NULL, NULL, false, NULL),
    (22, 'rejected', 'video_problem', 'This video doesn''t show a lift. If this is a mistake, log the lift again and an admin will review it.', false, 'done', 1, NULL, '{unrelated_video}', true, NULL),
    (23, 'rejected', 'video_problem', 'This video doesn''t show a lift. If this is a mistake, log the lift again and an admin will review it.', false, 'done', 1, NULL, '{unrelated_video}', true, 'wrong'),
    -- Revoked
    (24, 'revoked', 'log_mismatch', 'The plates add up to less than the logged weight.', false, 'done', 1, NULL, '{}', false, NULL),
    (25, 'revoked', 'other', 'Another user reported this video as theirs.', false, 'done', 1, NULL, '{reps_mismatch}', false, NULL),
    -- Deleted by the owner, once per status
    (26, 'pending', NULL, NULL, true, 'skipped', 1, NULL, NULL, false, NULL),
    (27, 'verified', NULL, NULL, true, 'done', 1, NULL, '{}', false, NULL),
    (28, 'rejected', 'lockout', NULL, true, 'done', 1, NULL, '{}', false, NULL),
    (29, 'revoked', 'video_problem', 'The video was edited.', true, 'done', 1, NULL, '{video_unclear}', false, NULL);

-- Ids follow createdAt, because the admin lists sort by id.
CREATE TEMP TABLE seed_lifts ON COMMIT DROP AS
SELECT nextval('"Lifts_id_seq"') AS lift_id, l.*,
       -- Attempt n runs this many minutes after the post: the retry delays in save_failure.go added up.
       created_at + (ARRAY[0, 1, 6, 36, 156, 1596])[greatest(attempts, 1)] * interval '1 minute' AS checked_at
FROM (
    SELECT c.*, u."id" AS user_id, e."id" AS exercise_id, e."name" AS exercise, x.ai_name, p.class_id, p.body_weight,
           round(p.body_weight * x.ratio * (0.8 + random() * 0.8)
               * CASE p."gender" WHEN 'female' THEN 0.7 ELSE 1 END * CASE c.id WHEN 0 THEN 1 ELSE 0.6 END / 2.5) * 2.5 AS weight,
           -- Different reps for each case, because one user cannot post the same exercise, weight and reps twice.
           CASE c.id WHEN 0 THEN 1 + floor(random() * 3)::int ELSE 4 + c.id / 3 END AS reps,
           'https://www.youtube.com/watch?v='
               || CASE WHEN 'unrelated_video' = ANY (c.flags) AND c.ai IS NULL THEN 'dQw4w9WgXcQ' ELSE x.video END AS video_url,
           CURRENT_TIMESTAMP - CASE
               WHEN c.id = 0 THEN (60 + random() * 300) * interval '1 day'
               WHEN c.check_status = 'queued' THEN (10 + random() * 50) * interval '1 minute'
               ELSE (3 + random() * 27) * interval '1 day'
           END AS created_at
    FROM seed_lifters p
    JOIN "Users" u ON u."username" = p.username
    CROSS JOIN (VALUES
        (0, 'Bench Press', 'bench_press', 1.0, 'T1kg17Zx04Y'),
        (1, 'Squat', 'squat', 1.4, 'uai4iOWUHFU'),
        (2, 'Deadlift', 'deadlift', 1.7, 'YpCuLheTd1g')
    ) AS x (slot, name, ai_name, ratio, video)
    JOIN "Exercises" e ON e."name" = x.name
    JOIN seed_cases c ON c.id = 0 OR (c.id % 3 = x.slot AND (p.n = 1 OR random() < 0.4))
    ORDER BY created_at
) AS l;

INSERT INTO "Lifts"
    ("id", "userId", "exerciseId", "weightClassId", "weight", "reps", "bodyWeight", "caption", "videoUrl", "status",
     "rejectCategory", "rejectReason", "reviewedBy", "reviewedAt", "deletedAt", "createdAt", "updatedAt")
SELECT lift_id, user_id, exercise_id, class_id, weight, reps, body_weight,
       (ARRAY[
           'Easy single 💪', 'ไหวอยู่ แต่เกือบไม่ไหว', NULL, 'New PR! 🎉', 'วันนี้ร่างกายดีมาก',
           'Grind city', 'ขอบคุณโค้ชที่คอยเชียร์', 'Felt heavy today', NULL, 'Comp prep week 6',
           'ลองเปลี่ยนท่าจับใหม่ ดีขึ้นเยอะ', 'Smooth like butter', 'Belt + sleeves, no wraps', 'ง่วงมากแต่ก็ยกได้',
           'Next stop: +5 kg', NULL, 'หลังเจ็บหายแล้ว กลับมาแล้ว', 'Paused rep, no bounce', 'Fasted session',
           'เพลงในยิมดีเลยยกขึ้น'
       ]::text[])[1 + floor(random() * 20)::int],
       video_url, status, category, reason,
       CASE WHEN status <> 'pending' AND NOT auto_rejected THEN (SELECT "id" FROM "Users" WHERE "email" = 'admin@seed.example.com') END,
       r.reviewed_at, r.deleted_at, created_at, greatest(created_at, r.reviewed_at, r.deleted_at)
FROM seed_lifts
CROSS JOIN LATERAL (
    SELECT CASE WHEN auto_rejected THEN checked_at WHEN status <> 'pending' THEN created_at + interval '1 day' END AS reviewed_at,
           CASE WHEN deleted THEN created_at + interval '2 days' END AS deleted_at
) AS r;

-- These lifts never went through the API, so unlock here. Measures the same metrics as internal/domain/entity/achievement.go.
INSERT INTO "UserAchievements" ("userId", "achievementId", "unlockedAt")
WITH best AS (
    SELECT user_id, exercise_id, count(*) AS lifts, max(weight) AS weight, max(weight / body_weight) AS ratio,
           max(created_at) + interval '1 day' AS reviewed_at
    FROM seed_lifts
    WHERE status = 'verified' AND NOT deleted
    GROUP BY user_id, exercise_id
), progress AS (
    SELECT user_id, 'weight' AS metric, exercise_id, weight AS value, reviewed_at FROM best
    UNION ALL
    SELECT user_id, 'bodyweight_ratio', exercise_id, ratio, reviewed_at FROM best
    UNION ALL
    SELECT user_id, 'lift_count', NULL, sum(lifts), max(reviewed_at) FROM best GROUP BY user_id
    UNION ALL
    SELECT user_id, 'total', NULL, sum(weight), max(reviewed_at) FROM best GROUP BY user_id HAVING count(*) = 3
)
SELECT p.user_id, a."id", p.reviewed_at
FROM progress p
JOIN "Achievements" a ON a."metric" = p.metric AND a."exerciseId" IS NOT DISTINCT FROM p.exercise_id AND p.value >= a."threshold";

INSERT INTO "LiftVideoChecks"
    ("liftId", "status", "attempts", "nextAttemptAt", "errorCode", "flags", "observation", "model", "promptVersion",
     "autoRejected", "createdAt", "checkedAt")
SELECT lift_id, check_status, attempts,
       CURRENT_TIMESTAMP + interval '1 year', -- so the worker never sends the queued mock lifts to Gemini
       error_code, flags,
       CASE WHEN check_status = 'done' THEN jsonb_build_object(
           'summary', CASE
               WHEN 'unrelated_video' = ANY (flags) THEN 'This video shows a music performance featuring singing and dancing.'
               WHEN 'video_unclear' = ANY (flags) THEN 'A person walks up to a loaded barbell before the video cuts off.'
               ELSE 'A lifter trains with a barbell in the gym.'
           END,
           'content', CASE WHEN 'unrelated_video' = ANY (flags) THEN 'unrelated' ELSE 'training' END,
           'liftVisible', s.lift_visible,
           'exercise', CASE WHEN NOT s.sure THEN 'unclear' WHEN 'exercise_mismatch' = ANY (flags) THEN 'other' ELSE ai_name END,
           'reps', CASE WHEN s.sure THEN reps + ('reps_mismatch' = ANY (flags))::int END,
           'weightKg', CASE WHEN s.sure THEN weight * CASE WHEN 'weight_mismatch' = ANY (flags) THEN 0.5 ELSE 1 END END,
           'spotterTouch', CASE WHEN NOT s.sure THEN 'unclear' WHEN 'spotter_touch' = ANY (flags) THEN 'yes' ELSE 'no' END
       ) END,
       CASE WHEN check_status = 'done' THEN 'gemini-3.5-flash-lite' END, CASE WHEN check_status = 'done' THEN 'c761bccc' END,
       auto_rejected, created_at, CASE WHEN check_status = 'done' THEN checked_at END
FROM seed_lifts
CROSS JOIN LATERAL (SELECT NOT flags && '{unrelated_video,video_unclear}' AS lift_visible) AS v
CROSS JOIN LATERAL (SELECT v.lift_visible, v.lift_visible AND ai IS NULL AS sure) AS s
WHERE check_status IS NOT NULL;

-- One row per call. A skipped check never called the AI.
INSERT INTO "LiftVideoCheckLogs" ("liftId", "attempt", "outcome", "durationMs", "model", "promptVersion", "createdAt")
SELECT lift_id, attempt,
       CASE WHEN NOT o.answered THEN coalesce(error_code, 'gemini_timeout') WHEN auto_rejected THEN 'auto_rejected' ELSE 'checked' END,
       CASE WHEN o.answered THEN 3000 + floor(random() * 20000)::int ELSE 75000 END,
       CASE WHEN o.answered THEN 'gemini-3.5-flash-lite' END, CASE WHEN o.answered THEN 'c761bccc' END, o.called_at
FROM seed_lifts
CROSS JOIN LATERAL generate_series(1, attempts) AS attempt
CROSS JOIN LATERAL (
    SELECT check_status = 'done' AND attempt = attempts AS answered,
           created_at + (ARRAY[0, 1, 6, 36, 156, 1596])[attempt] * interval '1 minute' AS called_at
) AS o
WHERE check_status <> 'skipped'
ORDER BY o.called_at;

-- +goose Down
DELETE FROM "Users"
WHERE "password" = '$argon2id$v=19$m=65536,t=3,p=4$A8L3/OotcnWEvshotN9fAQ$VRksD+6u1x0HixGyFO0sU6vIl6+uVq4cnCtX8SkyuoA';
