-- Runs once when the Postgres container is first created.
-- A separate database for the Go integration tests, which wipe it on every run.
CREATE DATABASE bugtrack_test OWNER bugtrack;
