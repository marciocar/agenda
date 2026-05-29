-- Cria a tabela de RSVPs: a confirmação de presença de um participante numa sessão.
-- Endpoints ficam em SACOLA-38; aqui apenas o schema é migrado.
CREATE TABLE rsvps (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id     UUID        NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    participant_id UUID        NOT NULL REFERENCES participants (id) ON DELETE CASCADE,
    status         TEXT        NOT NULL,
    responded_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT rsvps_status_valid CHECK (status IN ('going', 'maybe', 'declined')),
    CONSTRAINT rsvps_unique_per_session UNIQUE (session_id, participant_id)
);

CREATE INDEX idx_rsvps_session_id ON rsvps (session_id);
