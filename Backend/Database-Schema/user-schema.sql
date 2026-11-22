DROP DATABASE IF EXISTS ayuser;
CREATE DATABASE ayuser;

\c ayuser;

CREATE TABLE Users(
    user_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50),
    username VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE,
    date_of_birth DATE NOT NULL,
    personal_security_answer_hash VARCHAR(255) NOT NULL,
    personal_security_answer_type INT NOT NULL
);

CREATE TABLE refresh_tokens(
    token_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES Users(user_id) ON DELETE CASCADE,
    token_hash CHAR(64) NOT NULL UNIQUE,
    expire_time TIMESTAMPTZ NOT NULL,
    revoke_time TIMESTAMPTZ,
    created_time TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ON refresh_tokens(user_id);