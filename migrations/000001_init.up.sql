CREATE TABLE users (
    login VARCHAR(255) PRIMARY KEY,
    password_hash VARCHAR(255) NOT NULL,
    current_points NUMERIC NOT NULL
);

CREATE TABLE orders (
    number VARCHAR(255) PRIMARY KEY,
    login VARCHAR(255) REFERENCES users(login),
    status VARCHAR(255) NOT NULL,
    accrual NUMERIC NOT NULL,
    uploaded_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE withdrawals (
    order_number VARCHAR(255) PRIMARY KEY,
    login VARCHAR(255) REFERENCES users(login),
    sum NUMERIC NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL
);
