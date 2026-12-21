# BugTrack test plan

## 1. Scope

| In scope | Out of scope |
|---|---|
| Authentication (register, sign in, sign out, session expiry) | Load / performance testing |
| Projects (list, create, duplicate key) | Email notifications (not built) |
| Bugs (report, edit, workflow, assign, severity/priority, delete) | File attachments (not built) |
| Comments and activity history | Cross-browser beyond Chromium/Edge |
| Search, filters, sorting, pagination | |
| API validation, error format, permissions, CORS | |
| Responsive layout (desktop 1280px+, mobile 390px) | |

## 2. Approach

| Level | Tool | Location | Runs in CI |
|---|---|---|---|
| Unit | Go `testing` | `backend/internal/**/*_test.go` | Yes |
| API integration (real PostgreSQL) | Go `httptest` | `backend/internal/api/api_test.go` | Yes |
| API contract / negative | Postman + Newman | `docs/BugTrack.postman_collection.json` | Manual |
| End-to-end UI | Playwright (TypeScript) | `frontend/e2e/` | Yes |
| Exploratory | Manual, desktop + mobile | — | — |

**Entry criteria:** API and database start cleanly, demo data is seeded.
**Exit criteria:** all automated tests pass, no open Critical/High bugs.

## 3. Test cases

### Authentication
| ID | Case | Expected | Automated |
|---|---|---|---|
| AUTH-01 | Open a protected page while signed out | Redirected to sign in | E2E |
| AUTH-02 | Sign in with a wrong password | "Incorrect email or password", stays on sign in | E2E, API, Postman |
| AUTH-03 | Sign in with the demo account | Dashboard shown | E2E, Postman |
| AUTH-04 | Sign in after being redirected | Returns to the page first requested | E2E |
| AUTH-05 | Register with empty / invalid fields | One message per field | E2E, API |
| AUTH-06 | Register with an existing email (any letter case) | "An account with this email already exists" | E2E, API |
| AUTH-07 | Call the API without / with an expired token | 401 | API, Unit, Postman |
| AUTH-08 | Password hash never appears in any response | Not present | API, Postman |

### Bug workflow
| ID | Case | Expected | Automated |
|---|---|---|---|
| BUG-01 | Submit the report form empty | Errors on title, project, severity; focus moves to first error | E2E |
| BUG-02 | Report a valid bug | Key `PROJECT-n`, status Open, default priority Medium | E2E, API, Postman |
| BUG-03 | Second bug in a project | Number increments (WEB-1, WEB-2) | API |
| BUG-04 | Open → Resolved directly | Rejected (422), not offered in the UI | E2E, API, Postman, Unit |
| BUG-05 | Open → In progress → Resolved → Closed | Each step allowed, `resolved_at` set | E2E, API |
| BUG-06 | Closed → Reopened | Allowed | Unit |
| BUG-07 | Every change is in the history, in order | created, status_changed, assigned, commented… | E2E, API, Postman |
| BUG-08 | Unassign with `assignee_id: null` | Assignee cleared; omitting the field changes nothing | API, Unit |
| BUG-09 | Edit title and environment | Saved, "edited the details" in history | E2E |
| BUG-10 | Delete by someone who is not the reporter or an admin | 403 | API |
| BUG-11 | Delete by the reporter | 204, then 404 | API, Postman |
| BUG-12 | Blank comment | 422 / button disabled | API, E2E |
| BUG-13 | Open a bug id that does not exist | "Page not found" | E2E |

### Search and filters
| ID | Case | Expected | Automated |
|---|---|---|---|
| FLT-01 | Filter by severity | Only that severity listed, filter in URL | E2E, API |
| FLT-02 | Search by key (`web-2`, any case) | Matching bug found | E2E, API |
| FLT-03 | Reload a filtered list | Same filters applied | E2E |
| FLT-04 | `status=active` | Only Open, In progress, Reopened | API, Postman |
| FLT-05 | Invalid filter value | 400 | API |
| FLT-06 | Clear filters | All bugs listed, URL clean | E2E |

### Projects
| ID | Case | Expected | Automated |
|---|---|---|---|
| PRJ-01 | Create with a lower-case key (`web`) | Stored as `WEB` | API |
| PRJ-02 | Create with a duplicate key | "This key is already used by another project" | E2E, API |

## 4. Defects found during development

| ID | Severity | Found by | Description | Status |
|---|---|---|---|---|
| D-01 | Medium | Playwright (BUG-01) | After submitting the report form with errors, keyboard focus stayed on the button instead of moving to the first invalid field. The code looked for the invalid field before React had rendered the error state. | Fixed |
| D-02 | Low | Playwright (FLT-01) | The "Sort by" dropdown's accessible name included all its option texts, so screen readers announced "Sort by Last updated Newest Severity". | Fixed |
| D-03 | Low | Manual, 375px viewport | Dashboard became wider than the screen because a long title in "Assigned to you" stretched the grid. | Fixed |
| D-04 | Low | Manual, 1024px viewport | Bug table title column was squeezed to one word; filter dropdowns were cut off. | Fixed |
