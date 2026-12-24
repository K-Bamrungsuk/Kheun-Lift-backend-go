-- +goose Up
CREATE TYPE "RejectCategory" AS ENUM
    ('range_of_motion', 'lockout', 'spotter_help', 'log_mismatch', 'video_problem', 'other');
ALTER TABLE "Lifts" ADD COLUMN "rejectCategory" "RejectCategory";

-- +goose Down
ALTER TABLE "Lifts" DROP COLUMN "rejectCategory";
DROP TYPE "RejectCategory";
