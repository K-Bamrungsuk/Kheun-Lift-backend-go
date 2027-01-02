-- +goose Up
-- Place on the owner's profile card, 1 to 3. NULL: not chosen; the newest ones fill the empty places.
ALTER TABLE "UserAchievements" ADD COLUMN "shownPosition" SMALLINT;

-- +goose Down
ALTER TABLE "UserAchievements" DROP COLUMN "shownPosition";
