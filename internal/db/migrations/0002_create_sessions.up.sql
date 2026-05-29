-- Cria a tabela de sessões. Cada sessão pertence a um evento e tem janela própria de horário.
CREATE TABLE sessions (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id    UUID        NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    title       TEXT        NOT NULL,
    description TEXT,
    speaker     TEXT,
    starts_at   TIMESTAMPTZ NOT NULL,
    ends_at     TIMESTAMPTZ NOT NULL,
    capacity    INTEGER,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT sessions_period_valid CHECK (ends_at > starts_at),
    CONSTRAINT sessions_capacity_valid CHECK (capacity IS NULL OR capacity > 0)
);

CREATE INDEX idx_sessions_event_id ON sessions (event_id);
