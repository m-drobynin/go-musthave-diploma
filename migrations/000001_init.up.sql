CREATE TABLE users (
    login TEXT PRIMARY KEY,
    password_hash TEXT NOT NULL,
    current_points NUMERIC NOT NULL
);

CREATE TABLE orders (
    number TEXT PRIMARY KEY,
    login TEXT REFERENCES users(login),
    status TEXT NOT NULL,
    accrual NUMERIC NOT NULL,
    uploaded_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE withdrawals (
    order_number TEXT PRIMARY KEY,
    login TEXT REFERENCES users(login),
    sum NUMERIC NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL
);
