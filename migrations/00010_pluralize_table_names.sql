-- +goose Up
-- Plural table names and "Lifts" for one lift, so the DB, Go and frontend use the same names.
-- Renaming a table keeps its old sequence, constraint and index names, so those are renamed too.
ALTER TABLE "User" RENAME TO "Users";
ALTER SEQUENCE "User_id_seq" RENAME TO "Users_id_seq";
ALTER TABLE "Users" RENAME CONSTRAINT "User_pkey" TO "Users_pkey";
ALTER INDEX "User_username_key" RENAME TO "Users_username_key";
ALTER INDEX "User_email_key" RENAME TO "Users_email_key";

ALTER TABLE "Exercise" RENAME TO "Exercises";
ALTER SEQUENCE "Exercise_id_seq" RENAME TO "Exercises_id_seq";
ALTER TABLE "Exercises" RENAME CONSTRAINT "Exercise_pkey" TO "Exercises_pkey";
ALTER INDEX "Exercise_name_key" RENAME TO "Exercises_name_key";

ALTER TABLE "WeightClass" RENAME TO "WeightClasses";
ALTER SEQUENCE "WeightClass_id_seq" RENAME TO "WeightClasses_id_seq";
ALTER TABLE "WeightClasses" RENAME CONSTRAINT "WeightClass_pkey" TO "WeightClasses_pkey";
ALTER INDEX "WeightClass_gender_name_key" RENAME TO "WeightClasses_gender_name_key";
ALTER INDEX "WeightClass_gender_idx" RENAME TO "WeightClasses_gender_idx";

ALTER TABLE "LiftRecord" RENAME TO "Lifts";
ALTER TYPE "LiftRecordStatus" RENAME TO "LiftStatus";
ALTER SEQUENCE "LiftRecord_id_seq" RENAME TO "Lifts_id_seq";
ALTER TABLE "Lifts" RENAME CONSTRAINT "LiftRecord_pkey" TO "Lifts_pkey";
ALTER TABLE "Lifts" RENAME CONSTRAINT "LiftRecord_userId_fkey" TO "Lifts_userId_fkey";
ALTER TABLE "Lifts" RENAME CONSTRAINT "LiftRecord_exerciseId_fkey" TO "Lifts_exerciseId_fkey";
ALTER TABLE "Lifts" RENAME CONSTRAINT "LiftRecord_weightClassId_fkey" TO "Lifts_weightClassId_fkey";
ALTER INDEX "LiftRecord_userId_idx" RENAME TO "Lifts_userId_idx";
ALTER INDEX "LiftRecord_exerciseId_weightClassId_idx" RENAME TO "Lifts_exerciseId_weightClassId_idx";
ALTER INDEX "LiftRecord_status_idx" RENAME TO "Lifts_status_idx";

ALTER TABLE "Session" RENAME TO "Sessions";
ALTER TABLE "Sessions" RENAME CONSTRAINT "Session_pkey" TO "Sessions_pkey";
ALTER TABLE "Sessions" RENAME CONSTRAINT "Session_tokenHash_length" TO "Sessions_tokenHash_length";
ALTER TABLE "Sessions" RENAME CONSTRAINT "Session_userId_fkey" TO "Sessions_userId_fkey";
ALTER INDEX "Session_userId_idx" RENAME TO "Sessions_userId_idx";
ALTER INDEX "Session_expiresAt_idx" RENAME TO "Sessions_expiresAt_idx";

-- +goose Down
ALTER INDEX "Sessions_expiresAt_idx" RENAME TO "Session_expiresAt_idx";
ALTER INDEX "Sessions_userId_idx" RENAME TO "Session_userId_idx";
ALTER TABLE "Sessions" RENAME CONSTRAINT "Sessions_userId_fkey" TO "Session_userId_fkey";
ALTER TABLE "Sessions" RENAME CONSTRAINT "Sessions_tokenHash_length" TO "Session_tokenHash_length";
ALTER TABLE "Sessions" RENAME CONSTRAINT "Sessions_pkey" TO "Session_pkey";
ALTER TABLE "Sessions" RENAME TO "Session";

ALTER INDEX "Lifts_status_idx" RENAME TO "LiftRecord_status_idx";
ALTER INDEX "Lifts_exerciseId_weightClassId_idx" RENAME TO "LiftRecord_exerciseId_weightClassId_idx";
ALTER INDEX "Lifts_userId_idx" RENAME TO "LiftRecord_userId_idx";
ALTER TABLE "Lifts" RENAME CONSTRAINT "Lifts_weightClassId_fkey" TO "LiftRecord_weightClassId_fkey";
ALTER TABLE "Lifts" RENAME CONSTRAINT "Lifts_exerciseId_fkey" TO "LiftRecord_exerciseId_fkey";
ALTER TABLE "Lifts" RENAME CONSTRAINT "Lifts_userId_fkey" TO "LiftRecord_userId_fkey";
ALTER TABLE "Lifts" RENAME CONSTRAINT "Lifts_pkey" TO "LiftRecord_pkey";
ALTER SEQUENCE "Lifts_id_seq" RENAME TO "LiftRecord_id_seq";
ALTER TYPE "LiftStatus" RENAME TO "LiftRecordStatus";
ALTER TABLE "Lifts" RENAME TO "LiftRecord";

ALTER INDEX "WeightClasses_gender_idx" RENAME TO "WeightClass_gender_idx";
ALTER INDEX "WeightClasses_gender_name_key" RENAME TO "WeightClass_gender_name_key";
ALTER TABLE "WeightClasses" RENAME CONSTRAINT "WeightClasses_pkey" TO "WeightClass_pkey";
ALTER SEQUENCE "WeightClasses_id_seq" RENAME TO "WeightClass_id_seq";
ALTER TABLE "WeightClasses" RENAME TO "WeightClass";

ALTER INDEX "Exercises_name_key" RENAME TO "Exercise_name_key";
ALTER TABLE "Exercises" RENAME CONSTRAINT "Exercises_pkey" TO "Exercise_pkey";
ALTER SEQUENCE "Exercises_id_seq" RENAME TO "Exercise_id_seq";
ALTER TABLE "Exercises" RENAME TO "Exercise";

ALTER INDEX "Users_email_key" RENAME TO "User_email_key";
ALTER INDEX "Users_username_key" RENAME TO "User_username_key";
ALTER TABLE "Users" RENAME CONSTRAINT "Users_pkey" TO "User_pkey";
ALTER SEQUENCE "Users_id_seq" RENAME TO "User_id_seq";
ALTER TABLE "Users" RENAME TO "User";
