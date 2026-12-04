-- +goose Up
-- Register and login now lowercase emails; fails on purpose if two accounts differ only by case.
UPDATE "User" SET "email" = lower("email") WHERE "email" <> lower("email");

-- +goose Down
-- The original casing is gone; nothing to undo.
SELECT 1;
