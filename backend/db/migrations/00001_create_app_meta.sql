-- +goose Up
-- First migration: a small table that proves the pipeline works end to end.
CREATE TABLE app_meta (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
