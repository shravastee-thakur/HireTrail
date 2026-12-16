# HireTrail: Decisions

Append-only. Never rewrite an entry. If a decision changes, add a new one
and mark the old one `Superseded by NNN`.

Format: what we chose, why, and what would make us revisit it.

---

## Architecture

### 001. Three layers, handlers never touch repositories
Flow: handler (parse, validate, respond) -> service (rules, transactions)
-> repository (SQL). Services own transaction boundaries because a service
is the only layer that knows when two writes must succeed together.
**Revisit:** never for this project. This is the point of the exercise.

### 002. Hand-written pgx queries, no sqlc in v1
sqlc generates the SQL layer for you, which hides exactly what I am here
to learn: joins, transactions, scanning, error mapping. Two query styles
in one repo is worse than either style alone.
**Revisit:** Phase 9, as a full refactor of the repository layer, not a mix.

### 003. No logger wrapper package
slog is already structured. Set it up in main, pass *slog.Logger into
constructors. A pkg/logger wrapper adds a second API to maintain and
teaches nothing.
**Revisit:** if we need log shipping with shared fields across services.

### 004. Monorepo, go.mod inside backend/
Module path is github.com/<user>/hiretrail/backend so imports match the
real path. All commands run from backend/. Render Root Directory = backend.
**Revisit:** if the frontend and backend ever need separate deploy cycles.

---

## Data model

### 005. Tables are added when the phase needs them
Phase 2: users, companies, applications. Phase 3: refresh_tokens.
Phase 5: application_events. Phase 6: reminders, notifications.
Designing the worker tables before writing the worker means designing
them twice.
**Revisit:** never. This is what migrations are for.

### 006. Companies belong to a user, not shared globally
unique(user_id, lower(name)). A global company table brings dedup and
privacy problems that a personal tracker does not need. Auto-created in
the same transaction as the application.
**Revisit:** if HireTrail ever becomes multi-tenant with shared company data.

### 007. Every user-owned table carries user_id
Including events and reminders, where it is technically redundant.
Authorization becomes a WHERE clause instead of a chain of joins, and a
forgotten join cannot leak another user's data.
**Revisit:** never.

### 008. last_company_response_at is stored on applications
Updated in the same transaction as the event insert. Ghost detection
becomes an indexed scan instead of an aggregate over events on every read.
Deliberate denormalization, one column, one writer.
**Revisit:** if event volume makes the double write a bottleneck.

### 009. All timestamps are timestamptz in UTC
User timezone is a display concern, stored on users. No local times in
the database.
**Revisit:** when we add quiet hours or local-time reminder delivery.

---

## Domain rules

### 010. Nine statuses, terminal states are locked
APPLIED, ASSESSMENT, INTERVIEW, OFFER (active) and ACCEPTED, DECLINED,
REJECTED, WITHDRAWN, GHOSTED (terminal). Any active -> any active except
back to APPLIED. Any active -> terminal. Terminal -> nothing.
Same-status repeats allowed only for INTERVIEW and ASSESSMENT (new round).
Loose on purpose: real pipelines are messy. Reject nonsense, not reality.
**Revisit:** if users need to reopen a closed application.

### 011. Archived is a timestamp, not a status
archived_at on applications. Where you are in the pipeline and whether
you still care about it are two different questions. A status enum cannot
hold both.
**Revisit:** never.

### 012. Possibly-ghosted is computed, never stored
Returned as possibly_ghosted plus days_silent at read time. A stored flag
is a second source of truth that has to be kept in sync forever, and it
goes stale the moment a company replies.
**Revisit:** if the calculation gets too expensive to run per request.

### 013. Ghosting thresholds depend on stage
21 days of silence after APPLIED or ASSESSMENT. 14 days after INTERVIEW.
OFFER is not checked. A flat 30 days ignores that silence after an
interview is far more suspicious than silence after applying.
User confirms GHOSTED or dismisses it. The system never decides alone.
**Revisit:** after looking at real response-time data from analytics.

### 014. Events carry an actor: USER, COMPANY, SYSTEM
Only COMPANY events reset the silence clock. My own notes and follow-ups
do not. Without this field, "no response" is undefined and ghosting is
guesswork.
**Revisit:** never. This is load-bearing.

### 015. Follow-up default 15 days, max 3 automatic nudges
Scheduled at applied_at + 15 days, overridable per application. A COMPANY
event cancels the pending follow-up and schedules the next one. Terminal
status or archive cancels everything. After 3 unanswered follow-ups, stop
scheduling and surface it in analytics instead.
**Revisit:** if 3 proves too aggressive or too passive in real use.

### 016. Ghost alerts dedupe on the silence streak
Key: ghost:{application_id}:{last_company_response_at}. If the company
replies, the timestamp changes, so a later silence can alert again.
No extra "already alerted" state to maintain.
**Revisit:** never.

---

## API

### 017. Status change is its own endpoint
POST /applications/{id}/status, not a status field inside PATCH. The
transition writes an event and reschedules reminders. Side effects that
big should be visible in the URL. PATCH is for editable fields only.
**Revisit:** never.

### 018. One error shape and one list shape, everywhere
Error: {error:{code,message,fields,request_id}}
List: {data:[],page,limit,total}
Single: {data:{}}
Decided before the first handler so nothing drifts.
**Revisit:** never.

### 019. Access JWT (15 min) + refresh token (7 days) hashed in Postgres
Adding refresh later means touching every auth path, so do it once.
Refresh tokens are stored hashed and revocable, which a single long-lived
JWT cannot offer. JSON response body for now, httpOnly cookie when the
React frontend arrives.
**Revisit:** at frontend integration, for cookie vs header transport.

---

## Scope

### 020. The worker writes notifications, it does not send email
A Notifier interface with a console implementation. Real SMTP goes behind
the same interface later. Phases 6 and 7 are about concurrency and failure
handling, not debugging email credentials.
**Revisit:** Phase 9.

### 021. Postman only until Phase 7, then a real concurrency check
No test suites for now. But Postman cannot prove two workers do not claim
the same reminder. Phase 7 requires a Go test or script that fires
concurrent claims. Skipping verification of concurrency is not an option.
**Revisit:** Phase 7, non-negotiable.

### 022. Explicitly out of scope for v1
Resume parsing, inbox scraping, job board scraping, OAuth login, password
reset email, teams or sharing, Redis, microservices, full event sourcing.
**Revisit:** only after Phase 8 ships.

---

## Open questions

Not decided yet. Do not build speculatively.

- Quiet hours and delivery in the user's local timezone (Phase 6 or later)
- Real email provider and bounce handling (Phase 9)
- Whether analytics needs date-bucketed tables or plain aggregates suffice (Phase 8)
- Index list for applications and reminders (settle in Phase 2 and 6 with real queries)