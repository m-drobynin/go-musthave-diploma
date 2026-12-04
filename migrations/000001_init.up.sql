CREATE TABLE users (
    login VARCHAR(255) PRIMARY KEY,
    password_hash VARCHAR(255) PRIMARY KEY,
    current_points DOUBLE PRECISION NOT NULL,
    withdrawn_points DOUBLE PRECISION NOT NULL
);

CREATE TABLE orders (
    number VARCHAR(255) PRIMARY KEY,
    login VARCHAR(255) REFERENCES users(login),
    status VARCHAR(255) NOT NULL,
    accural DOUBLE PRECISION NOT NULL,
    uploaded_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE withdrawals (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    login VARCHAR(255) REFERENCES users(login),
    order_number VARCHAR(255),
    processed_at TIMESTAMPTZ NOT NULL
);
