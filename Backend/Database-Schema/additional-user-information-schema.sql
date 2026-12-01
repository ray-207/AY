DROP DATABASE IF EXISTS additionalUserInformation;
CREATE DATABASE additionalUserInformation;

\c additionaluserinformation;

CREATE TABLE userAdditionalInfo(
    user_id BIGINT PRIMARY KEY,
    profile_picture_path TEXT,
    banner_path TEXT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE userSearchHistory(
    search_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    search_query VARCHAR(300) NOT NULL,
    searched_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    FOREIGN KEY(user_id) REFERENCES userAdditionalInfo(user_id) ON DELETE CASCADE,

    CHECK (length(btrim(search_query)) > 0)
);

CREATE INDEX usersearchhistory_idx ON userSearchHistory(user_id, searched_at DESC);