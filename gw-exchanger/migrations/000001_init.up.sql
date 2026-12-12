CREATE TABLE currencies (
    code CHAR(3) PRIMARY KEY,
    rate NUMERIC(20,8) NOT NULL CHECK (rate > 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );

INSERT INTO currencies (code, rate)
VALUES ('USD', 1), ('EUR', 0.92), ('RUB', 90);
