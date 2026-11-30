DROP DATABASE IF EXISTS thread;
CREATE DATABASE thread;

\c thread;

CREATE TABLE ayuser(
    user_id BIGINT PRIMARY KEY
);

CREATE TABLE thread(
    thread_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    thread_message VARCHAR(1000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    FOREIGN KEY (user_id)
    REFERENCES ayuser(user_id)
    ON DELETE CASCADE
);

CREATE TABLE medialink(
    medialink_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    thread_data_type INT NOT NULL,
    thread_data_link TEXT NOT NULL,
    thread_id BIGINT NOT NULL,
    display_order INT NOT NULL DEFAULT 0,
    medialink_message VARCHAR(300),

    FOREIGN KEY (thread_id)
    REFERENCES thread(thread_id)
    ON DELETE CASCADE
);

CREATE TABLE comment(
    comment_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    thread_id BIGINT NOT NULL,
    comment_message VARCHAR(1000) NOT NULL,          
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),   
    FOREIGN KEY(user_id) REFERENCES ayuser(user_id) ON DELETE CASCADE,
    FOREIGN KEY(thread_id) REFERENCES thread(thread_id) ON DELETE CASCADE
);
CREATE INDEX comment_thread_idx ON comment(thread_id, comment_id);

CREATE TABLE threadLike(
    like_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    thread_id BIGINT NOT NULL,
    UNIQUE (user_id, thread_id),                     
    FOREIGN KEY(user_id) REFERENCES ayuser(user_id) ON DELETE CASCADE,
    FOREIGN KEY(thread_id) REFERENCES thread(thread_id) ON DELETE CASCADE
);
CREATE INDEX threadlike_thread_idx ON threadLike(thread_id);