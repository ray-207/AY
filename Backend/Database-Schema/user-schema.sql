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