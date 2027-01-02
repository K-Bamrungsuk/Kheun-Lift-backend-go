# Kheun Lift — Go backend

Powerlifting leaderboard app. Users log Squat / Bench / Deadlift lifts with a
video link. Lifts are ranked by exercise and weight class, and only `verified`
lifts appear on the leaderboard.

This repo is the **new backend**, deployed on Railway. It holds two services in one Go module
(`go.mod` at the repo root), each with its own `.env` and Railway service:

| Folder | Role |
|---|---|
| `services/api` | Main API (Go, Gin, pgx, goose). The only one that uses the database |
| `services/ai-verifier` | Asks Gemini what a lift video shows (Go, Gin) |

Run `go` and `make` at the repo root (`make run` starts both services), and `mockery` in
`services/api`. Paths below such as `internal/`, `seeds/` and `.env` are inside `services/api`
unless they say otherwise.

Sibling folders under `../` (each its own git repo):

| Folder | Role |
|---|---|
| `../kheun-lift-frontend-next` | New frontend, deployed on Vercel (Next.js 16) |
| `../kheun-lift-backend` | Old bootcamp backend (Express, Prisma), **reference only** |
| `../Kheun-Lift-frontend` | Old bootcamp frontend (React, Vite), **reference only** |

- `PLAN.md` here is the main plan (decisions, architecture, backend tasks by
  Phase 1–7, migrations, env). `../kheun-lift-frontend-next/PLAN.md` holds
  frontend tasks with the same Phase numbers. Tick tasks as they are done.
- Do not edit the two old repos unless the user asks. Use them to see how
  features worked before.

## Rules

### 1. Require approval before making changes
Before modifying code or adding anything to the project, show the user
the proposed changes, affected files, and reasons.
Wait for explicit approval before creating, editing, deleting, or
renaming files. If the scope changes, request approval again.

Read-only inspection is allowed before approval.

### 2. Require approval for database changes
Never modify database schemas or data without explicit approval.
This includes running migrations, seed scripts, and any commands
that write to the database.

Explain the intended operation and its impact before requesting approval.
Approval for code changes does not imply approval for database changes.

### 3. Tests only for risky logic, with approval
Create test files only when the user approves them as part of the change.
Keep tests small and focused on risky logic: auth, passwords, OTP,
weight class lookup, leaderboard ranking. No tests for simple code.

### 4. Review with Ponytail before making changes
Always use the Ponytail plugin's applicable skills to review relevant
code before proposing changes.

Identify unnecessary code, duplication, and over-engineering.
Propose the smallest change that preserves existing logic and behavior.
Include any proposed cleanup in the approval request; do not remove
code without approval.

If Ponytail is unavailable, inform the user before proceeding.

### 5. Do not run builds automatically
Do not run build commands unless the user explicitly requests a build.
This includes builds for validation, reviews, or completing a task.

### 6. Git is the user's job
Never commit, stage, push or move files with git unless the user asks in
that message. When work is ready, suggest a short commit message and list
its files. If the work should be split, give one message and file list
per commit, in order. The user commits.

### 7. Ask before adding a dependency
Adding a Go module or npm package is allowed. First name the package,
what it pulls in, and why the standard library or an installed package
is not enough, then wait for approval.

## How the apps fit together

- This API runs on port `3001`; Next runs on `3002` (port 3000 is taken on
  this machine).
- Auth uses an httpOnly cookie, `kheun_session` (SameSite=Lax). There is no JWT.
- Next calls this API directly, cross-origin, at `NEXT_PUBLIC_API_URL`.
  Prod: Next on `app.<domain>`, Go on `api.<domain>` (same site).
- Exactly one origin is allowed, `APP_ORIGIN` (e.g. `http://localhost:3002`):
  CORS middleware (`internal/api/http/middleware/cors.go`, with credentials) plus
  `AddTrustedOrigin` for writes. Any other origin still gets 403 on
  POST/PATCH/DELETE. Locally set `COOKIE_SECURE=false`.
- Cross-subdomain cookies on prod need `COOKIE_DOMAIN=.<domain>`. The code
  supports it, but it is not yet tested on a real domain.
- Endpoints match the old Express API: `/auth`, `/users`, `/exercises`,
  `/lifts`, `/leaderboards`, `/weight-classes`, plus new `/admin`. One difference: the
  `/leaderboards/exercises/...` list returns `{message, data}`, not a bare array.
  Other differences: there is no `GET /exercises/:id`, `/leaderboards/*` require a session, and the
  `/leaderboards/exercises/...` lists return 100 per page via `?page=N` (1-based, default 1); `/exercises`
  stays public so Next can cache it without a cookie.
  The `/leaderboards/exercises/...` response also carries `myStanding` (total,
  me, above, below, top, median for the logged-in user, across all
  pages). `GET /leaderboards/me` returns that object per exercise for the user's
  current class (`data: []` when the profile has no class). Both carry `topPercent`,
  `rank * 100 / total` rounded up ("Top X%"): null without a rank, under 10 lifters, at rank 1
  or when it is over 50. `/exercises` and `/leaderboards/me` are ordered by id, which is Squat, Bench Press,
  Deadlift; the frontend opens the first one.
- A lifter is only on the boards of their current weight class. Changing class (body weight or gender) sets `"retiredAt"` on
  their pending and verified lifts for good: going back does not restore them. `PATCH /users/me` then needs
  `confirmClassChange: true` (409 otherwise, and nothing is saved); getting a first class does not.
  Retired lifts keep their `status`, so they still show and count as personal records. Every lift carries `retiredAt`
  except leaderboard entries. `POST /lifts` skips retired lifts in the duplicate check, but answers 409 when one of
  them, deleted or not, has the same exercise and video.
- `GET /users/:id/achievements` returns `{achievements: [{id, name, description, unlockedAt}], total}`: only the unlocked
  ones, the chosen ones first, then newest first, while `total` counts them all. The names of the locked ones are never sent;
  the frontend shows `???`. An unknown id has none. The rules are rows in `"Achievements"`: it unlocks when `metric`
  (`lift_count`, `weight`, `bodyweight_ratio` or `total`) reaches `threshold`, so a new one is a migration with one INSERT.
  Only a new metric needs code, in `internal/domain/entity/achievement.go`. Rows go into `"UserAchievements"` when an admin
  verifies a lift, from the owner's verified lifts that are not deleted, retired ones included. They are kept for good:
  deleting or revoking a lift takes none back.
- `PATCH /users/me/achievements` takes `{shownIds}`, at most 3 (400 otherwise), and replaces the ones the user chose for the
  profile card, in that order (`"UserAchievements"."shownPosition"`). Ids the user has not unlocked are ignored; `[]` clears the choice.
- `POST /auth/register/verify` needs `termsAccepted: true` (400 otherwise) and stores the time in
  `Users.termsAcceptedAt`. It is NULL for older accounts and no endpoint returns it. The agreement text lives in the frontend.
- Profile photos sit in a public R2 bucket. Their key is an HMAC of the user id with `PROFILE_IMAGE_KEY_SECRET` (required
  once `R2_BUCKET` is set), so links cannot be guessed, but anyone who has a link can open it.
  `DELETE /users/me` deletes the photo before the account: if R2 fails it answers 500 and the account stays.
- Mock users and lifts live in `seeds/` and run only via `make seed` (local
  dev). `make migrate` never loads them. Password `password123`: `admin@seed.example.com` is an admin,
  `m83_001@seed.example.com` has a lift in every status.
- Admins (`Users.role = 'admin'`, set by SQL in the Neon console) use `/admin/*`:
  - `GET /admin/lifts?status=&exerciseId=&gender=&weightClassId=&ai=&retired=&search=&sort=&page=`: default `pending`.
    `sort` is `newest`, `oldest` or `reviewed` (last review first); without it `pending` is oldest first and the rest
    newest first. `weightClassId` is the class when the lift was posted. `ai` is `flagged`, `unflagged`, `failed` (the check
    failed), `none` (no result: waiting, skipped or never queued) or one flag name. `retired` is `true` or `false`.
    `ai=failed` includes videos the AI could not open, which `/admin/video-check-stats` counts apart as `cantOpen`.
    `gender` is `male` or `female`. `search` matches the lift's owner with the same rules as `/admin/users`.
    `status=deleted` lists the deleted lifts, whatever their status; every other value, `all` included, leaves them out.
    `data` is `{lifts, total, pageSize, counts, weightClassCounts}`: `total` follows the filters, `counts` (`pending`,
    `verified`, `rejected`, `revoked`) ignores them and covers every lift that is not deleted. `weightClassCounts` is
    `[{weightClass: {id, name, gender}, count}]` by the class each lift was posted in: it follows every filter, sums
    to `total`, leaves empty classes out and is ordered by gender, then weight.
  - `PATCH /admin/lifts/:id/status` `{currentStatus, status, category, reason}`: only
    pending → verified, pending → rejected and verified → revoked (else 400). 409 when
    `currentStatus` no longer matches the DB. Reject and revoke need a `category`; `reason`
    is optional except for `other`.
  - `GET /admin/users?gender=&weightClassId=&liftStatus=&role=&search=&sort=&page=`: search matches any part of username or
    email, or an exact id. `sort` is `newest` (default), `oldest`, `pending` (most pending lifts first) or `name`.
    `weightClassId` is the current class, or `none` for users without one. `liftStatus` keeps users with at least one lift
    in that status that is not deleted. `gender` is `male` or `female`, `role` is `admin` or `user`.
    `data` is `{users, total, pageSize, weightClassCounts}`, the last as in `/admin/lifts` but counting users by current
    class, with `weightClass: null` (last) for those without one.
    Each user carries `weightClass` (current class, or null) and `liftCounts` (`pending`, `verified`,
    `rejected`, `revoked` without deleted lifts, plus `deleted`).
  - `GET /admin/users/:id`: the same user object as the list; 404 when missing.
  - `GET /admin/users/:id/lifts?status=&page=`: default `all`, every status with deleted lifts.
    `pending`, `verified`, `rejected` and `revoked` leave deleted lifts out; `deleted` lists only those.
    `data` is `{lifts, total, pageSize, counts}`: `total` follows `status`, `counts` (the four statuses
    plus `deleted`) covers all of that user's lifts.
  - `GET /admin/video-check-logs?outcome=&sort=&page=`: every call to ai-verifier. `outcome` is `all`
    (default), `checked`, `auto_rejected` or `failed` (any error code). `sort` is `newest` (default) or `oldest`.
    Each log carries its `lift` like the lists above, deleted ones included. `data` is
    `{logs, total, pageSize, counts}`: `total` follows `outcome`, `counts` (`checked`, `autoRejected`, `failed`)
    ignores it.
  - `GET /admin/video-check-stats`: how the AI check performs, per lift and not per call, deleted lifts included. Each lift
    is in one result: `flagged`, `unflagged`, `autoRejected`, `cantOpen` (error `unsupported_video`: private, unlisted or
    deleted), `failed` (any other error, unlike the logs) or `waiting` (`skipped` is not counted).
    `flagged`, `unflagged` and each row of `flags` carry `lifts`, `verified`, `rejected` (revoked too) and `pending`; a lift
    deleted before a decision is only in `lifts`. `flags` covers the `flagged` lifts only, one count per flag, and adds
    `confirmed`: the part of `rejected` whose category matches the flag (`*_mismatch` → `log_mismatch`, `spotter_touch` →
    `spotter_help`, `unrelated_video` and `video_unclear` → `video_problem`). `missed` is the `unflagged` lifts rejected
    in one of those three categories. `overturned` is the auto-rejected lifts whose owner has another lift with
    the same video, earlier or later, where an admin saw a real lift: verified, or rejected for `range_of_motion`,
    `lockout` or `spotter_help`.
    `unclear` is how often the AI could not tell `exercise`, `reps`, `weight` or `spotterTouch`; `outOf` is the lifts where
    it saw a full rep. That raises no flag about it, so read `unflagged` together with it.
  - All four lists take `page` (from 1, default 1), 50 per page, and send `total` and `pageSize`
    in `data`; a page past the end is an empty list. A filter or sort value that is not listed here answers 400.
  - `reviewer`, `reviewedAt`, `deletedAt`, `videoCheck` (the AI result, null when the lift was never queued) and the
    lift owner's `user.email` are sent only under `/admin/*`.
- Rejected and revoked are final: the owner posts a new lift.
- New lifts need a YouTube link (400 otherwise); lifts posted before that keep their links.
- Video checks: `POST /lifts` queues a `"LiftVideoChecks"` row in the lift's transaction and one worker goroutine in
  the API (`internal/worker`: when to run, `usecase/liftvideocheck`: what to do) calls ai-verifier, stores the
  result for admins and logs each call in `"LiftVideoCheckLogs"`. It sleeps until the next retry is due or a lift
  is posted, never polls (Neon must sleep), and gives up after 6 attempts. An empty `AI_VERIFIER_URL` turns it off: nothing is queued.
  `AI_AUTO_REJECT` (on unless `false`) lets it reject a pending lift flagged `unrelated_video`, once per user and video.
- `services/ai-verifier` is deployed on Railway without a public domain. It asks Gemini what a
  YouTube video shows and answers `POST /check` with flags. It has no database and never changes
  a lift.
  - It has the same layers as the API, without `repository` and `db`. `usecase/videocheck` holds the order of
    the questions and the flag rules; `infra/gemini` holds the prompts and talks to Google.
  - `make eval-ai-verifier SPLIT=tune|test` scores the model against the labelled videos in `eval/clips.csv`.
  - The model is never told what the user claimed; `flags.go` compares the two.
  - `unrelated_video` needs two Gemini answers that agree. It is the only flag the API may use to
    reject a lift by itself. AI never verifies a lift.

## Code layout

Layer-first Clean Architecture. Imports go api, worker → usecase → domain ← infra;
only `internal/server` knows every layer. PLAN.md "กติกาโค้ด Go" has the full
rules and the order for adding a feature.

| Path | Holds |
|---|---|
| `internal/domain/{entity,errs,repository,gateway}` | Entities (no json tags), sentinel errors, interfaces. Standard library only |
| `internal/usecase/<domain>` | Business logic and transactions. No gin, pgx or infra |
| `internal/infra/db` | Pool, `Transactor`, `db.Executor`, `db.QueryOne`, unique-violation helper, SQL in `queries/`, repositories in `repository/<domain>` |
| `internal/infra/r2` | Profile image store (Cloudflare R2) |
| `internal/infra/aiverifier` | HTTP client for `services/ai-verifier` |
| `internal/api/http/{handler,middleware,route}` | Gin handlers with `dto.go`, middleware, routes |
| `internal/worker` | Background loops in the API process; they call a usecase, like a handler does |
| `internal/server` | Starts the app; `dependency.go` wires repository → usecase → handler |

- Repositories map `pgx.ErrNoRows` and 23505 to `domain/errs`; handlers never import pgx.
- Leaderboard entities keep json tags because the SQL builds the JSON.
- After changing an interface in `internal/domain/repository`, run `mockery`
  (config in `.mockery.yaml`, output in `internal/domain/repository/mocks`).
- Lifts are soft-deleted. Every query that reads or updates `"Lifts"` needs
  `"deletedAt" IS NULL`, except the admin history (`ListLiftsByUserForAdmin`,
  `CountLiftsByUserForAdmin`, `ListLiftVideoCheckLogsForAdmin`), the `deleted` count in `liftCountColumnsForAdmin`,
  the `deleted` status in `liftFilterForAdmin`, the video check's
  `ClaimLiftVideoCheck`, `lockLiftForVideoCheck` and `LiftVideoAutoRejectedBefore`, its stats
  (`CountLiftVideoCheckResultsForAdmin`, `CountLiftVideoCheckFlagsForAdmin`), `RetireLiftsByUser`, `RetiredLiftVideoExists`, and
  queries on ids already filtered in the same statement or transaction.
