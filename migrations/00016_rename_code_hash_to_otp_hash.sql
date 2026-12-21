-- +goose Up
ALTER TABLE "PasswordResets" RENAME COLUMN "codeHash" TO "otpHash";
ALTER TABLE "PasswordResets" RENAME CONSTRAINT "PasswordResets_codeHash_length" TO "PasswordResets_otpHash_length";
ALTER TABLE "Registrations" RENAME COLUMN "codeHash" TO "otpHash";
ALTER TABLE "Registrations" RENAME CONSTRAINT "Registrations_codeHash_length" TO "Registrations_otpHash_length";

-- +goose Down
ALTER TABLE "Registrations" RENAME CONSTRAINT "Registrations_otpHash_length" TO "Registrations_codeHash_length";
ALTER TABLE "Registrations" RENAME COLUMN "otpHash" TO "codeHash";
ALTER TABLE "PasswordResets" RENAME CONSTRAINT "PasswordResets_otpHash_length" TO "PasswordResets_codeHash_length";
ALTER TABLE "PasswordResets" RENAME COLUMN "otpHash" TO "codeHash";
