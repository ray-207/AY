DROP DATABASE IF EXISTS otheruser;
CREATE DATABASE otheruser;

\c otheruser;

CREATE TABLE userFollower (
    user_id BIGINT PRIMARY KEY
);

CREATE TABLE userFollowing (
    user_following_id BIGINT NOT NULL,
    user_followed_id BIGINT NOT NULL,
    created_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (user_following_id, user_followed_id),

    FOREIGN KEY (user_following_id)
    REFERENCES userFollower(user_id)
    ON DELETE CASCADE,

    FOREIGN KEY (user_followed_id)
    REFERENCES userFollower(user_id)
    ON DELETE CASCADE,

    CHECK (user_followed_id <> user_following_id)
);

CREATE TABLE userMessage (
    message_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    message_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    sender_user_id BIGINT NOT NULL,
    receiver_user_id BIGINT NOT NULL,

    has_read BOOLEAN NOT NULL DEFAULT FALSE,

    message_content VARCHAR(1000),
    data_sent_link TEXT,

    FOREIGN KEY (sender_user_id)
    REFERENCES userFollower(user_id)
    ON DELETE CASCADE,

    FOREIGN KEY (receiver_user_id)
    REFERENCES userFollower(user_id)
    ON DELETE CASCADE,

    CHECK (sender_user_id <> receiver_user_id)
);