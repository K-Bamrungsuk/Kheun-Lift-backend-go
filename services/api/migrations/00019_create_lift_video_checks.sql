-- +goose Up
-- One row per lift: the queue entry of its video check and the latest result.
CREATE TABLE "LiftVideoChecks" (
    "liftId" INTEGER PRIMARY KEY,
    "status" TEXT NOT NULL DEFAULT 'queued',
    "attempts" SMALLINT NOT NULL DEFAULT 0,
    -- Also the lease: a claimed row is hidden until this time.
    "nextAttemptAt" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "errorCode" TEXT,
    "flags" TEXT[],
    "observation" JSONB,
    "model" TEXT,
    "promptVersion" TEXT,
    "autoRejected" BOOLEAN NOT NULL DEFAULT false,
    "createdAt" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "checkedAt" TIMESTAMPTZ,

    CONSTRAINT "LiftVideoChecks_status_check"
        CHECK ("status" IN ('queued', 'done', 'failed', 'skipped')),

    CONSTRAINT "LiftVideoChecks_liftId_fkey"
        FOREIGN KEY ("liftId") REFERENCES "Lifts"("id")
        ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX "LiftVideoChecks_nextAttemptAt_idx"
    ON "LiftVideoChecks"("nextAttemptAt") WHERE "status" = 'queued';

-- One row per call to ai-verifier. "outcome" is checked, auto_rejected or an error code.
CREATE TABLE "LiftVideoCheckLogs" (
    "id" INTEGER GENERATED ALWAYS AS IDENTITY,
    "liftId" INTEGER NOT NULL,
    "attempt" SMALLINT NOT NULL,
    "outcome" TEXT NOT NULL,
    "durationMs" INTEGER NOT NULL,
    "model" TEXT,
    "promptVersion" TEXT,
    "createdAt" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "LiftVideoCheckLogs_pkey" PRIMARY KEY ("id"),

    CONSTRAINT "LiftVideoCheckLogs_liftId_fkey"
        FOREIGN KEY ("liftId") REFERENCES "Lifts"("id")
        ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX "LiftVideoCheckLogs_liftId_idx" ON "LiftVideoCheckLogs"("liftId");

-- +goose Down
DROP TABLE "LiftVideoCheckLogs";
DROP TABLE "LiftVideoChecks";
