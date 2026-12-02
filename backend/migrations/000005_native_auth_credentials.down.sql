DROP TABLE IF EXISTS user_refresh_sessions;

ALTER TABLE users
    DROP COLUMN IF EXISTS password_hash;
