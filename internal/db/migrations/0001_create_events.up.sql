-- Cria a tabela de eventos da Agenda Interativa.
-- Um evento agrupa sessões e pode ser compartilhado publicamente via share_token.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE events (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    title         TEXT        NOT NULL,
    description   TEXT,
    location      TEXT,
    starts_at     TIMESTAMPTZ NOT NULL,
    ends_at       TIMESTAMPTZ NOT NULL,
    share_token   TEXT        UNIQUE,
    share_enabled BOOLEAN     NOT NULL DEFAULT false,
    created_by    UUID,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT events_period_valid CHECK (ends_at > starts_at)
);

-- Índice parcial: acelera a resolução da página pública (GET /public/:token).
CREATE INDEX idx_events_share_token ON events (share_token) WHERE share_token IS NOT NULL;
