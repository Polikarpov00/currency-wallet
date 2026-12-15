CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );

CREATE TABLE wallets (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    currency TEXT NOT NULL CHECK (currency IN ('USD','RUB','EUR')),
    balance NUMERIC(20,2) NOT NULL DEFAULT 0 CHECK (balance >= 0),
    PRIMARY KEY (user_id, currency)
    );