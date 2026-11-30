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
    sender_user_id BIGINT NOT NULL,
    receiver_user_id BIGINT NOT NULL,
    message_content VARCHAR(1000),
    has_read BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    FOREIGN KEY (sender_user_id)
    REFERENCES userFollower(user_id)
    ON DELETE CASCADE,

    FOREIGN KEY (receiver_user_id)
    REFERENCES userFollower(user_id)
    ON DELETE CASCADE
);

CREATE TABLE messageMedia (
    media_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    message_id BIGINT NOT NULL,
    media_type INT NOT NULL,
    media_link TEXT NOT NULL,
    display_order INT NOT NULL DEFAULT 0,
    media_message VARCHAR(300),

    FOREIGN KEY (message_id)
    REFERENCES userMessage(message_id)
    ON DELETE CASCADE
);

CREATE INDEX userfollowing_followed_idx ON userFollowing(user_followed_id);
CREATE INDEX usermessage_pair_idx ON userMessage(sender_user_id, receiver_user_id, created_at DESC);
CREATE INDEX usermessage_unread_idx ON userMessage(receiver_user_id) WHERE has_read = FALSE;
CREATE INDEX messagemedia_message_idx ON messageMedia(message_id, display_order);