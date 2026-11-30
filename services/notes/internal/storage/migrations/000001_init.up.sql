CREATE TABLE IF NOT EXISTS notes
(
    id
    BIGSERIAL
    PRIMARY
    KEY,
    user_id
    BIGINT
    NOT
    NULL,
    title
    TEXT
    NOT
    NULL,
    body
    TEXT
    NOT
    NULL
    DEFAULT
    '',
    is_welcome
    BOOLEAN
    NOT
    NULL
    DEFAULT
    FALSE,
    created_at
    TIMESTAMPTZ
    NOT
    NULL
    DEFAULT
    NOW
(
),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW
(
)
    );

CREATE INDEX IF NOT EXISTS idx_notes_user_id_created_at
    ON notes(user_id, created_at DESC);

CREATE UNIQUE INDEX IF NOT EXISTS uq_notes_welcome_per_user
    ON notes(user_id)
    WHERE is_welcome = TRUE;

CREATE TABLE IF NOT EXISTS tags
(
    id
    BIGSERIAL
    PRIMARY
    KEY,
    name
    TEXT
    NOT
    NULL
    UNIQUE
);

CREATE TABLE IF NOT EXISTS note_tags
(
    note_id
    BIGINT
    NOT
    NULL
    REFERENCES
    notes
(
    id
) ON DELETE CASCADE,
    tag_id BIGINT NOT NULL REFERENCES tags
(
    id
)
  ON DELETE CASCADE,
    PRIMARY KEY
(
    note_id,
    tag_id
)
    );

CREATE INDEX IF NOT EXISTS idx_note_tags_tag_id
    ON note_tags(tag_id);