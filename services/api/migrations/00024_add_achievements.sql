-- +goose Up
-- exerciseId: 1 Squat, 2 Bench Press, 3 Deadlift.
INSERT INTO "Achievements" ("name", "description", "metric", "exerciseId", "threshold") VALUES
    ('Proof or It Didn''t Happen', 'Get your first lift verified', 'lift_count', NULL, 1),
    ('The Admin Knows My Name', 'Get 10 lifts verified', 'lift_count', NULL, 10),
    -- A total exists only once all three lifts are verified, so any total is enough.
    ('Yes, I Do Legs Too', 'Get a squat, a bench press and a deadlift verified', 'total', NULL, 0),

    ('Knees Filed a Complaint', 'Squat 100 kg', 'weight', 1, 100),
    ('Stairs Are Cancelled', 'Squat 1.5× your body weight', 'bodyweight_ratio', 1, 1.5),
    ('Send Help, I Can''t Sit', 'Squat 2× your body weight', 'bodyweight_ratio', 1, 2),
    ('Knees Signed a Waiver', 'Squat 2.5× your body weight', 'bodyweight_ratio', 1, 2.5),

    ('Shirt Buttons at Risk', 'Bench press 100 kg', 'weight', 2, 100),
    ('Me and Half a Friend', 'Bench press 1.5× your body weight', 'bodyweight_ratio', 2, 1.5),
    ('Two of Me, Please', 'Bench press 2× your body weight', 'bodyweight_ratio', 2, 2),

    ('Just Picking Up Groceries', 'Deadlift 100 kg', 'weight', 3, 100),
    ('Bar Go Up', 'Deadlift 1.5× your body weight', 'bodyweight_ratio', 3, 1.5),
    ('Gravity Left the Chat', 'Deadlift 2× your body weight', 'bodyweight_ratio', 3, 2),
    ('Moved the Planet Slightly', 'Deadlift 3× your body weight', 'bodyweight_ratio', 3, 3),

    ('Forklift Trainee', 'Reach a 300 kg total with your best squat, bench press and deadlift', 'total', NULL, 300),
    ('Forklift Certified', 'Reach a 400 kg total with your best squat, bench press and deadlift', 'total', NULL, 400),
    ('I Am the Forklift', 'Reach a 500 kg total with your best squat, bench press and deadlift', 'total', NULL, 500);

-- +goose Down
DELETE FROM "UserAchievements";
DELETE FROM "Achievements";
