-- Cria a tabela de comentários em sessões.
-- Endpoints ficam em SACOLA-39; aqui apenas o schema é migrado.
CREATE TABLE comments (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id     UUID        NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    participant_id UUID        NOT NULL REFERENCES participants (id) ON DELETE CASCADE,
    body           TEXT        NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_comments_session_id ON comments (session_id);
