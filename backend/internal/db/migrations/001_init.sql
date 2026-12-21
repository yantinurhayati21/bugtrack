CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    name          TEXT        NOT NULL,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    role          TEXT        NOT NULL DEFAULT 'member' CHECK (role IN ('admin', 'member')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE projects (
    id          BIGSERIAL PRIMARY KEY,
    key         TEXT        NOT NULL UNIQUE CHECK (key ~ '^[A-Z][A-Z0-9]{1,9}$'),
    name        TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    bug_seq     INTEGER     NOT NULL DEFAULT 0, -- last bug number used, gives keys like WEB-12
    created_by  BIGINT      NOT NULL REFERENCES users (id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE bugs (
    id                 BIGSERIAL PRIMARY KEY,
    project_id         BIGINT      NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    number             INTEGER     NOT NULL,
    title              TEXT        NOT NULL,
    description        TEXT        NOT NULL DEFAULT '',
    steps_to_reproduce TEXT        NOT NULL DEFAULT '',
    expected_result    TEXT        NOT NULL DEFAULT '',
    actual_result      TEXT        NOT NULL DEFAULT '',
    environment        TEXT        NOT NULL DEFAULT '',
    severity           TEXT        NOT NULL CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    priority           TEXT        NOT NULL DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high')),
    status             TEXT        NOT NULL DEFAULT 'open'
                       CHECK (status IN ('open', 'in_progress', 'resolved', 'closed', 'reopened')),
    reporter_id        BIGINT      NOT NULL REFERENCES users (id),
    assignee_id        BIGINT      REFERENCES users (id) ON DELETE SET NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at        TIMESTAMPTZ,
    UNIQUE (project_id, number)
);

CREATE INDEX bugs_project_status_idx ON bugs (project_id, status);
CREATE INDEX bugs_assignee_idx ON bugs (assignee_id);
CREATE INDEX bugs_updated_idx ON bugs (updated_at DESC);

CREATE TABLE comments (
    id         BIGSERIAL PRIMARY KEY,
    bug_id     BIGINT      NOT NULL REFERENCES bugs (id) ON DELETE CASCADE,
    author_id  BIGINT      NOT NULL REFERENCES users (id),
    body       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX comments_bug_idx ON comments (bug_id, created_at);

-- Audit trail: every change to a bug (status, assignee, severity...) is recorded here.
CREATE TABLE activities (
    id         BIGSERIAL PRIMARY KEY,
    bug_id     BIGINT      NOT NULL REFERENCES bugs (id) ON DELETE CASCADE,
    actor_id   BIGINT      NOT NULL REFERENCES users (id),
    action     TEXT        NOT NULL,
    from_value TEXT,
    to_value   TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX activities_bug_idx ON activities (bug_id, created_at);
CREATE INDEX activities_created_idx ON activities (created_at DESC);
