CREATE TABLE users (
    login VARCHAR(255) PRIMARY KEY,
    password_hash VARCHAR(255) PRIMARY KEY,
    current_points DOUBLE PRECISION NOT NULL
);

CREATE TABLE orders (
    number VARCHAR(255) PRIMARY KEY,
    login VARCHAR(255) REFERENCES users(login),
    status VARCHAR(255) NOT NULL,
    accural DOUBLE PRECISION NOT NULL,
    uploaded_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX idx_unique_user_order ON orders (login, number);

CREATE TABLE withdrawals (
    order_number VARCHAR(255) PRIMARY KEY,
    login VARCHAR(255) REFERENCES users(login),
    sum DOUBLE PRECISION NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL
);
