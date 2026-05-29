-- Cria a tabela de participantes (membros internos da equipe MagenPay).
-- internal_user_id referencia o usuário interno da plataforma quando disponível.
CREATE TABLE participants (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    internal_user_id UUID,
    name             TEXT        NOT NULL,
    email            TEXT        NOT NULL UNIQUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
