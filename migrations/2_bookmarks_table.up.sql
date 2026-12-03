CREATE TABLE IF NOT EXISTS bookmarks (
    id UUID PRIMARY KEY,
    code_int BIGSERIAL NOT NULL,
    code VARCHAR(16),
    url TEXT NOT NULL,
    description VARCHAR(255) NOT NULL,
    user_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_bookmarks_code UNIQUE (code),
    CONSTRAINT uq_bookmarks_code_int UNIQUE (code_int),
    CONSTRAINT uq_bookmarks_user_id_url UNIQUE (user_id, url),
    CONSTRAINT fk_bookmarks_user_id FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_bookmarks_user_id ON bookmarks (user_id);