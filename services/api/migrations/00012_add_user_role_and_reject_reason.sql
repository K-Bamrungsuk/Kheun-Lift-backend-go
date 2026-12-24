-- +goose Up
CREATE TYPE "UserRole" AS ENUM ('user', 'admin');
ALTER TABLE "Users" ADD COLUMN "role" "UserRole" NOT NULL DEFAULT 'user';
ALTER TABLE "Lifts" ADD COLUMN "rejectReason" TEXT;

-- +goose Down
ALTER TABLE "Lifts" DROP COLUMN "rejectReason";
ALTER TABLE "Users" DROP COLUMN "role";
DROP TYPE "UserRole";
