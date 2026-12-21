-- +goose Up
CREATE TABLE users (
    id            SERIAL PRIMARY KEY,
    username      VARCHAR(30) NOT NULL,
    first_name    VARCHAR(100) NOT NULL,
    last_name     VARCHAR(100) NOT NULL,
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_username_key ON users (lower(username));

ALTER TABLE programs ADD COLUMN author_id INTEGER NOT NULL REFERENCES users(id);
CREATE INDEX programs_author_id_idx ON programs (author_id);

ALTER TABLE sessions ADD COLUMN user_id INTEGER NOT NULL REFERENCES users(id);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);

-- +goose Down
ALTER TABLE sessions DROP COLUMN user_id;
ALTER TABLE programs DROP COLUMN author_id;
DROP TABLE users;
