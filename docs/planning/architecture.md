# Arquitetura — SACOLA-35: Modelagem de Dados e API REST da Agenda

> **Sessão**: `sacola-35-agenda-api`
> **Stack**: Go + Gin + PostgreSQL
> **Status**: Proposta para revisão

---

## 1. Visão Geral de Alto Nível

### Antes
O repositório `onion-magen` não possui código Go. A Agenda Interativa existe apenas como Epic (SACOLA-34) com stories de backend (SACOLA-35) e frontend (36–39) ainda não iniciadas.

### Depois
Um serviço HTTP em Go (Gin) expõe a API REST da Agenda, persistindo em PostgreSQL. A API serve dois públicos:

```
┌──────────────────────────────────────────────────────────────┐
│                      CONSUMERS                                 │
│  ┌────────────────────┐        ┌──────────────────────────┐   │
│  │ UI Interna (36)    │        │ Página Pública (37)      │   │
│  │ auth interno       │        │ sem auth, via token      │   │
│  └─────────┬──────────┘        └────────────┬─────────────┘   │
└────────────┼──────────────────────────────────┼───────────────┘
             │ /events, /sessions (auth)         │ /public/:token
             ▼                                    ▼
┌──────────────────────────────────────────────────────────────┐
│                    AGENDA API (Gin)                            │
│  ┌──────────┐   ┌──────────┐   ┌────────────┐                 │
│  │ Handlers │──▶│ Services │──▶│ Repositories│                 │
│  │ (gin)    │   │ (regras) │   │ (pgx)      │                 │
│  └──────────┘   └──────────┘   └─────┬──────┘                 │
│       ▲ middleware: auth, validation │                        │
└───────────────────────────────────────┼──────────────────────┘
                                         ▼
                            ┌────────────────────────┐
                            │      PostgreSQL        │
                            │  events, sessions,     │
                            │  participants, rsvps,  │
                            │  comments              │
                            └────────────────────────┘
```

---

## 2. Modelagem de Dados (Schema)

### Diagrama ER (lógico)

```
events 1───∞ sessions 1───∞ rsvps ∞───1 participants
   │                  1───∞ comments ∞───1 participants
   │
   └─ share_token (público, opcional)
```

### Tabelas

**`events`**
| Coluna | Tipo | Notas |
|--------|------|-------|
| id | UUID PK | `gen_random_uuid()` |
| title | TEXT NOT NULL | |
| description | TEXT | |
| location | TEXT | |
| starts_at | TIMESTAMPTZ NOT NULL | |
| ends_at | TIMESTAMPTZ NOT NULL | CHECK (ends_at > starts_at) |
| share_token | TEXT UNIQUE | NULL = não compartilhado |
| share_enabled | BOOLEAN NOT NULL DEFAULT false | |
| created_by | UUID | FK lógica p/ usuário interno |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |
| updated_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

**`sessions`**
| Coluna | Tipo | Notas |
|--------|------|-------|
| id | UUID PK | |
| event_id | UUID NOT NULL | FK → events(id) ON DELETE CASCADE |
| title | TEXT NOT NULL | |
| description | TEXT | |
| speaker | TEXT | |
| starts_at | TIMESTAMPTZ NOT NULL | |
| ends_at | TIMESTAMPTZ NOT NULL | CHECK (ends_at > starts_at) |
| capacity | INTEGER | NULL = ilimitado |
| created_at / updated_at | TIMESTAMPTZ | |

**`participants`** (membros da equipe interna)
| Coluna | Tipo | Notas |
|--------|------|-------|
| id | UUID PK | |
| internal_user_id | UUID | referência ao usuário interno (nullable) |
| name | TEXT NOT NULL | |
| email | TEXT NOT NULL UNIQUE | |
| created_at | TIMESTAMPTZ | |

**`rsvps`**
| Coluna | Tipo | Notas |
|--------|------|-------|
| id | UUID PK | |
| session_id | UUID NOT NULL | FK → sessions(id) ON DELETE CASCADE |
| participant_id | UUID NOT NULL | FK → participants(id) |
| status | TEXT NOT NULL | CHECK IN ('going','maybe','declined') |
| responded_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |
| | | **UNIQUE(session_id, participant_id)** |

**`comments`**
| Coluna | Tipo | Notas |
|--------|------|-------|
| id | UUID PK | |
| session_id | UUID NOT NULL | FK → sessions(id) ON DELETE CASCADE |
| participant_id | UUID NOT NULL | FK → participants(id) |
| body | TEXT NOT NULL | |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

### Índices
- `idx_sessions_event_id` em `sessions(event_id)`
- `idx_rsvps_session_id` em `rsvps(session_id)`
- `idx_comments_session_id` em `comments(session_id)`
- `idx_events_share_token` em `events(share_token)` WHERE share_token IS NOT NULL

> **Escopo SACOLA-35**: as tabelas `rsvps` e `comments` são **modeladas e migradas** aqui, mas seus endpoints ficam em SACOLA-38 e SACOLA-39. Esta story expõe apenas CRUD de events/sessions + share link.

---

## 3. Componentes Afetados e Estrutura de Arquivos

Arquitetura em camadas (handler → service → repository), padrão idiomático Go:

```
onion-magen/
├── go.mod                                  # [novo] go mod init
├── go.sum                                  # [novo]
├── cmd/
│   └── agenda-api/
│       └── main.go                         # [novo] bootstrap: config, db, router
├── internal/
│   ├── handlers/                           # [novo] camada HTTP (Gin)
│   │   ├── event_handler.go
│   │   ├── session_handler.go
│   │   ├── public_handler.go
│   │   └── router.go                       # registro de rotas + middleware
│   ├── service/                            # [novo] regras de negócio
│   │   ├── event_service.go
│   │   ├── session_service.go
│   │   └── share_service.go                # geração/resolução de token
│   ├── repository/                         # [novo] acesso a dados (pgx)
│   │   ├── event_repository.go
│   │   ├── session_repository.go
│   │   └── postgres.go                     # pool de conexão
│   ├── domain/                             # [novo] entidades e DTOs
│   │   ├── event.go
│   │   ├── session.go
│   │   ├── participant.go
│   │   └── errors.go                       # erros de domínio
│   ├── dto/                                # [novo] request/response + validação
│   │   ├── event_dto.go
│   │   └── session_dto.go
│   └── db/
│       └── migrations/                     # [novo] SQL versionado
│           ├── 0001_create_events.up.sql / .down.sql
│           ├── 0002_create_sessions.up.sql / .down.sql
│           ├── 0003_create_participants.up.sql / .down.sql
│           ├── 0004_create_rsvps.up.sql / .down.sql
│           └── 0005_create_comments.up.sql / .down.sql
├── api/
│   └── openapi.yaml                        # [novo] contrato OpenAPI 3
└── internal/handlers/*_test.go             # [novo] testes de integração/contrato
```

---

## 4. API REST — Endpoints (escopo SACOLA-35)

| Método | Rota | Auth | Subtask | Descrição |
|--------|------|------|---------|-----------|
| POST | `/api/v1/events` | interna | 41 | Criar evento |
| GET | `/api/v1/events/:id` | interna | 41 | Obter evento + sessões |
| GET | `/api/v1/events` | interna | 41 | Listar eventos (paginado) |
| PATCH | `/api/v1/events/:id` | interna | 41 | Atualizar evento |
| DELETE | `/api/v1/events/:id` | interna | 41 | Remover evento (cascade) |
| POST | `/api/v1/events/:id/sessions` | interna | 42 | Criar sessão |
| GET | `/api/v1/events/:id/sessions` | interna | 42 | Listar sessões do evento |
| PATCH | `/api/v1/sessions/:id` | interna | 42 | Atualizar sessão |
| DELETE | `/api/v1/sessions/:id` | interna | 42 | Remover sessão |
| POST | `/api/v1/events/:id/share` | interna | 43 | Gerar/ativar token público |
| DELETE | `/api/v1/events/:id/share` | interna | 43 | Revogar token público |
| GET | `/public/:token` | **nenhuma** | 43 | Resolver token → agenda read-only |

**Convenções de response**: JSON; erros padronizados `{ "error": { "code", "message", "details" } }`; status codes RESTful (201 criação, 204 delete, 404, 422 validação).

---

## 5. Padrões e Melhores Práticas

- **Separação em camadas**: handler (HTTP) ↔ service (regras) ↔ repository (SQL). Handlers nunca falam direto com o banco.
- **DTO + validação**: structs de request com tags `binding` do Gin (`validator/v10`); domain entities separadas dos DTOs.
- **pgx/pgxpool**: driver PostgreSQL nativo (conforme ADR-001 menciona `pgx`).
- **Migrations versionadas**: `golang-migrate` (up/down), aplicáveis via CLI e no boot.
- **Context propagation**: `context.Context` em toda a cadeia (cancelamento/timeout).
- **Token público seguro**: `crypto/rand` → 32 bytes → base64url (não sequencial, não adivinhável).
- **Idempotência/integridade**: constraints no banco (UNIQUE, CHECK, FK CASCADE) como primeira linha de defesa.
- **LGPD**: dados de participantes minimizados; página pública não expõe e-mails nem RSVPs individuais (apenas contagem agregada, a definir com SACOLA-37).

---

## 6. Dependências Externas

| Dependência | Uso | Justificativa |
|-------------|-----|---------------|
| `github.com/gin-gonic/gin` | Framework HTTP | Decisão confirmada (Q2) |
| `github.com/jackc/pgx/v5` | Driver/pool PostgreSQL | Maduro, performático, ADR-001 |
| `github.com/golang-migrate/migrate/v4` | Migrations | Padrão de mercado up/down |
| `github.com/google/uuid` | Geração de UUID | IDs de domínio |
| `github.com/go-playground/validator/v10` | Validação (via Gin) | Já embutido no Gin binding |

---

## 7. Restrições e Suposições

- **Repositório sem Go**: Fase 1 inclui bootstrap (`go mod init`, `main.go`, conexão DB).
- **Auth interna**: middleware de autenticação interna assumido como existente/mockável; `GET /public/:token` é a única rota aberta. **(premissa confirmada com o usuário)**
- **On-premises**: sem dependências de serviços cloud-managed; PostgreSQL local.
- **Sem PII sensível na rota pública**: contagem de RSVP agregada, sem dados pessoais.

---

## 8. Trade-offs e Alternativas

| Decisão | Alternativa | Por que a escolha |
|---------|-------------|-------------------|
| Gin | net/http stdlib, chi, echo | Confirmado pelo usuário; bom middleware/binding |
| pgx direto | GORM/sqlc | Controle de SQL + performance fintech; evita mágica de ORM. (sqlc é forte candidato futuro) |
| golang-migrate | migrations no código | Ferramenta dedicada, up/down auditável |
| Token base64url (crypto/rand) | UUIDv4, JWT | JWT é overkill (não precisa claims); UUIDv4 ok mas base64url 32B tem mais entropia e é opaco |
| `rsvps`/`comments` migrados agora | criar só em 38/39 | Schema coeso desde o início evita migrations fragmentadas; endpoints ficam nas stories próprias |

---

## 9. Principais Arquivos a Criar/Editar

**Fase 1 (SACOLA-40)** — fundação
- `go.mod`, `cmd/agenda-api/main.go`, `internal/repository/postgres.go`
- `internal/domain/*.go`, `internal/db/migrations/0001..0005`

**Fase 2 (SACOLA-41)** — eventos
- `internal/handlers/event_handler.go`, `internal/service/event_service.go`, `internal/repository/event_repository.go`, `internal/dto/event_dto.go`

**Fase 3 (SACOLA-42)** — sessões
- `internal/handlers/session_handler.go`, `internal/service/session_service.go`, `internal/repository/session_repository.go`, `internal/dto/session_dto.go`

**Fase 4 (SACOLA-43)** — share link
- `internal/handlers/public_handler.go`, `internal/service/share_service.go`

**Fase 5 (SACOLA-44)** — validação e testes
- `internal/handlers/*_test.go`, `api/openapi.yaml`

---

## 10. Ordem de Execução

```
Fase 1 (40) ──▶ Fase 2 (41) ──▶ Fase 3 (42) ──▶ Fase 4 (43) ──▶ Fase 5 (44)
 schema           eventos          sessões         share link      testes
 bootstrap                                         (alimenta 37)   contrato
```

Validação (Fase 5) roda incrementalmente, mas o fechamento de contrato/OpenAPI acontece após os endpoints existirem.
