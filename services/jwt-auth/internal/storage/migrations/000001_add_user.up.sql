create type user_lever as enum (
    'Beginner',
    'Reliable',
    'Expert',
    'Partner'
    );

create table users
(
    id               serial primary key,
    login            text        not null,
    name             text        not null,
    level            user_lever           default 'Beginner',
    rating           int                  DEFAULT 0,
    completed_sales  int                  DEFAULT 0,
    quality_score    int                  DEFAULT 0,
    progress_percent int                  DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    hash_password    text
);


