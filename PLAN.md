# Kheun Lift — แผนหลัก (Go + ภาพรวม)

งานหน้าเว็บอยู่ที่ [`../kheun-lift-frontend-next/PLAN.md`](../kheun-lift-frontend-next/PLAN.md) (เลข Phase ตรงกัน)

**เป้าหมาย:** deploy จริงบน domain ของตัวเอง ใช้เป็นผลงานใน resume

---

## สถาปัตยกรรม

```
app.<domain> (Next, Vercel) ──► api.<domain> (Go, Railway) ──► Neon Postgres (Singapore)
                                          ├──► Resend (email), Google OAuth
                                          └──► queue (retry) ──► ai-verifier (service แยก, ไม่เปิด public) ──► AI
```

- Session cookie `kheun_session` (httpOnly, SameSite=Lax, Domain=.<domain>) ไม่ใช้ JWT
- CORS + CrossOriginProtection ยอมแค่ `APP_ORIGIN` origin เดียว
- login / register / forgot password ต้องเรียกจาก browser ตรง ๆ ไม่งั้น Go เห็น IP ของ Vercel และ rate limit นับทุกคนรวมกัน

## การตัดสินใจ

| เรื่อง             | เลือก                                   | เหตุผล                                        |
| ------------------ | --------------------------------------- | --------------------------------------------- |
| เชื่อม Next กับ Go | domain ของตัวเอง แยก app. / api.        | same-site, cookie ส่งข้ามได้                  |
| Host               | Vercel / Railway Hobby / Neon prod ใหม่ | Railway ไม่หลับ (~$5/เดือน), region Singapore |
| Domain + DNS       | Cloudflare Registrar                    | ราคาทุน, DNS อยู่ที่เดียวกับ R2               |
| Email              | Resend ผ่าน `net/http`                  | ไม่ต้องลง SDK                                 |
| Repost             | ไม่ทำ                                   | ซับซ้อน แต่ไม่โชว์ฝีมือเพิ่ม                  |
| Test               | เฉพาะจุดเสี่ยง, ต้องอนุมัติ             | auth, OTP, ranking                            |
| Reject             | ต้องมีเหตุผล                            | ผู้ใช้ต้องรู้ว่าทำไมไม่ผ่าน                   |
| AI                 | ช่วย admin เท่านั้น ไม่ verify เอง      | AI ตัดสินความลึก / lockout ไม่ได้             |
| หน้าเว็บ           | mobile first, ต้อง login ก่อนทุกหน้า    | ผู้ใช้หลักเข้าจากมือถือ ไม่มีหน้า public      |

## กติกาโค้ด Go

- ลอกโครงจาก `internal/lifts/`: queries → model → repository → (service) → handler → routes
- สร้าง service เฉพาะเมื่อมี transaction หรือกฎทางธุรกิจ ไม่งั้น handler เรียก repository ตรงๆ (lifts มีแค่ `Create` ที่ผ่าน service)
- ทุก request ที่แตะ DB ใส่ timeout 5 วิ, อ่าน body ด้วย `middleware.DecodeBody`, id ใช้ `middleware.ParseID`
- error ที่ผู้ใช้ควรรู้ → `var ErrXxx` ใน service; error อื่น → log แล้วตอบ 500 (ห้ามส่ง error ของ DB ออกไป)
- รูปแบบ response: `{"message": "...", "data": ...}`
- list ที่ยาวใช้ cursor (`?cursor=<id>`, ทีละ 20, ตอบ `nextCursor`) ไม่ใช้ OFFSET

## สถานะ (2026-11-15)

- ✅ register / login / logout / session, users (me, แก้, ลบ), exercises, lifts CRUD, leaderboards, weight-classes, CORS + trusted origin (ทดสอบจาก `localhost:3002` แล้ว), seed แยกใน `make seed`

---

## Phase 1 — Deploy

- [ ] ซื้อ domain ที่ Cloudflare, สมัคร Railway (Hobby, Singapore) + Resend + Google Cloud, สร้าง Neon prod
  - DNS (เมฆสีเทา): `app` → Vercel, `api` → Railway, `img` → R2 prod
  - dev DB มี user ปลอม `password123` ห้ามใช้เป็น prod
- [x] รวมโค้ดตั้ง cookie เป็นฟังก์ชันเดียว ใช้ทั้ง login / logout / ลบบัญชี + เพิ่ม `COOKIE_DOMAIN` (`internal/middleware/cookie.go`)
  - ⚠ ต้องตั้ง `COOKIE_DOMAIN=.<domain>` บน prod ไม่งั้น Next มองไม่เห็น cookie; ยังไม่ได้ทดสอบบน domain จริง
- [ ] rate limit เห็น IP จริง: โค้ดอ่าน `TRUSTED_PLATFORM_HEADER` แล้ว (`cmd/api/main.go`) → บน prod ตั้ง `X-Real-IP`
  - ⚠ docs ของ Railway ไม่ได้บอกว่าเขียนทับ header ที่ client ส่งมา: หลัง deploy ลองส่ง `X-Real-IP` ปลอมแล้วดูว่า rate limit ยังนับ IP จริงไหม
- [ ] deploy + `make migrate` กับ prod (ขออนุมัติก่อน, ห้าม `make seed`)
- [ ] สร้าง bucket R2 prod + custom domain + ตั้ง env `R2_*` (bucket dev ใช้ r2.dev ทำแล้ว)
- [x] `POST /users/me/profile-image` (multipart ช่อง `profileImage`, ≤ 2 MB, jpeg/png/webp ตรวจจากเนื้อไฟล์) เก็บที่ R2 key `profile-images/<userId>` เขียนทับรูปเดิม, ลบบัญชีแล้วลบรูปด้วย
  - ทดสอบอัปรูปกับ bucket dev แล้ว เปิดลิงก์เห็นรูป; frontend ยังไม่ได้ทำ
- [x] `DELETE /users/me/profile-image` ลบใน R2 ก่อนแล้วตั้ง `profileImage` = NULL, กดซ้ำได้ 200
  - ⚠ ยังไม่ได้ทดสอบกับ R2 จริง
- [x] `GET /lifts/users/:id` ส่งเฉพาะ verified; `GET /lifts/:id` ที่ยังไม่ verified ให้เฉพาะเจ้าของ (คนอื่นได้ 404); เจ้าของดูทุกสถานะได้ที่ `/lifts/me`

**เสร็จเมื่อ:** สมัคร → login → กรอกโปรไฟล์ → ส่ง lift ได้บน app.<domain>, logout แล้ว cookie หาย

### ค้างจาก code review (2026-12-04)

แก้แล้ว: rate limit อ่าน IP จาก header, อัปรูปขยาย timeout, อีเมลเป็นตัวเล็ก (+ migration `00008`), ลบ session หมดอายุตอน login, query รุ่นน้ำหนักใช้ร่วมกัน, ไม่มี `APP_ORIGIN` แล้ว server ไม่ยอมเริ่ม

- [ ] รัน migration `00008` (อีเมลเป็นตัวเล็ก) กับ dev แล้ว เหลือ prod (ขออนุมัติก่อน)
- [x] leaderboard ใส่ `LIMIT` ไหม (`internal/queries/leaderboards.go`) → top 100 + ต้อง login ถึงดู leaderboard ได้ (`/exercises` ยัง public เพราะ Next cache ไว้โดยไม่ส่ง cookie)
- [x] test `verifyPassword` + `decodeUpdateUser` (Go ล้วน ไม่ใช้ DB) → เขียนแล้ว รันผ่านแล้ว
- [x] ตัวกรอง gender ของ leaderboard ใช้ gender ปัจจุบันของ user → เปลี่ยนไปใช้ gender ของรุ่นน้ำหนักที่ lift สังกัดแล้ว
- [x] lift ที่ `rejected` ทำให้ส่งน้ำหนัก/reps เดิมซ้ำไม่ได้ (409, `LiftExists`) → `LiftExists` ไม่นับ lift ที่ rejected แล้ว
- [x] leaderboard เปิดเผย `bodyWeight` → ตั้งใจให้เห็น ไม่แก้ (ตอนนี้ต้อง login ก่อนดู)
- [x] login/register พร้อมกันคนที่ 3 ได้ 503 ทันที (`hashSlots`) → รอคิวแทน สูงสุด 5 วินาที แล้วค่อย 503
- [x] graceful shutdown ใน `cmd/api/main.go` (deploy แล้ว request ที่ค้างโดนตัด) → ทำแล้ว รอ SIGTERM สูงสุด 10 วินาที
- [x] `make migrate` โหลด `.env` ทับ `DIRECT_DATABASE_URL` ที่ใส่หน้าคำสั่ง → กับ prod ใช้ `goose -dir migrations postgres "<prod url>" up` ตรงๆ หรือแก้ Makefile → `make migrate` ใช้ `DIRECT_DATABASE_URL` ที่ส่งมาก่อน ถ้าไม่ส่งค่อยอ่านจาก `.env` (`seed` ยังอ่านแค่ `.env`)
- [x] ข้อความ 404 ผิด `"model.Exercise not found"` (`internal/exercises/handler/exercises.go`) → เปลี่ยนเป็น `"Exercise not found."`
- [x] ลบ `type Exercise` ที่ไม่ได้ใช้ใน `internal/auth/model/auth.go`; โฟลเดอร์ว่าง `cmd/worker`, `internal/email`, `internal/mailjob`, `internal/verification` → ลบแล้ว
- [x] comment ใน down ของ `seeds/00005_seed_mock_users.sql` ล้าสมัย: FK เป็น CASCADE แล้ว ลบ user ปลอมจะลบ lift ของเขาด้วย → แก้ comment แล้ว; ต่อมาลบ seed `00005`/`00006` ทิ้ง (ข้อมูลอยู่ใน DB dev แล้วจากตอนรันเป็น migration 5–6) เหลือ `00007` (Lifter 120 คนในรุ่น 83 kg)
- [x] ความสม่ำเสมอ: `PATCH /users/me` ไม่เช็ก `Content-Type`, ปน `gin.H` กับ `map[string]string`, register ไม่ตั้ง `Cache-Control: no-store` → เพิ่ม `middleware.RequireJSON` ใน PATCH, ใช้ `gin.H` ทั้งหมด, register ตั้ง `no-store` แล้ว
- [x] frontend: `/leaderboards/*` ต้อง login → frontend เรียกผ่าน `serverFetch` ที่ส่ง cookie อยู่แล้ว
- [ ] Railway: เช็กว่ารอหลัง SIGTERM กี่วินาทีก่อน kill (ตัวแปร draining ใน docs) ให้ ≥ 10 วินาที ไม่งั้น graceful shutdown ไม่มีผล

## Phase 2 — Admin ตรวจ lift (ห้ามตัด)

ตอนนี้ verify ได้ทางเดียวคือแก้ DB เอง leaderboard จึงว่าง และ feature อื่นทั้งหมดต้องใช้ lift ที่ verified

- [ ] migration: `User.role` (user / admin), `LiftRecord.rejectReason`
  - ตั้ง admin คนแรกด้วย SQL ใน Neon console (ไม่ทำ endpoint ตั้ง admin)
- [ ] session และ `/users/me` ส่ง `role` กลับมา
- [ ] middleware `RequireAdmin` → 403
- [ ] `GET /admin/lifts?status=pending&cursor=` เก่าสุดก่อน
- [ ] `PATCH /admin/lifts/:id/status` `{status, reason}`
  - เปลี่ยนได้เฉพาะ lift ที่ยัง pending (ไม่ใช่ → 409)
  - reject ต้องมี reason 1–300 ตัว, verify ห้ามมี reason
  - ทำใน service + transaction (Phase 7 จะเพิ่ม notification ตรงนี้)
- [ ] ให้ admin ดู lift ที่ยังไม่ verified ผ่าน `GET /lifts/:id` ได้

**เสร็จเมื่อ:** verify แล้ว lift ขึ้น leaderboard, reject แล้วเจ้าของเห็นเหตุผลใน `/lifts/me`

## Phase 2.5 — ฤดูกาล leaderboard (รายปี)

ฤดูกาลแรกคือ 2027 (lift ที่ส่งก่อนปี 2027 นับรวมในฤดูกาล 2027)

- [ ] leaderboard แบ่งหน้าละ 50: รับ `?page=N` (เริ่ม 1) แล้วเปลี่ยน `LIMIT 100` ท้าย `ListLeaderboard` เป็น `LIMIT 50 OFFSET (page - 1) * 50`
  - `row_number()` คำนวณก่อน `LIMIT` อันดับในหน้า 2 จึงเริ่มที่ 51 ถูกต้องเอง
  - ส่ง `total` (จำนวนคนทั้งหมด) กลับไปด้วย ใช้ทำปุ่มหน้าและข้อความ "X lifters"
  - ส่งแถวของคนที่ login (`me`) และแถวที่อยู่เหนือหนึ่งอันดับกลับไปด้วย เพราะคนนั้นอาจไม่อยู่ในหน้าที่เปิด (frontend ใช้ทำการ์ด "Your rank" และข้อความ "ต้องยกอีกเท่าไหร่ถึงแซง")
  - การ์ด leaderboard บน dashboard ใช้แค่ 3 แถว เรียกหน้า 1 ก็พอ

- [ ] leaderboard รับ `?season=YYYY` (ไม่ส่ง = ปีปัจจุบัน) กรองตาม `createdAt` ไม่ต้องทำ migration หรือ cron
  - lift อยู่ฤดูกาลไหนให้ดูจาก `createdAt` (ตอนส่ง) ไม่ใช่ตอน verify ถ้า admin ตรวจช้า ผู้ใช้ต้องไม่เสียสิทธิ์
  - ไม่มีช่องให้กรอก "วันที่ยกจริง" (กรอกย้อนหลังโกงได้)
- ช่วงผ่อนผัน: รับ lift ถึง 31 ธ.ค., admin ตรวจที่ค้างให้เสร็จภายใน 15 ม.ค. ระหว่างนี้หน้าเว็บแสดงว่า "รอผลสุดท้าย"
- [ ] ก่อนปิดฤดูกาลแรก (ม.ค. 2028): migration `SeasonStanding` (season, exerciseId, weightClassId, userId, rank, liftId) แล้ว `INSERT … SELECT` จาก query leaderboard ปีละครั้ง (admin รันเอง ไม่ใช้ cron)
  - หน้าฤดูกาลเก่าและ badge Podium / Champion อ่านจากตารางนี้ ผลจะไม่เปลี่ยนถ้ามีคนลบ lift ทีหลัง
  - ⚠ ต้องตัดสินใจตอนออกแบบ: FK ไปที่ `User` ถ้าเป็น RESTRICT คนที่เคยติดอันดับจะลบบัญชีไม่ได้
- badge Podium / Champion นับทุกฤดูกาล (ได้แล้วไม่หาย)
- ไม่ส่งเมลแจ้ง noti และไม่แจ้งตอนเริ่มฤดูกาลใหม่ (หน้าเว็บแสดงแถบเองจากวันที่) เมลใช้เฉพาะ forgot password

## Phase 3 — AI ช่วยตรวจ lift (service แยก `ai-verifier`)

admin กด verify เองเสมอ AI แค่ติดธง + เขียนความเห็น ไม่ train model เองจนกว่าจะมี label จาก Phase 2 พอ
แยกเฉพาะตัวนี้เป็น service เพราะช้า ใช้ทรัพยากรต่าง และล่มต้องไม่ลาก api ส่วนอื่นยังเป็น monolith (JOIN ข้าม domain แยกแล้วแย่ลง)

- [ ] เช็กแบบไม่ใช้ AI ใน api ตอนสร้าง lift → ติดธง (ทำก่อนได้ ไม่ต้องรอ service ใหม่)
  - วิดีโอมีอยู่จริง (YouTube oEmbed)
  - URL วิดีโอซ้ำกับ lift อื่น
  - น้ำหนักสูงผิดปกติเมื่อเทียบกับน้ำหนักตัว
- [ ] ตัดสินใจวิธีตรวจหลังมีคลิปจริง (ยังไม่เลือก)
  - pose estimation สำเร็จรูป (MediaPipe / YOLO-pose) + กฎเอง (squat: สะโพกต่ำกว่าเข่า, bench: ศอกล็อก, deadlift: สะโพก+เข่าล็อก) → ต้องให้อัปโหลดคลิป, น่าจะเป็น Python
  - หรือ LLM ดูภาพ (Claude รับรูป ไม่รับวิดีโอ) จากภาพปก YouTube หรือเฟรมจากคลิปที่อัปโหลด
  - ⚠ ห้ามดาวน์โหลดจาก YouTube (ผิดเงื่อนไข)
- [ ] `ai-verifier/` ใน repo นี้ (ภาษาตามวิธีที่เลือก) ไม่มี DB ของตัวเอง, ไม่เปิด public
- [ ] migration `LiftRecord.aiVerdict`, `aiNote` (NULL = ยังไม่ตรวจ) ส่งไปกับ `/admin/lifts`
- [ ] api: หลัง commit lift ส่งงาน `{liftId, videoUrl, exercise, weight, bodyweight}` เข้า queue ที่ retry ได้; ส่งไม่สำเร็จ → log แล้วตอบ 201 ตามเดิม
- [ ] api: `POST /internal/lifts/:id/ai-verdict` รับผลจาก ai-verifier
  - ⚠ ต้องเช็คว่ามาจาก ai-verifier เท่านั้น (ห้ามตัด) ไม่งั้นใครก็เขียนผลปลอมได้
  - lift ถูกลบ → 404 ให้ task จบ, ไม่ใช่ pending → ไม่เขียนทับ, เรียกซ้ำ → เขียนทับได้
- ⚠ queue และ auth ระหว่าง service ขึ้นกับ host (Cloud Run → Cloud Tasks + OIDC token)
- ⚠ ถ้าใช้ Cloud Run: CPU ถูกจำกัดหลังตอบ response → ห้ามใช้ goroutine ทำงานต่อหลังตอบ ใช้ queue

**เสร็จเมื่อ:** admin เห็นธงและความเห็นของ AI ในการ์ดแต่ละอัน, ปิด ai-verifier แล้วยังส่ง lift ได้

## Phase 4 — Achievement

- [ ] `GET /users/:id/achievements` คำนวณสดทุกครั้ง ไม่สร้างตาราง
- badge: First Rep, Big Three, Bench 1×BW, Squat 1.5×BW, Deadlift 2×BW, 300/400/500 Club, Podium, Champion (นับเฉพาะ verified)
- ใช้น้ำหนักตัวปัจจุบัน (ข้อจำกัด: แก้น้ำหนักแล้ว badge อาจหาย)

**เสร็จเมื่อ:** lift ถูก verify แล้วเห็น badge ใหม่

## Phase 5 — Forgot password + Google login

- [ ] migration `PasswordReset` (1 user มีได้ 1 รหัส), ส่ง email ผ่าน Resend (ต้องยืนยัน domain ก่อน)
- [ ] `POST /auth/password/forgot`: ตอบข้อความเดิมเสมอ, ขอใหม่ได้ทุก 60 วิ, รหัส 6 หลักจาก `crypto/rand`, เก็บแค่ hash, หมดอายุ 10 นาที
- [ ] `POST /auth/password/reset`: ผิดได้ 5 ครั้ง; ถูกแล้วเปลี่ยนรหัส + ลบ session ทั้งหมด ใน transaction เดียว
- [ ] migration `User.googleSub` + password เป็น NULL ได้; login ที่ไม่มีรหัสให้ทำเหมือนไม่เจอ user
- [ ] `GET /auth/google` + `/callback` (`x/oauth2`, state + PKCE)
  - ⚠ ผูกบัญชีเดิมด้วย email ได้เฉพาะเมื่อ `email_verified = true`
- [ ] แยก `CreateSession` ใช้ร่วมกันระหว่าง login กับ Google

**เสร็จเมื่อ:** reset รหัสผ่านด้วย email จริงได้, login ด้วย Google ได้ทั้งบัญชีใหม่และบัญชีเดิม

## Phase 6 — Feed + Like + Comment

feed = lift ที่ verified เรียงใหม่สุดก่อน ไม่สร้างตาราง post แยก

- [ ] migration `LiftLike` (PK liftId+userId), `LiftComment` (1–500 ตัว), index สำหรับ feed
- [ ] `GET /feed?cursor=` มี likeCount, commentCount, likedByMe ใน query เดียว (ห้าม N+1)
- [ ] `PUT` / `DELETE /lifts/:id/like` กดซ้ำไม่ error, ตอบ likeCount ล่าสุด
- [ ] `GET` / `POST /lifts/:id/comments`, `DELETE /comments/:id` (เจ้าของหรือ admin)
- [x] ตัดสินใจ: ลบบัญชีแล้วลบ lift ตามไปด้วยไหม → ลบด้วย, FK `LiftRecord_userId_fkey` เป็น `ON DELETE CASCADE` (migration 00007)

**เสร็จเมื่อ:** ไถ feed, like, comment, ลบ comment ตัวเองได้

## Phase 7 — Notification

อันดับเปลี่ยนตอน admin verify เท่านั้น → สร้าง notification ตรงนั้นจุดเดียว ไม่ต้องมี cron

- [ ] migration `Notification` (เก็บ `type` + `data` JSON, หน้าเว็บสร้างข้อความเอง)
- [ ] ตอน verify / reject (transaction เดียวกัน): `lift_verified`, `lift_rejected`, `rank_dropped`
- [ ] `GET /notifications?cursor=`, `GET /notifications/unread-count`, `POST /notifications/read`

**เสร็จเมื่อ:** verify แล้วเจ้าของได้แจ้งเตือน, คนที่อันดับตกได้แจ้งเตือน

## ปิดงาน

- [x] ลบ session ที่หมดอายุตอน login, รวม SQL หา weight class ให้เหลือชุดเดียว
- [ ] test (ถ้าอนุมัติ): password hash, เงื่อนไข badge, OTP
- [ ] บัญชี demo บน prod ที่มี lift verified + badge
- [ ] README: ลิงก์เว็บจริง, diagram, เหตุผลที่เลือก stack, ความปลอดภัยที่ทำ, วิธีรันบนเครื่อง

---

## Migration

- ไฟล์ใหม่เริ่มที่ `00009` (DB dev เคยรัน seed เป็นเลข 5–6 ถ้าใช้เลขน้อยกว่า goose จะ error)
- ลำดับ: เขียน → ขออนุมัติ → รันกับ dev → ทดสอบ → ขออนุมัติ → รันกับ prod

## Environment variables

| ตัวแปร                                                                                    | dev                                          | prod                                        |
| ----------------------------------------------------------------------------------------- | -------------------------------------------- | ------------------------------------------- |
| `DATABASE_URL` / `DIRECT_DATABASE_URL`                                                    | Neon dev                                     | Neon prod (pooled / direct)                 |
| `PORT`                                                                                    | `3001`                                       | host ตั้งให้                                |
| `GIN_MODE`                                                                                | ว่าง (debug log)                             | `release`                                   |
| `COOKIE_SECURE`                                                                           | `false`                                      | ไม่ใส่                                      |
| `COOKIE_DOMAIN`                                                                           | ว่าง                                         | `.<domain>`                                 |
| `APP_ORIGIN`                                                                              | `http://localhost:3002`                      | `https://app.<domain>`                      |
| `TRUSTED_PLATFORM_HEADER`                                                                 | ว่าง                                         | ตาม docs ของ host                           |
| `RESEND_API_KEY`, `EMAIL_FROM`                                                            | key ทดสอบ                                    | key จริง, `noreply@<domain>`                |
| `GOOGLE_CLIENT_ID` / `_SECRET` / `_REDIRECT_URL`                                          | `http://localhost:3001/auth/google/callback` | `https://api.<domain>/auth/google/callback` |
| `ANTHROPIC_API_KEY` (ai-verifier เท่านั้น, ถ้าใช้ LLM)                                    | key ทดสอบ                                    | key จริง                                    |
| `R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `R2_BUCKET`, `R2_PUBLIC_URL` | bucket dev (ว่างได้ อัปรูปจะได้ 500)         | bucket prod                                 |

ทุกตัวต้องอยู่ใน `.env.example` (ค่าว่าง) — ห้าม commit `.env`

## ถ้าไม่ทัน ตัดจากบนลงล่าง

1. แจ้งเตือน like / comment
2. Notification
3. Comment
4. Google login
5. AI
6. Feed

**ห้ามตัด:** Phase 1, Phase 2, README + บัญชี demo
