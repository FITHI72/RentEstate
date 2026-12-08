-- База auth_db: учётные записи пользователей.
CREATE TABLE users (
    id            uuid PRIMARY KEY,
    email         text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    full_name     text NOT NULL,
    phone         text NOT NULL DEFAULT '',
    role          text NOT NULL CHECK (role IN ('tenant', 'landlord', 'admin')),
    created_at    timestamptz NOT NULL DEFAULT now()
);
