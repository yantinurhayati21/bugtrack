# BugTrack

A defect tracker for QA and development teams: report bugs with clear reproduction steps, move them through a strict workflow, and keep a full audit trail of every change.

**Stack:** Go · PostgreSQL · React · TypeScript · Tailwind CSS · Playwright · Docker · GitHub Actions

> **Live demo:** _add your Vercel URL here after deploying_ · demo login `demo@bugtrack.dev` / `demo12345`

![Dashboard](docs/screenshots/02-dashboard.png)

## Features

- **Bug reports built for QA**: steps to reproduce, expected vs actual result, environment, severity and priority.
- **Enforced workflow**: the API only allows valid status changes, so a bug cannot jump from *Open* to *Resolved* without being worked on.

  ```mermaid
  stateDiagram-v2
    [*] --> Open
    Open --> InProgress: Start progress
    Open --> Closed: Won't fix / duplicate
    InProgress --> Resolved: Mark resolved
    InProgress --> Open: Back to open
    Resolved --> Closed: Verified
    Resolved --> Reopened: Retest failed
    Reopened --> InProgress
    Reopened --> Closed
    Closed --> Reopened
  ```

- **Audit trail**: every status, assignee, severity, priority and text change is stored and shown as a history timeline.
- **Readable keys** per project (`WEB-12`, `PAY-3`), generated safely even when two bugs are created at the same moment.
- **Dashboard**: active and critical bugs, bugs assigned to you, status breakdown, recent activity.
- **Search and filters** by project, status, severity, priority and assignee, kept in the URL so a filtered list can be shared.
- **Comments** on every bug.
- **Auth** with bcrypt-hashed passwords and JWT tokens. Only the reporter or an admin can delete a bug.
- **Accessible, responsive UI**: labelled inputs, visible keyboard focus, field-level error messages, mobile layout.

| Bug list | Bug detail |
|---|---|
| ![Bug list](docs/screenshots/03-bug-list.png) | ![Bug detail](docs/screenshots/04-bug-detail.png) |

## Testing

Testing is a first-class part of this project:

| Layer | Tool | What it covers |
|---|---|---|
| Unit | Go `testing` | Workflow rules, input validation, JWT and password hashing |
| API integration | Go `testing` + real PostgreSQL | Auth flow, full bug lifecycle, filters, permissions, CORS |
| API contract | Postman collection ([docs/](docs/BugTrack.postman_collection.json)) | 14 requests, 28 assertions incl. negative cases |
| End-to-end | Playwright (TypeScript) | Sign in/out, validation, report → resolve → close, editing, filters, mobile smoke test |
| CI | GitHub Actions | Runs all of the above on every push |

See the [test plan](docs/TEST_PLAN.md) for scope, cases and the bugs the tests caught during development.

## Architecture

```
frontend/  React + TypeScript (Vite)  ──HTTP/JSON──▶  backend/  Go REST API  ──▶  PostgreSQL
           TanStack Query, React Router               chi router, pgx, JWT
```

```
backend/
  cmd/api/            entry point: config, migrations, seed, HTTP server
  internal/domain/    business rules (workflow, validation), no DB or HTTP code
  internal/store/     all SQL queries
  internal/api/       HTTP handlers, auth middleware, JSON errors
  internal/auth/      JWT and bcrypt
  internal/db/        connection + embedded SQL migrations
  internal/seed/      demo data
frontend/
  src/pages/          Dashboard, Bugs, Bug detail, Report bug, Projects, Sign in
  src/components/     UI kit, badges, layout
  src/lib/            typed API client, auth context, types
  e2e/                Playwright tests
docs/                 Postman collection, test plan, screenshots
```

## Run it locally

Requirements: Docker Desktop and Node.js 20+. Go is optional (the API runs in Docker).

```bash
# 1. Database + API (creates the demo data on first start)
docker compose up --build -d

# 2. Frontend
cd frontend
npm install
npm run dev
```

Open http://localhost:5173 and click **Fill in demo account**.

### Run the tests

```bash
# Go unit + integration tests (uses the bugtrack_test database from docker compose)
cd backend
TEST_DATABASE_URL="postgres://bugtrack:bugtrack@localhost:5433/bugtrack_test?sslmode=disable" go test ./...

# Playwright (needs the API running)
cd frontend
npx playwright install chromium   # or set PW_CHANNEL=msedge to use the installed Edge
npm run test:e2e

# Postman collection from the command line
npx newman run docs/BugTrack.postman_collection.json
```

No Go installed? Run the backend checks inside Docker:

```bash
docker run --rm -v "$PWD/backend:/src" -w /src golang:1.25 sh scripts/docker-go.sh check
```

## API

All endpoints are under `/api` and return JSON. Errors always look like
`{"error": {"code": "validation_failed", "message": "...", "fields": {"title": "..."}}}`.

| Method | Path | Description |
|---|---|---|
| GET | `/health` | API and database status |
| POST | `/auth/register`, `/auth/login` | Returns a JWT token and the user |
| GET | `/auth/me`, `/users` | Current user, all users |
| GET | `/stats?project_id=` | Dashboard numbers |
| GET / POST | `/projects` | List / create projects |
| GET | `/bugs?project_id=&status=&severity=&priority=&assignee=me\|none\|id&q=&sort=&page=` | Paginated, filtered list |
| POST | `/bugs` | Report a bug |
| GET / PATCH / DELETE | `/bugs/{id}` | Read, partial update (incl. status), delete |
| GET / POST | `/bugs/{id}/comments` | Comments |
| GET | `/bugs/{id}/activity` | Audit trail |

## Deploy (free tiers)

1. **Database**: create a PostgreSQL database on [Neon](https://neon.tech) or Supabase and copy the connection string.
2. **API**: on [Render](https://render.com), create a *Web Service* from this repo with root directory `backend` and the Docker runtime. Set the variables from [`backend/.env.example`](backend/.env.example) (`APP_ENV=production`, `DATABASE_URL`, a random `JWT_SECRET` of 32+ characters, `CORS_ORIGINS` = your Vercel URL). For a public demo also set `SEED_DEMO=true` and `DEMO_RESET_DAILY=true`: the database is **erased** and seeded again on the first start of each day, so visitors always find clean data.
3. **Frontend**: on [Vercel](https://vercel.com), import the repo with root directory `frontend` and set `VITE_API_URL` to the Render URL.
4. Put the Vercel URL at the top of this README and on your portfolio.
5. Optional: set the GitHub Actions variable `DEMO_API_URL` to the Render URL. [`demo-warmup.yml`](.github/workflows/demo-warmup.yml) then wakes the API once after midnight (WIB), so the daily reset is done before anyone visits.

Free Render services sleep after 15 quiet minutes. The first visit then takes about a minute, and the frontend says so while it waits.

## What I learned / decisions

- Keeping business rules in a `domain` package with no database code made the workflow easy to unit test.
- Bug numbers come from `UPDATE projects SET bug_seq = bug_seq + 1 ... RETURNING`, which locks the project row, so concurrent reports never get the same key.
- `PATCH` distinguishes "field missing" from `"assignee_id": null` (unassign) with a small custom JSON type.
- The E2E tests found two real issues during development: a form that did not move focus to the first error, and a dropdown whose accessible name was wrong.
