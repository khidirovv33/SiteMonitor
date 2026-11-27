CREATE TABLE user_settings (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE
        REFERENCES users(id) ON DELETE CASCADE,

    check_interval_minutes INTEGER NOT NULL DEFAULT 5
        CHECK (check_interval_minutes BETWEEN 1 AND 60),

    request_timeout_seconds INTEGER NOT NULL DEFAULT 10
        CHECK (request_timeout_seconds BETWEEN 1 AND 60),

    notifications_enabled BOOLEAN NOT NULL DEFAULT TRUE
);